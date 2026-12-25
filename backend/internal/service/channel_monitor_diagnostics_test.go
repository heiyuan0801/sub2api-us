package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type monitorSnapshotRepo struct {
	ChannelMonitorRepository
	loads int
	fail  bool
}

func (r *monitorSnapshotRepo) ListEnabled(context.Context) ([]*ChannelMonitor, error) {
	return []*ChannelMonitor{{ID: 1, IntervalSeconds: 60, JitterSeconds: 5, PrimaryModel: "flash", ExtraModels: []string{"pro", "new"}}}, nil
}

func (r *monitorSnapshotRepo) ListLatestForMonitorIDs(context.Context, []int64) (map[int64][]*ChannelMonitorLatest, error) {
	r.loads++
	if r.fail {
		return nil, errors.New("unavailable")
	}
	return map[int64][]*ChannelMonitorLatest{1: {
		{Model: "flash", Status: MonitorStatusOperational, CheckedAt: time.Unix(1000, 0)},
		{Model: "pro", Status: MonitorStatusError, CheckedAt: time.Unix(995, 0)},
	}}, nil
}

func (*monitorSnapshotRepo) ComputeAvailabilityForMonitors(context.Context, []int64, int) (map[int64][]*ChannelMonitorAvailability, error) {
	return nil, nil
}
func (*monitorSnapshotRepo) ListRecentHistoryForMonitors(context.Context, []int64, map[int64]string, int) (map[int64][]*ChannelMonitorHistoryEntry, error) {
	return nil, nil
}

func TestChannelMonitorSnapshotPerModel(t *testing.T) {
	repo := &monitorSnapshotRepo{}
	svc := NewChannelMonitorService(repo, nil)
	views, err := svc.ListUserView(context.Background())
	require.NoError(t, err)
	require.Len(t, views, 1)
	require.Equal(t, 1, repo.loads)
	v := views[0]
	require.Equal(t, int64(1000), v.PrimaryCheckedAt.Unix())
	require.Equal(t, MonitorStatusError, v.ExtraModels[0].Status)
	require.Equal(t, int64(995), v.ExtraModels[0].CheckedAt.Unix())
	require.Nil(t, v.ExtraModels[1].CheckedAt)
	require.Equal(t, 130+int((monitorRequestTimeout+monitorPingTimeout+monitorRunOneBuffer).Seconds()), v.ValidForSeconds)
	repo.fail = true
	_, err = svc.ListUserView(context.Background())
	require.Error(t, err)
}

func TestRawChatTTFT(t *testing.T) {
	for _, payload := range []string{
		`{"choices":[{"delta":{"role":"assistant"}}]}`,
		`{"choices":[{"delta":{"content":"","reasoning_content":""}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"stop"}]}`,
		`{"choices":[],"usage":{"completion_tokens":1}}`,
		`{"error":{"message":"bad gateway"}}`, ": ping", "[DONE]", "{",
	} {
		require.False(t, rawChatStartsTTFT(payload), payload)
	}
	for _, payload := range []string{
		`{"choices":[{"delta":{"reasoning_content":"thinking"}}]}`,
		`{"choices":[{"delta":{"content":" "}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"function":{"arguments":"{}"}}]}}]}`,
	} {
		require.True(t, rawChatStartsTTFT(payload), payload)
	}
}

func TestSupportTicketDiagnosticIdentityAndMissingTTFT(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	svc := SupportTicketAIService{db: db}
	ctx := context.Background()
	mock.ExpectQuery(`FROM ops_error_logs WHERE user_id = \$1 AND .*client_request_id`).WithArgs(int64(11), "client:c1", "c1", "").WillReturnRows(sqlmock.NewRows([]string{"created_at", "request_id", "model", "platform", "status", "upstream", "phase", "type", "limited", "msg", "upmsg"}).AddRow(time.Now(), "r1", "deepseek-v4-pro", "deepseek", 502, nil, "routing", "internal", false, "unavailable", nil))
	e := svc.queryDiagErrorByRequestID(ctx, 11, "client:c1")
	require.NotNil(t, e)
	require.Equal(t, 502, e.StatusCode)
	mock.ExpectQuery(`FROM usage_logs WHERE user_id = \$1 AND request_id IN`).WithArgs(int64(11), "c1", "c1", "c1").WillReturnRows(sqlmock.NewRows([]string{"created_at", "request_id", "model", "in", "out", "cache", "duration", "ttft", "cost"}).AddRow(time.Now(), "client:c1", "deepseek-v4-pro", 1, 3, 0, 320, nil, 0))
	u := svc.queryDiagUsageByRequestID(ctx, 11, "c1")
	require.NotNil(t, u)
	require.Equal(t, "—", u.ttftLabel())
	require.NoError(t, mock.ExpectationsWereMet())
	for _, lang := range []string{"zh", "en"} {
		triage := &SupportTicketAITriage{RootCause: "upstream_outage"}
		diag := &SupportTicketDiagnostics{MatchedRequestID: "c1", MatchedError: e}
		reply := composeSystemOneReplyZH(triage, diag)
		if lang == "en" {
			reply = composeSystemOneReplyEN(triage, diag)
		}
		require.Contains(t, reply, "X-Client-Request-ID")
		require.Contains(t, reply, "CF-Ray")
		require.Contains(t, reply, "/monitor")
	}
}

func TestSupportTicketDiagnosticModelProbe(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	settings := newMemSupportTicketAISettingRepo()
	svc := SupportTicketAIService{db: db, settings: settings}
	mock.ExpectQuery(`SELECT m.provider, configured.model, .*jsonb_array_elements_text.*ORDER BY checked_at DESC, id DESC LIMIT 1`).WithArgs("pro", sqlmock.AnyArg()).WillReturnRows(sqlmock.NewRows([]string{"provider", "model", "status", "latency", "checked"}).AddRow("deepseek", "pro", "error", 45, time.Now()))
	rows := svc.queryDiagChannelIssues(context.Background(), "pro")
	require.Len(t, rows, 1)
	require.Equal(t, "pro", rows[0].Model)
	require.NoError(t, settings.Set(context.Background(), SettingKeyChannelMonitorMode, ChannelMonitorModeV2))
	require.Empty(t, svc.queryDiagChannelIssues(context.Background(), "pro"))
	require.NoError(t, mock.ExpectationsWereMet())
}
