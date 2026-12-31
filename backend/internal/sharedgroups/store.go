package sharedgroups

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrInvalid   = errors.New("invalid group request")
	ErrDenied    = errors.New("group permission denied")
	ErrMissing   = errors.New("group resource not found")
	ErrConflict  = errors.New("group has changed")
	ErrLimit     = errors.New("group limit reached")
	ErrInvite    = errors.New("invitation is no longer valid")
	keyPattern   = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,127}$")
	colorPattern = regexp.MustCompile("^#[a-fA-F0-9]{6}$")
)

type Store struct{ db *sql.DB }

func New(db *sql.DB) *Store { return &Store{db: db} }

type Summary struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Owner    int64     `json:"owner_user_id,string"`
	Seq      int64     `json:"next_seq"`
	Read     int64     `json:"last_read_seq"`
	Unread   int64     `json:"unread_count"`
	Revision int64     `json:"revision"`
	Updated  time.Time `json:"updated_at"`
	Members  int       `json:"member_count"`
	Bots     int       `json:"companion_count"`
	Last     string    `json:"last_message"`
}

type Member struct {
	UserID int64     `json:"user_id,string"`
	Name   string    `json:"name"`
	Role   string    `json:"role"`
	Joined time.Time `json:"joined_at"`
}

type Profile struct {
	Name        string `json:"name"`
	Avatar      string `json:"avatar"`
	Color       string `json:"avatar_color"`
	Description string `json:"description"`
}
type Companion struct {
	Profile
	ID      string `json:"id"`
	Owner   int64  `json:"owner_user_id,string"`
	Owned   bool   `json:"is_owned"`
	LocalID string `json:"local_bot_id,omitempty"`
}
type Detail struct {
	Summary
	Members    []Member    `json:"members"`
	Companions []Companion `json:"companions"`
}
type room struct {
	owner, seq, revision, joined int64
}
type queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func validText(s string, max int) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= max &&
		!strings.ContainsAny(s, "\u202a\u202b\u202c\u202d\u202e\u2066\u2067\u2068\u2069") && strings.IndexFunc(s, unicode.IsControl) < 0
}

func validName(s string, max int) bool { return s != "" && validText(s, max) }

func publicName(name string, id int64) string {
	name = strings.TrimSpace(name)
	if !validName(name, 64) || strings.Contains(name, "@") {
		return "user_" + strconv.FormatInt(id, 10)
	}
	return name
}

func validID(id string) bool {
	u, err := uuid.Parse(id)
	return err == nil && u.String() == id
}

func (p *Profile) clean() bool {
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	if !validName(p.Name, 40) || !validText(p.Description, 120) || (p.Color != "" && !colorPattern.MatchString(p.Color)) {
		return false
	}
	switch p.Avatar {
	case "", "openmo", "dash", "lizi":
		return true
	}
	r, n := utf8.DecodeRuneInString(p.Avatar)
	return len(p.Avatar) == n && ((r >= 0x1f300 && r <= 0x1faff) || (r >= 0x2600 && r <= 0x27bf))
}

func (s *Store) transaction(ctx context.Context, read bool, f func(*sql.Tx) error) error {
	var opts *sql.TxOptions
	if read {
		opts = &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead}
	}
	tx, err := s.db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err = f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func activeUser(ctx context.Context, tx *sql.Tx, uid int64, creating bool) error {
	statement := `SELECT id FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active' FOR SHARE`
	if creating {
		statement = `SELECT id FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active' FOR UPDATE`
	}
	var id int64
	err := tx.QueryRowContext(ctx, statement, uid).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrDenied
	}
	return err
}

func lockRoom(ctx context.Context, tx *sql.Tx, id string) (room, error) {
	var g room
	if !validID(id) {
		return g, ErrMissing
	}
	err := tx.QueryRowContext(ctx, `SELECT owner_user_id,next_seq,revision FROM openmo_shared_groups WHERE id=$1 AND dissolved_at IS NULL FOR UPDATE`, id).Scan(&g.owner, &g.seq, &g.revision)
	if errors.Is(err, sql.ErrNoRows) {
		return g, ErrMissing
	}
	return g, err
}

func (s *Store) change(ctx context.Context, uid int64, id string, ownerOnly bool, f func(*sql.Tx, room) error) error {
	return s.transaction(ctx, false, func(tx *sql.Tx) error {
		if err := activeUser(ctx, tx, uid, false); err != nil {
			return err
		}
		g, err := lockRoom(ctx, tx, id)
		if err != nil {
			return err
		}
		if ownerOnly && uid != g.owner {
			return ErrDenied
		}
		err = tx.QueryRowContext(ctx, `SELECT joined_seq FROM openmo_shared_group_members WHERE group_id=$1 AND user_id=$2 AND left_at IS NULL`, id, uid).Scan(&g.joined)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrDenied
		}
		if err != nil {
			return err
		}
		return f(tx, g)
	})
}

func touch(ctx context.Context, tx *sql.Tx, id string) error {
	_, err := tx.ExecContext(ctx, `UPDATE openmo_shared_groups SET revision=revision+1,updated_at=clock_timestamp() WHERE id=$1`, id)
	return err
}

func (s *Store) Create(ctx context.Context, user int64, name string) (string, error) {
	name = strings.TrimSpace(name)
	if !validName(name, 60) {
		return "", ErrInvalid
	}
	id := uuid.NewString()
	err := s.transaction(ctx, false, func(tx *sql.Tx) error {
		if err := activeUser(ctx, tx, user, true); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM openmo_shared_groups WHERE owner_user_id=$1 AND dissolved_at IS NULL`, user).Scan(&n); err != nil {
			return err
		}
		if n >= 20 {
			return ErrLimit
		}
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM openmo_shared_group_members WHERE user_id=$1 AND left_at IS NULL`, user).Scan(&n); err != nil {
			return err
		}
		if n >= 100 {
			return ErrLimit
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO openmo_shared_groups(id,name,owner_user_id) VALUES($1,$2,$3)`, id, name, user); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO openmo_shared_group_members(group_id,user_id) VALUES($1,$2)`, id, user)
		return err
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

const summarySQL = `SELECT g.id,g.name,g.owner_user_id,g.next_seq,m.last_read_seq,g.next_seq-m.last_read_seq,g.revision,g.updated_at,
 (SELECT COUNT(*) FROM openmo_shared_group_members WHERE group_id=g.id AND left_at IS NULL),
 (SELECT COUNT(*) FROM openmo_shared_group_companions WHERE group_id=g.id AND removed_at IS NULL),
 COALESCE((SELECT LEFT(content_text,140) FROM openmo_shared_group_messages WHERE group_id=g.id AND seq=g.next_seq AND seq>m.joined_seq),'')
 FROM openmo_shared_groups g JOIN openmo_shared_group_members m ON m.group_id=g.id
 WHERE m.user_id=$1 AND g.dissolved_at IS NULL AND m.left_at IS NULL`

type scanner interface{ Scan(...any) error }

func (g *Summary) scan(row scanner) error {
	return row.Scan(&g.ID, &g.Name, &g.Owner, &g.Seq, &g.Read, &g.Unread, &g.Revision, &g.Updated, &g.Members, &g.Bots, &g.Last)
}

func (s *Store) List(ctx context.Context, uid int64) ([]Summary, error) {
	rows, err := s.db.QueryContext(ctx, summarySQL+` ORDER BY g.updated_at DESC,g.id`, uid)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	groups := []Summary{}
	for rows.Next() {
		var item Summary
		if err := item.scan(rows); err != nil {
			return nil, err
		}
		groups = append(groups, item)
	}
	return groups, rows.Err()
}

func (s *Store) Detail(ctx context.Context, uid int64, id string) (Detail, error) {
	out := Detail{Members: []Member{}, Companions: []Companion{}}
	err := s.transaction(ctx, true, func(tx *sql.Tx) error {
		err := out.Summary.scan(tx.QueryRowContext(ctx, summarySQL+` AND g.id=$2`, uid, id))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMissing
		}
		if err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, `SELECT m.user_id,COALESCE(u.username,''),m.joined_at FROM openmo_shared_group_members m
    JOIN users u ON u.id=m.user_id WHERE m.group_id=$1 AND m.left_at IS NULL ORDER BY m.joined_at,m.user_id`, id)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			m := Member{Role: "member"}
			if err := rows.Scan(&m.UserID, &m.Name, &m.Joined); err != nil {
				return err
			}
			m.Name = publicName(m.Name, m.UserID)
			if m.UserID == out.Owner {
				m.Role = "owner"
			}
			out.Members = append(out.Members, m)
		}
		if err = rows.Err(); err != nil {
			return err
		}
		bots, err := tx.QueryContext(ctx, `SELECT id,owner_user_id,name,avatar,avatar_color,description,
      CASE WHEN owner_user_id=$2 THEN local_bot_id ELSE '' END
    FROM openmo_shared_group_companions WHERE group_id=$1 AND removed_at IS NULL ORDER BY created_at,id`, id, uid)
		if err != nil {
			return err
		}
		defer func() { _ = bots.Close() }()
		for bots.Next() {
			var c Companion
			if err := bots.Scan(&c.ID, &c.Owner, &c.Name, &c.Avatar, &c.Color, &c.Description, &c.LocalID); err != nil {
				return err
			}
			c.Owned = c.Owner == uid
			out.Companions = append(out.Companions, c)
		}
		return bots.Err()
	})
	return out, err
}

func (s *Store) Rename(ctx context.Context, uid int64, id, name string, revision int64) error {
	name = strings.TrimSpace(name)
	if !validName(name, 60) || revision < 1 {
		return ErrInvalid
	}
	return s.change(ctx, uid, id, true, func(tx *sql.Tx, g room) error {
		if g.revision != revision {
			return ErrConflict
		}
		_, err := tx.ExecContext(ctx, `UPDATE openmo_shared_groups SET name=$1,revision=revision+1,updated_at=clock_timestamp() WHERE id=$2`, name, id)
		return err
	})
}
