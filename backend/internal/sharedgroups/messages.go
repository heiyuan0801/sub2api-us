package sharedgroups

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type Send struct {
	ClientID string `json:"client_msg_id"`
	Kind     string `json:"sender_kind"`
	Bot      string `json:"sender_companion_id,omitempty"`
	Text     string `json:"content_text"`
}

func (input *Send) clean() bool {
	input.Text = strings.TrimSpace(input.Text)
	if !keyPattern.MatchString(input.ClientID) || input.Text == "" || len(input.Text) > 12000 ||
		!utf8.ValidString(input.Text) || utf8.RuneCountInString(input.Text) > 8000 || strings.ContainsRune(input.Text, 0) {
		return false
	}
	return input.Kind == "human" && input.Bot == "" || input.Kind == "companion" && validID(input.Bot)
}

type Message struct {
	Send
	ID      string    `json:"id"`
	Seq     int64     `json:"seq"`
	Sender  int64     `json:"sender_user_id,string"`
	Name    string    `json:"sender_name"`
	BotName string    `json:"companion_name,omitempty"`
	Created time.Time `json:"created_at"`
}
type Page struct {
	Messages []Message `json:"messages"`
	Next     int64     `json:"next_seq"`
	Revision int64     `json:"revision"`
	More     bool      `json:"has_more"`
}

const messageSQL = `SELECT m.id,m.seq,m.sender_user_id,m.sender_kind,COALESCE(m.sender_companion_id,''),m.content_text,m.created_at,
 CASE WHEN u.deleted_at IS NULL THEN COALESCE(u.username,'') ELSE '' END,COALESCE(b.name,''),CASE WHEN m.sender_user_id=$2 THEN m.client_msg_id ELSE '' END
 FROM openmo_shared_group_messages m
 JOIN users u ON u.id=m.sender_user_id
 LEFT JOIN openmo_shared_group_companions b ON b.group_id=m.group_id AND b.owner_user_id=m.sender_user_id AND b.id=m.sender_companion_id
 WHERE m.group_id=$1`

func (m *Message) scan(row scanner) error {
	err := row.Scan(&m.ID, &m.Seq, &m.Sender, &m.Kind, &m.Bot, &m.Text, &m.Created, &m.Name, &m.BotName, &m.ClientID)
	if err == nil {
		m.Name = publicName(m.Name, m.Sender)
	}
	return err
}

func (s *Store) Post(ctx context.Context, uid int64, id string, input Send) (Message, error) {
	if !input.clean() {
		return Message{}, ErrInvalid
	}
	var m Message
	err := s.change(ctx, uid, id, false, func(tx *sql.Tx, g room) error {
		if input.Kind == "companion" {
			var owned bool
			err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM openmo_shared_group_companions
    WHERE group_id=$1 AND id=$2 AND owner_user_id=$3 AND removed_at IS NULL)`, id, input.Bot, uid).Scan(&owned)
			if err != nil {
				return err
			}
			if !owned {
				return ErrDenied
			}
		}
		err := m.scan(tx.QueryRowContext(ctx, messageSQL+` AND m.sender_user_id=$2 AND m.client_msg_id=$3`, id, uid, input.ClientID))
		if err == nil {
			if m.Send != input || m.Seq <= g.joined {
				return ErrConflict
			}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		seq := g.seq + 1
		_, err = tx.ExecContext(ctx, `INSERT INTO openmo_shared_group_messages
   (id,group_id,seq,client_msg_id,sender_kind,sender_user_id,sender_companion_id,content_text,created_at)
   VALUES($1,$2,$3,$4,$5,$6,NULLIF($7,''),$8,clock_timestamp())`,
			uuid.NewString(), id, seq, input.ClientID, input.Kind, uid, input.Bot, input.Text)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE openmo_shared_groups SET next_seq=$2,updated_at=clock_timestamp() WHERE id=$1`, id, seq); err != nil {
			return err
		}
		return m.scan(tx.QueryRowContext(ctx, messageSQL+` AND m.seq=$3`, id, uid, seq))
	})
	if err != nil {
		return Message{}, err
	}
	return m, nil
}

func (s *Store) Messages(ctx context.Context, uid int64, id string, after, before *int64, limit int) (Page, error) {
	if limit < 1 || limit > 100 || (after != nil && before != nil) || (after != nil && *after < 0) || (before != nil && *before < 1) {
		return Page{}, ErrInvalid
	}
	p := Page{Messages: []Message{}}
	err := s.transaction(ctx, true, func(tx *sql.Tx) error {
		var joined int64
		err := tx.QueryRowContext(ctx, `SELECT g.next_seq,g.revision,m.joined_seq
    FROM openmo_shared_groups g JOIN openmo_shared_group_members m ON g.id=m.group_id
    WHERE g.id=$1 AND g.dissolved_at IS NULL AND m.user_id=$2 AND m.left_at IS NULL`, id, uid).
			Scan(&p.Next, &p.Revision, &joined)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMissing
		}
		if err != nil {
			return err
		}
		bound := p.Next
		if before != nil {
			bound = min(*before-1, bound)
		}
		statement := messageSQL + ` AND m.seq>$3 AND m.seq<=$4 ORDER BY m.seq DESC LIMIT $5`
		if after != nil {
			joined = max(joined, *after)
			statement = messageSQL + ` AND m.seq>$3 AND m.seq<=$4 ORDER BY m.seq ASC LIMIT $5`
		}
		rows, err := tx.QueryContext(ctx, statement, id, uid, joined, bound, limit+1)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			if len(p.Messages) == limit {
				p.More = true
				break
			}
			var message Message
			if err = message.scan(rows); err != nil {
				return err
			}
			p.Messages = append(p.Messages, message)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if after == nil {
			slices.Reverse(p.Messages)
		}
		return nil
	})
	if err != nil {
		return Page{}, err
	}
	return p, nil
}
