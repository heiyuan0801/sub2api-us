package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const supportTicketColumns = `id, user_id, subject, request_id, status, ai_triage, created_at, updated_at`
const supportTicketListScope = ` FROM support_tickets WHERE ($1 OR user_id = $2) AND ($3 = '' OR status = $3)`
const supportTicketDetailScope = ` FROM support_tickets WHERE id = $1 AND ($2 OR user_id = $3)`

type supportTicketRepository struct {
	db *sql.DB
}

func NewSupportTicketRepository(db *sql.DB) service.SupportTicketRepository {
	return &supportTicketRepository{db: db}
}

func (r *supportTicketRepository) List(ctx context.Context, actor service.SupportTicketActor, status string, offset int64, limit int) ([]service.SupportTicket, int64, error) {
	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*)`+supportTicketListScope, actor.Staff, actor.UserID, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	items := make([]service.SupportTicket, 0, limit)
	if offset >= total {
		return items, total, nil
	}
	rows, err := r.db.QueryContext(ctx, `SELECT `+supportTicketColumns+supportTicketListScope+
		` ORDER BY updated_at DESC, id DESC LIMIT $4 OFFSET $5`, actor.Staff, actor.UserID, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		item, err := scanSupportTicket(rows, actor.Staff)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *supportTicketRepository) Get(ctx context.Context, actor service.SupportTicketActor, id int64) (*service.SupportTicketDetail, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	detail, err := loadSupportTicket(ctx, tx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if actor.RecordRead && actor.UserID > 0 {
		if actor.Staff {
			_, _ = r.db.ExecContext(ctx, `UPDATE support_tickets SET staff_last_read_at = clock_timestamp() WHERE id = $1`, id)
		} else {
			_, _ = r.db.ExecContext(ctx, `UPDATE support_tickets SET user_last_read_at = clock_timestamp() WHERE id = $1 AND user_id = $2`, id, actor.UserID)
		}
	}
	return detail, nil
}

func (r *supportTicketRepository) Create(ctx context.Context, userID int64, input service.NewSupportTicket) (*service.SupportTicketDetail, error) {
	actor := service.SupportTicketActor{UserID: userID}
	return r.mutate(ctx, actor, func(tx *sql.Tx) (int64, error) {
		var id int64
		err := tx.QueryRowContext(ctx, `INSERT INTO support_tickets (user_id, subject, request_id, user_last_read_at) VALUES ($1, $2, $3, clock_timestamp()) RETURNING id`,
			userID, input.Subject, input.RequestID).Scan(&id)
		if err != nil {
			return 0, err
		}
		err = insertSupportTicketMessage(ctx, tx, id, sql.NullInt64{Int64: userID, Valid: true}, service.SupportTicketRoleUser, service.SupportTicketEmailCreated, input.NewSupportTicketMessage)
		return id, err
	})
}

func (r *supportTicketRepository) Reply(ctx context.Context, actor service.SupportTicketActor, id int64, input service.NewSupportTicketMessage) (*service.SupportTicketDetail, error) {
	return r.mutate(ctx, actor, func(tx *sql.Tx) (int64, error) {
		var status string
		// Serialize replies and closes for this ticket before writing a message.
		if err := tx.QueryRowContext(ctx, `SELECT status`+supportTicketDetailScope+` FOR UPDATE`, id, actor.Staff, actor.UserID).Scan(&status); err != nil {
			return 0, supportTicketLookupError(err)
		}
		if status == service.SupportTicketClosed {
			return 0, service.ErrSupportTicketClosed
		}
		role, newStatus, emailEvent := service.SupportTicketRoleUser, service.SupportTicketOpen, service.SupportTicketEmailUserReply
		updateSQL := `UPDATE support_tickets SET status = $2, updated_at = clock_timestamp(), user_last_read_at = clock_timestamp() WHERE id = $1`
		if actor.Staff {
			role, newStatus, emailEvent = service.SupportTicketRoleStaff, service.SupportTicketAnswered, service.SupportTicketEmailStaffReply
			updateSQL = `UPDATE support_tickets SET status = $2, updated_at = clock_timestamp(), staff_last_read_at = clock_timestamp() WHERE id = $1`
		}
		if err := insertSupportTicketMessage(ctx, tx, id, sql.NullInt64{Int64: actor.UserID, Valid: actor.UserID > 0}, role, emailEvent, input); err != nil {
			return 0, err
		}
		_, err := tx.ExecContext(ctx, updateSQL, id, newStatus)
		return id, err
	})
}

func (r *supportTicketRepository) SaveAssistantReply(ctx context.Context, id int64, body string, triage *service.SupportTicketAITriage, keepOpen bool) (*service.SupportTicketDetail, error) {
	actor := service.SupportTicketActor{Staff: true}
	return r.mutate(ctx, actor, func(tx *sql.Tx) (int64, error) {
		var status string
		if err := tx.QueryRowContext(ctx, `SELECT status FROM support_tickets WHERE id = $1 FOR UPDATE`, id).Scan(&status); err != nil {
			return 0, supportTicketLookupError(err)
		}
		if status == service.SupportTicketClosed {
			return 0, service.ErrSupportTicketClosed
		}
		if err := insertSupportTicketMessage(ctx, tx, id, sql.NullInt64{}, service.SupportTicketRoleAssistant, service.SupportTicketEmailStaffReply, service.NewSupportTicketMessage{Body: body}); err != nil {
			return 0, err
		}
		newStatus := service.SupportTicketAnswered
		if keepOpen {
			newStatus = service.SupportTicketOpen
		}
		triageJSON, err := marshalAITriage(triage)
		if err != nil {
			return 0, err
		}
		if triageJSON.Valid {
			_, err = tx.ExecContext(ctx, `UPDATE support_tickets SET status = $2, ai_triage = $3::jsonb, updated_at = clock_timestamp() WHERE id = $1`, id, newStatus, triageJSON.String)
		} else {
			_, err = tx.ExecContext(ctx, `UPDATE support_tickets SET status = $2, updated_at = clock_timestamp() WHERE id = $1`, id, newStatus)
		}
		return id, err
	})
}

func (r *supportTicketRepository) SaveAITriage(ctx context.Context, id int64, triage *service.SupportTicketAITriage) error {
	triageJSON, err := marshalAITriage(triage)
	if err != nil || !triageJSON.Valid {
		return err
	}
	res, err := r.db.ExecContext(ctx, `UPDATE support_tickets SET ai_triage = $2::jsonb WHERE id = $1`, id, triageJSON.String)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return service.ErrSupportTicketNotFound
	}
	return nil
}

func (r *supportTicketRepository) Close(ctx context.Context, actor service.SupportTicketActor, id int64) (*service.SupportTicketDetail, error) {
	return r.mutate(ctx, actor, func(tx *sql.Tx) (int64, error) {
		var closedID int64
		err := tx.QueryRowContext(ctx, `UPDATE support_tickets SET status = 'closed', updated_at = CASE
			WHEN status = 'closed' THEN updated_at ELSE clock_timestamp() END
			WHERE id = $1 AND ($2 OR user_id = $3) RETURNING id`, id, actor.Staff, actor.UserID).Scan(&closedID)
		return closedID, supportTicketLookupError(err)
	})
}

// RecallMessage deletes a staff or AI assistant reply atomically, cancels any
// unsent email notification in support_ticket_email_outbox, and reopens an
// answered ticket if the latest remaining message is from the user.
func (r *supportTicketRepository) RecallMessage(ctx context.Context, ticketID, messageID int64) (*service.SupportTicketDetail, error) {
	actor := service.SupportTicketActor{Staff: true}
	return r.mutate(ctx, actor, func(tx *sql.Tx) (int64, error) {
		var status string
		if err := tx.QueryRowContext(ctx, `SELECT status FROM support_tickets WHERE id = $1 FOR UPDATE`, ticketID).Scan(&status); err != nil {
			return 0, supportTicketLookupError(err)
		}
		if status == service.SupportTicketClosed {
			return 0, service.ErrSupportTicketClosed
		}
		var role string
		if err := tx.QueryRowContext(ctx,
			`SELECT role FROM support_ticket_messages WHERE id = $1 AND ticket_id = $2`,
			messageID, ticketID,
		).Scan(&role); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return 0, service.ErrSupportTicketMessageNotFound
			}
			return 0, err
		}
		if role != service.SupportTicketRoleStaff && role != service.SupportTicketRoleAssistant {
			return 0, service.ErrSupportTicketMessageNotFound
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM support_ticket_email_outbox WHERE message_id = $1`, messageID); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM support_ticket_messages WHERE id = $1 AND ticket_id = $2`, messageID, ticketID); err != nil {
			return 0, err
		}

		nextStatus := status
		if status == service.SupportTicketAnswered {
			var latestRole string
			err := tx.QueryRowContext(ctx,
				`SELECT role FROM support_ticket_messages WHERE ticket_id = $1 ORDER BY created_at DESC, id DESC LIMIT 1`,
				ticketID,
			).Scan(&latestRole)
			if err != nil || latestRole == service.SupportTicketRoleUser {
				nextStatus = service.SupportTicketOpen
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE support_tickets SET status = $2, updated_at = clock_timestamp() WHERE id = $1`, ticketID, nextStatus); err != nil {
			return 0, err
		}
		return ticketID, nil
	})
}

func insertSupportTicketMessage(ctx context.Context, tx *sql.Tx, ticketID int64, authorID sql.NullInt64, role, emailEvent string, input service.NewSupportTicketMessage) error {
	var messageID int64
	if err := tx.QueryRowContext(ctx, `INSERT INTO support_ticket_messages (ticket_id, author_id, role, body, created_at)
		VALUES ($1, $2, $3, $4, clock_timestamp()) RETURNING id`, ticketID, authorID, role, input.Body).Scan(&messageID); err != nil {
		return err
	}
	for _, image := range input.Images {
		if _, err := tx.ExecContext(ctx, `INSERT INTO support_ticket_attachments (message_id, file_name, content_type, width, height, data)
			VALUES ($1, $2, $3, $4, $5, $6)`, messageID, image.FileName, image.ContentType, image.Width, image.Height, image.Data); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO support_ticket_email_outbox (message_id, event) VALUES ($1, $2)`, messageID, emailEvent)
	return err
}

func (r *supportTicketRepository) GetAttachment(ctx context.Context, actor service.SupportTicketActor, ticketID, attachmentID int64) (*service.SupportTicketImage, error) {
	var image service.SupportTicketImage
	err := r.db.QueryRowContext(ctx, `
		SELECT a.id, a.file_name, a.content_type, a.size, a.width, a.height, a.data
		FROM support_ticket_attachments AS a
		JOIN support_ticket_messages AS m ON m.id = a.message_id
		JOIN support_tickets AS t ON t.id = m.ticket_id
		WHERE a.id = $1 AND t.id = $2 AND ($3 OR t.user_id = $4)`,
		attachmentID, ticketID, actor.Staff, actor.UserID).Scan(&image.ID, &image.FileName, &image.ContentType, &image.Size, &image.Width, &image.Height, &image.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrTicketImageNotFound
	}
	if err != nil {
		return nil, err
	}
	return &image, nil
}

func (r *supportTicketRepository) mutate(ctx context.Context, actor service.SupportTicketActor, write func(*sql.Tx) (int64, error)) (*service.SupportTicketDetail, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	id, err := write(tx)
	if err != nil {
		return nil, err
	}
	detail, err := loadSupportTicket(ctx, tx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return detail, nil
}

func loadSupportTicket(ctx context.Context, tx *sql.Tx, actor service.SupportTicketActor, id int64) (*service.SupportTicketDetail, error) {
	ticket, err := scanSupportTicket(tx.QueryRowContext(ctx, `SELECT `+supportTicketColumns+supportTicketDetailScope, id, actor.Staff, actor.UserID), actor.Staff)
	if err != nil {
		return nil, supportTicketLookupError(err)
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, role, body, created_at FROM support_ticket_messages WHERE ticket_id = $1 ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	messages := []service.SupportTicketMessage{}
	messageIndexes := make(map[int64]int)
	for rows.Next() {
		var message service.SupportTicketMessage
		if err := rows.Scan(&message.ID, &message.Role, &message.Body, &message.CreatedAt); err != nil {
			return nil, err
		}
		messageIndexes[message.ID] = len(messages)
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(messages) > 0 {
		if err := loadSupportTicketAttachments(ctx, tx, id, messages, messageIndexes); err != nil {
			return nil, err
		}
	}
	return &service.SupportTicketDetail{Ticket: ticket, Messages: messages}, nil
}

func loadSupportTicketAttachments(ctx context.Context, tx *sql.Tx, ticketID int64, messages []service.SupportTicketMessage, indexes map[int64]int) error {
	rows, err := tx.QueryContext(ctx, `
		SELECT a.message_id, a.id, a.file_name, a.content_type, a.size, a.width, a.height
		FROM support_ticket_attachments AS a
		JOIN support_ticket_messages AS m ON m.id = a.message_id
		WHERE m.ticket_id = $1 ORDER BY a.message_id, a.id`, ticketID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var messageID int64
		var attachment service.SupportTicketAttachment
		if err := rows.Scan(&messageID, &attachment.ID, &attachment.FileName, &attachment.ContentType, &attachment.Size, &attachment.Width, &attachment.Height); err != nil {
			return err
		}
		message := &messages[indexes[messageID]]
		message.Attachments = append(message.Attachments, attachment)
	}
	return rows.Err()
}

func scanSupportTicket(row interface{ Scan(...any) error }, includeTriage bool) (service.SupportTicket, error) {
	var ticket service.SupportTicket
	var triageRaw sql.NullString
	err := row.Scan(&ticket.ID, &ticket.UserID, &ticket.Subject, &ticket.RequestID, &ticket.Status, &triageRaw, &ticket.CreatedAt, &ticket.UpdatedAt)
	if err != nil {
		return ticket, err
	}
	if includeTriage && triageRaw.Valid && triageRaw.String != "" {
		var parsed service.SupportTicketAITriage
		if jsonErr := json.Unmarshal([]byte(triageRaw.String), &parsed); jsonErr == nil {
			ticket.AITriage = &parsed
		}
	}
	return ticket, nil
}

func marshalAITriage(triage *service.SupportTicketAITriage) (sql.NullString, error) {
	if triage == nil {
		return sql.NullString{}, nil
	}
	data, err := json.Marshal(triage)
	if err != nil {
		return sql.NullString{}, err
	}
	return sql.NullString{String: string(data), Valid: true}, nil
}

func supportTicketLookupError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrSupportTicketNotFound
	}
	return err
}
