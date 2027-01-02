package service

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

type ticketEmailTestUsers struct {
	UserRepository
	admin *User
	owner *User
}

func (u ticketEmailTestUsers) GetFirstAdmin(context.Context) (*User, error) {
	return u.admin, nil
}

func (u ticketEmailTestUsers) GetByID(context.Context, int64) (*User, error) {
	return u.owner, nil
}

type ticketEmailTestSender func(context.Context, string, string, string) error

func (s ticketEmailTestSender) SendEmail(ctx context.Context, to, subject, body string) error {
	return s(ctx, to, subject, body)
}

type ticketClaimFixture struct {
	messageID    int64
	event        string
	sent         string
	attempt      int
	ticketStatus string
	role         string
	createdAt    time.Time
	userReadAt   sql.NullTime
	staffReadAt  sql.NullTime
	aiTriage     sql.NullString
	replyDelay   int
	createDelay  int
}

func expectTicketEmailClaimFixture(mock sqlmock.Sqlmock, f ticketClaimFixture) {
	if f.messageID == 0 {
		f.messageID = 41
	}
	if f.ticketStatus == "" {
		f.ticketStatus = SupportTicketOpen
	}
	if f.role == "" {
		if f.event == SupportTicketEmailStaffReply {
			f.role = SupportTicketRoleStaff
		} else {
			f.role = SupportTicketRoleUser
		}
	}
	if f.createdAt.IsZero() {
		f.createdAt = time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	}
	mock.ExpectQuery("WITH candidate AS .*FOR UPDATE OF o SKIP LOCKED").
		WithArgs(f.replyDelay, f.createDelay).
		WillReturnRows(sqlmock.NewRows([]string{
			"message_id", "event", "attempts", "sent_recipients",
			"ticket_id", "user_id", "status", "role", "created_at",
			"user_last_read_at", "staff_last_read_at", "ai_triage",
		}).AddRow(
			f.messageID, f.event, f.attempt, f.sent,
			int64(17), int64(14), f.ticketStatus, f.role, f.createdAt,
			f.userReadAt, f.staffReadAt, f.aiTriage,
		))
}

func expectTicketDeliveryContext(
	mock sqlmock.Sqlmock,
	pendingIDs []int64,
	latestAt time.Time,
	maxID int64,
	lastSentAt sql.NullTime,
	oppAfterLastSent bool,
	oppAfterLatest bool,
	aiAfterJob bool,
) {
	mock.ExpectQuery("WITH pending AS").WillReturnRows(sqlmock.NewRows([]string{
		"ids", "latest_pending_at", "max_pending_id", "last_sent_at",
		"opposite_reply_after_last_sent", "opposite_reply_after_latest", "assistant_replied_after_job",
	}).AddRow(
		pq.Int64Array(pendingIDs), latestAt, maxID, lastSentAt,
		oppAfterLastSent, oppAfterLatest, aiAfterJob,
	))
}

func TestSupportTicketEmailsUseConfiguredSMTP(t *testing.T) {
	ctx := context.Background()
	server := startNotificationEmailTestSMTPServer(t)
	settingsRepo := newNotificationEmailMemorySettingRepo()
	require.NoError(t, settingsRepo.SetMultiple(ctx, server.settings()))
	require.NoError(t, settingsRepo.Set(ctx, SettingKeyFrontendURL, "https://portal.example.invalid/base/?private=value"))
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	now := time.Date(2027, 1, 2, 10, 5, 0, 0, time.UTC)
	worker := SupportTicketEmailWorker{
		db:       db,
		mailer:   NewEmailService(settingsRepo, nil),
		settings: &SettingService{settingRepo: settingsRepo},
		users:    ticketEmailTestUsers{owner: &User{ID: 14, Status: StatusActive, Email: "customer@example.invalid"}},
		nowFn:    func() time.Time { return now },
	}
	createdAt := now.Add(-3 * time.Minute)
	expectTicketEmailClaimFixture(mock, ticketClaimFixture{
		event:      SupportTicketEmailStaffReply,
		sent:       "{}",
		attempt:    1,
		createdAt:  createdAt,
		replyDelay: defaultSupportTicketEmailDebounceSeconds,
	})
	expectTicketDeliveryContext(mock, nil, createdAt, 41, sql.NullTime{}, false, false, false)
	mock.ExpectExec(`UPDATE support_ticket_email_outbox .*array_append`).WithArgs(int64(41), 1,
		notificationEmailHash("customer@example.invalid")).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE support_ticket_email_outbox .*finished_at`).WithArgs(int64(41), 1, "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	claimed, err := worker.deliverNext(ctx)
	require.NoError(t, err)
	require.True(t, claimed)
	require.NoError(t, mock.ExpectationsWereMet())
	require.EqualValues(t, 1, server.messageCount())
	msg, err := mail.ReadMessage(strings.NewReader(server.lastMessage()))
	require.NoError(t, err)
	require.Contains(t, msg.Header.Get("To"), "customer@example.invalid")
	body := server.lastMessageBody(t)
	require.Contains(t, body, "https://portal.example.invalid/base/tickets")
	require.Contains(t, body, "#17")
	require.NotContains(t, body, "private=value")
}

func TestSupportTicketEmailPartialRetry(t *testing.T) {
	ctx := context.Background()
	settings := newNotificationEmailMemorySettingRepo()
	require.NoError(t, settings.Set(ctx, SettingKeyOpsEmailNotificationConfig,
		`{"alert":{"enabled":true,"recipients":["ops@example.invalid","OPS@example.invalid","oncall@example.invalid"]}}`))
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	var calls []string
	worker := SupportTicketEmailWorker{
		db:  db,
		ops: &OpsService{settingRepo: settings},
		mailer: ticketEmailTestSender(func(_ context.Context, recipient, subject, _ string) error {
			calls = append(calls, recipient)
			require.Equal(t, "New support ticket #17", subject)
			if recipient == "oncall@example.invalid" && len(calls) == 2 {
				return errors.New("temporary SMTP failure")
			}
			return nil
		}),
	}
	first := notificationEmailHash("ops@example.invalid")
	createdAt := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	expectTicketEmailClaimFixture(mock, ticketClaimFixture{
		event:      SupportTicketEmailCreated,
		sent:       "{}",
		attempt:    1,
		createdAt:  createdAt,
		replyDelay: defaultSupportTicketEmailDebounceSeconds,
	})
	expectTicketDeliveryContext(mock, nil, createdAt, 41, sql.NullTime{}, false, false, false)
	mock.ExpectExec(`UPDATE support_ticket_email_outbox .*array_append`).WithArgs(int64(41), 1, first).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE support_ticket_email_outbox .*next_attempt_at`).WithArgs(int64(41), 1, "smtp_failed", int64(60)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	// On retry, sent is non-empty so smart suppression is bypassed and remaining recipients are delivered.
	expectTicketEmailClaimFixture(mock, ticketClaimFixture{
		event:      SupportTicketEmailCreated,
		sent:       "{" + first + "}",
		attempt:    2,
		createdAt:  createdAt,
		replyDelay: defaultSupportTicketEmailDebounceSeconds,
	})
	mock.ExpectExec(`UPDATE support_ticket_email_outbox .*array_append`).WithArgs(int64(41), 2,
		notificationEmailHash("oncall@example.invalid")).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE support_ticket_email_outbox .*finished_at`).WithArgs(int64(41), 2, "").
		WillReturnResult(sqlmock.NewResult(0, 1))

	for i := 0; i < 2; i++ {
		claimed, err := worker.deliverNext(ctx)
		require.NoError(t, err)
		require.True(t, claimed)
	}
	require.NoError(t, mock.ExpectationsWereMet())
	require.Equal(t, []string{"ops@example.invalid", "oncall@example.invalid", "oncall@example.invalid"}, calls)
}

func TestSupportTicketEmailSmartCoalesceAndSuppress(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	msgAt := now.Add(-3 * time.Minute)

	t.Run("coalesces burst of user replies into one email", func(t *testing.T) {
		ctx := context.Background()
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { _ = db.Close() })

		var gotSubject string
		settingsRepo := newNotificationEmailMemorySettingRepo()
		require.NoError(t, settingsRepo.Set(ctx, SettingKeyOpsEmailNotificationConfig,
			`{"alert":{"enabled":true,"recipients":["admin@example.invalid"]}}`))
		worker := SupportTicketEmailWorker{
			db:       db,
			ops:      &OpsService{settingRepo: settingsRepo},
			settings: &SettingService{settingRepo: settingsRepo},
			nowFn:    func() time.Time { return now },
			mailer: ticketEmailTestSender(func(_ context.Context, _ string, subject, _ string) error {
				gotSubject = subject
				return nil
			}),
		}

		expectTicketEmailClaimFixture(mock, ticketClaimFixture{
			messageID:  41,
			event:      SupportTicketEmailUserReply,
			sent:       "{}",
			attempt:    1,
			createdAt:  msgAt,
			replyDelay: 120,
		})
		expectTicketDeliveryContext(mock, []int64{42, 43}, msgAt.Add(30*time.Second), 43, sql.NullTime{}, false, false, false)
		mock.ExpectExec(`UPDATE support_ticket_email_outbox .*array_append`).WithArgs(int64(41), 1,
			notificationEmailHash("admin@example.invalid")).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`UPDATE support_ticket_email_outbox .*finished_at`).WithArgs(int64(41), 1, "").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`UPDATE support_ticket_email_outbox .*message_id = ANY`).
			WithArgs(pq.Array([]int64{42, 43}), "coalesced").
			WillReturnResult(sqlmock.NewResult(0, 2))

		claimed, err := worker.deliverNext(ctx)
		require.NoError(t, err)
		require.True(t, claimed)
		require.Equal(t, "3 new messages from the ticket owner #17", gotSubject)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("skips AI assistant reply when notify_on_ai_reply is false", func(t *testing.T) {
		ctx := context.Background()
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { _ = db.Close() })

		called := false
		worker := SupportTicketEmailWorker{
			db:    db,
			nowFn: func() time.Time { return now },
			mailer: ticketEmailTestSender(func(_ context.Context, _, _, _ string) error {
				called = true
				return nil
			}),
		}

		expectTicketEmailClaimFixture(mock, ticketClaimFixture{
			messageID:  50,
			event:      SupportTicketEmailStaffReply,
			role:       SupportTicketRoleAssistant,
			sent:       "{}",
			attempt:    1,
			createdAt:  msgAt,
			replyDelay: 120,
		})
		mock.ExpectExec(`UPDATE support_ticket_email_outbox .*finished_at`).WithArgs(int64(50), 1, "skipped_ai_reply").
			WillReturnResult(sqlmock.NewResult(0, 1))

		claimed, err := worker.deliverNext(ctx)
		require.NoError(t, err)
		require.True(t, claimed)
		require.False(t, called)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("skips when recipient already read the ticket", func(t *testing.T) {
		ctx := context.Background()
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { _ = db.Close() })

		worker := SupportTicketEmailWorker{
			db:    db,
			nowFn: func() time.Time { return now },
			mailer: ticketEmailTestSender(func(_ context.Context, _, _, _ string) error {
				t.Fatal("should not send when already read")
				return nil
			}),
		}

		expectTicketEmailClaimFixture(mock, ticketClaimFixture{
			messageID:  60,
			event:      SupportTicketEmailStaffReply,
			role:       SupportTicketRoleStaff,
			sent:       "{}",
			attempt:    1,
			createdAt:  msgAt,
			userReadAt: sql.NullTime{Time: msgAt.Add(time.Minute), Valid: true},
			replyDelay: 120,
		})
		expectTicketDeliveryContext(mock, []int64{61}, msgAt.Add(20*time.Second), 61, sql.NullTime{}, false, false, false)
		mock.ExpectExec(`UPDATE support_ticket_email_outbox .*finished_at`).WithArgs(int64(60), 1, "skipped_already_read").
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`UPDATE support_ticket_email_outbox .*message_id = ANY`).
			WithArgs(pq.Array([]int64{61}), "skipped_already_read").
			WillReturnResult(sqlmock.NewResult(0, 1))

		claimed, err := worker.deliverNext(ctx)
		require.NoError(t, err)
		require.True(t, claimed)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("skips second consecutive turn and enforces cooldown", func(t *testing.T) {
		w := SupportTicketEmailWorker{nowFn: func() time.Time { return now }}
		cfg := DefaultSupportTicketEmailSettings()
		job := supportTicketEmailJob{
			messageID:        70,
			ticketID:         17,
			event:            SupportTicketEmailUserReply,
			ticketStatus:     SupportTicketOpen,
			messageRole:      SupportTicketRoleUser,
			messageCreatedAt: msgAt,
		}
		// Already notified 2 hours ago and staff never replied/read -> skipped_turn_notified
		reason := w.evaluateSmartSuppression(job, supportTicketDeliveryContext{
			latestPendingAt:            msgAt,
			lastSentAt:                 sql.NullTime{Time: now.Add(-2 * time.Hour), Valid: true},
			oppositeReplyAfterLastSent: false,
		}, cfg)
		require.Equal(t, "skipped_turn_notified", reason)

		// Staff replied 10 minutes ago, then user replied again -> inside 30-min cooldown -> skipped_cooldown
		reason = w.evaluateSmartSuppression(job, supportTicketDeliveryContext{
			latestPendingAt:            msgAt,
			lastSentAt:                 sql.NullTime{Time: now.Add(-10 * time.Minute), Valid: true},
			oppositeReplyAfterLastSent: true,
		}, cfg)
		require.Equal(t, "skipped_cooldown", reason)

		// Staff replied 40 minutes ago (outside 30-min cooldown) -> allowed to notify
		reason = w.evaluateSmartSuppression(job, supportTicketDeliveryContext{
			latestPendingAt:            msgAt,
			lastSentAt:                 sql.NullTime{Time: now.Add(-40 * time.Minute), Valid: true},
			oppositeReplyAfterLastSent: true,
		}, cfg)
		require.Empty(t, reason)
	})

	t.Run("admin_notify_only_human skips AI-handled tickets unless needs_human is true", func(t *testing.T) {
		w := SupportTicketEmailWorker{nowFn: func() time.Time { return now }}
		cfg := DefaultSupportTicketEmailSettings()
		cfg.AdminNotifyOnlyHuman = true

		aiHandledJob := supportTicketEmailJob{
			messageID:        80,
			ticketID:         17,
			event:            SupportTicketEmailCreated,
			ticketStatus:     SupportTicketOpen,
			messageRole:      SupportTicketRoleUser,
			messageCreatedAt: msgAt,
			aiTriageRaw:      sql.NullString{String: `{"needs_human":false}`, Valid: true},
		}
		require.Equal(t, "skipped_ai_handled", w.evaluateSmartSuppression(aiHandledJob, supportTicketDeliveryContext{
			latestPendingAt:          msgAt,
			assistantRepliedAfterJob: true,
		}, cfg))

		needsHumanJob := aiHandledJob
		needsHumanJob.aiTriageRaw = sql.NullString{String: `{"needs_human":true}`, Valid: true}
		require.Empty(t, w.evaluateSmartSuppression(needsHumanJob, supportTicketDeliveryContext{
			latestPendingAt:          msgAt,
			assistantRepliedAfterJob: true,
		}, cfg))
	})

	t.Run("create_only and off modes suppress replies cleanly", func(t *testing.T) {
		for _, tc := range []struct {
			mode       string
			event      string
			wantReason string
		}{
			{SupportTicketEmailModeOff, SupportTicketEmailCreated, "skipped_disabled"},
			{SupportTicketEmailModeCreateOnly, SupportTicketEmailUserReply, "skipped_create_only"},
			{SupportTicketEmailModeCreateOnly, SupportTicketEmailStaffReply, "skipped_create_only"},
		} {
			ctx := context.Background()
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			settingsRepo := newNotificationEmailMemorySettingRepo()
			svc := &SettingService{settingRepo: settingsRepo}
			_, err = svc.UpdateSupportTicketEmailSettings(ctx, SupportTicketEmailSettings{
				Mode:            tc.mode,
				DebounceSeconds: 120,
				CooldownMinutes: 30,
				SkipIfRead:      true,
			})
			require.NoError(t, err)

			worker := SupportTicketEmailWorker{
				db:       db,
				settings: svc,
				nowFn:    func() time.Time { return now },
			}
			expectTicketEmailClaimFixture(mock, ticketClaimFixture{
				messageID:  90,
				event:      tc.event,
				sent:       "{}",
				attempt:    1,
				createdAt:  msgAt,
				replyDelay: 0,
			})
			mock.ExpectExec(`UPDATE support_ticket_email_outbox .*finished_at`).WithArgs(int64(90), 1, tc.wantReason).
				WillReturnResult(sqlmock.NewResult(0, 1))

			claimed, err := worker.deliverNext(ctx)
			require.NoError(t, err)
			require.True(t, claimed)
			require.NoError(t, mock.ExpectationsWereMet())
			_ = db.Close()
		}
	})
}

func TestSupportTicketEmailSettingsValidationAndPersistence(t *testing.T) {
	ctx := context.Background()
	repo := newNotificationEmailMemorySettingRepo()
	svc := &SettingService{settingRepo: repo}

	got, err := svc.GetSupportTicketEmailSettings(ctx)
	require.NoError(t, err)
	require.Equal(t, DefaultSupportTicketEmailSettings(), got)

	_, err = svc.UpdateSupportTicketEmailSettings(ctx, SupportTicketEmailSettings{Mode: "invalid"})
	require.Error(t, err)
	_, err = svc.UpdateSupportTicketEmailSettings(ctx, SupportTicketEmailSettings{Mode: SupportTicketEmailModeSmart, DebounceSeconds: 999})
	require.Error(t, err)
	_, err = svc.UpdateSupportTicketEmailSettings(ctx, SupportTicketEmailSettings{Mode: SupportTicketEmailModeSmart, CooldownMinutes: 2000})
	require.Error(t, err)

	want := SupportTicketEmailSettings{
		Mode:                 SupportTicketEmailModeSmart,
		DebounceSeconds:      180,
		CooldownMinutes:      45,
		NotifyOnAIReply:      true,
		AdminNotifyOnlyHuman: true,
		SkipIfRead:           true,
	}
	saved, err := svc.UpdateSupportTicketEmailSettings(ctx, want)
	require.NoError(t, err)
	require.Equal(t, want, saved)

	reloaded, err := svc.GetSupportTicketEmailSettings(ctx)
	require.NoError(t, err)
	require.Equal(t, want, reloaded)
}

func TestSupportTicketEmailFallbackAndMissingRecipient(t *testing.T) {
	ctx := context.Background()
	worker := SupportTicketEmailWorker{
		users: ticketEmailTestUsers{
			admin: &User{ID: 2, Status: StatusActive, Email: "admin@example.invalid"},
			owner: &User{ID: 4, Status: StatusActive, Email: "oidc" + OIDCConnectSyntheticEmailDomain},
		},
	}
	recipients, err := worker.resolveRecipients(ctx, supportTicketEmailJob{event: SupportTicketEmailUserReply})
	require.NoError(t, err)
	require.Equal(t, []supportTicketEmailRecipient{{address: "admin@example.invalid", userID: 2}}, recipients)
	recipients, err = worker.resolveRecipients(ctx, supportTicketEmailJob{event: SupportTicketEmailStaffReply})
	require.NoError(t, err)
	require.Empty(t, recipients)
	subject, body := supportTicketEmailContent(supportTicketEmailJob{event: SupportTicketEmailUserReply, ticketID: 17, messageCount: 3}, "zh", "javascript:alert(1)")
	require.Equal(t, "工单有 3 条用户新回复 #17", subject)
	require.Contains(t, body, "工单管理")
	require.NotContains(t, body, "href")
}
