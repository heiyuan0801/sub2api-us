package sharedgroups

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Invitation struct {
	ID      string    `json:"id"`
	Created time.Time `json:"created_at"`
	Expires time.Time `json:"expires_at"`
	MaxUses int       `json:"max_uses"`
	Uses    int       `json:"use_count"`
	URL     string    `json:"url,omitempty"`
}

type Preview struct {
	GroupID   string `json:"group_id"`
	Name      string `json:"name"`
	OwnerName string `json:"owner_name"`
	Count     int    `json:"member_count"`
	Joined    bool   `json:"joined"`
	Expired   bool   `json:"expired"`
}

func inviteDigest(token string) (string, error) {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(raw) != 32 || len(token) != 43 {
		return "", ErrInvite
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:]), nil
}

func (s *Store) Invite(ctx context.Context, uid int64, id string, hours, uses int) (Invitation, error) {
	if hours == 0 {
		hours = 24
	}
	if uses == 0 {
		uses = 1
	}
	if hours < 1 || hours > 168 || uses < 1 || uses > 200 {
		return Invitation{}, ErrInvalid
	}
	var out Invitation
	err := s.change(ctx, uid, id, true, func(tx *sql.Tx, g room) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM openmo_shared_group_invites WHERE group_id=$1 AND revoked_at IS NULL AND expires_at>clock_timestamp() AND use_count<max_uses`, id).Scan(&n); err != nil {
			return err
		}
		if n >= 50 {
			return ErrLimit
		}
		var raw [32]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return err
		}
		token := base64.RawURLEncoding.EncodeToString(raw[:])
		digest, err := inviteDigest(token)
		if err != nil {
			return err
		}
		out.ID = uuid.NewString()
		out.MaxUses = uses
		err = tx.QueryRowContext(ctx, `INSERT INTO openmo_shared_group_invites(id,group_id,token_hash,created_by_user_id,max_uses,created_at,expires_at)
    VALUES($1,$2,$3,$4,$5,clock_timestamp(),clock_timestamp()+ $6::integer * INTERVAL '1 hour') RETURNING created_at,expires_at`,
			out.ID, id, digest, uid, uses, hours).Scan(&out.Created, &out.Expires)
		if err == nil {
			out.URL = "https://openmo.dev/g#" + token
		}
		return err
	})
	if err != nil {
		return Invitation{}, err
	}
	return out, nil
}

func (s *Store) Invites(ctx context.Context, uid int64, id string) ([]Invitation, error) {
	result := []Invitation{}
	err := s.transaction(ctx, true, func(tx *sql.Tx) error {
		var owner int64
		err := tx.QueryRowContext(ctx, `SELECT owner_user_id FROM openmo_shared_groups WHERE id=$1 AND dissolved_at IS NULL`, id).Scan(&owner)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMissing
		}
		if err != nil {
			return err
		}
		if uid != owner {
			return ErrDenied
		}
		rows, err := tx.QueryContext(ctx, `SELECT id,created_at,expires_at,max_uses,use_count FROM openmo_shared_group_invites
   WHERE group_id=$1 AND revoked_at IS NULL AND expires_at>clock_timestamp() AND use_count<max_uses ORDER BY created_at DESC`, id)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var inv Invitation
			if err := rows.Scan(&inv.ID, &inv.Created, &inv.Expires, &inv.MaxUses, &inv.Uses); err != nil {
				return err
			}
			result = append(result, inv)
		}
		return rows.Err()
	})
	return result, err
}

func (s *Store) Revoke(ctx context.Context, uid int64, id, invite string) error {
	return s.change(ctx, uid, id, true, func(tx *sql.Tx, g room) error {
		var found string
		err := tx.QueryRowContext(ctx, `UPDATE openmo_shared_group_invites SET revoked_at=COALESCE(revoked_at,clock_timestamp())
   WHERE group_id=$1 AND id=$2 RETURNING id`, id, invite).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMissing
		}
		return err
	})
}

func preview(ctx context.Context, db queryer, uid int64, hash string) (Preview, error) {
	var p Preview
	var owner int64
	err := db.QueryRowContext(ctx, `SELECT g.id,g.name,g.owner_user_id,COALESCE(u.username,''),
 (SELECT COUNT(*) FROM openmo_shared_group_members WHERE group_id=g.id AND left_at IS NULL),
 (m.user_id IS NOT NULL AND m.left_at IS NULL),
 (i.revoked_at IS NOT NULL OR i.expires_at<=clock_timestamp() OR i.use_count>=i.max_uses
 OR COALESCE(m.removed AND m.left_at>=i.created_at,FALSE))
 FROM openmo_shared_group_invites i JOIN openmo_shared_groups g ON i.group_id=g.id
 JOIN users u ON u.id=g.owner_user_id
 LEFT JOIN openmo_shared_group_members m ON m.group_id=g.id AND m.user_id=$2
 WHERE i.token_hash=$1 AND g.dissolved_at IS NULL AND u.deleted_at IS NULL AND u.status='active'`, hash, uid).
		Scan(&p.GroupID, &p.Name, &owner, &p.OwnerName, &p.Count, &p.Joined, &p.Expired)
	if errors.Is(err, sql.ErrNoRows) {
		return Preview{}, ErrInvite
	}
	if err != nil {
		return Preview{}, err
	}
	if p.Expired && !p.Joined {
		return Preview{}, ErrInvite
	}
	p.OwnerName = publicName(p.OwnerName, owner)
	return p, nil
}

func (s *Store) Preview(ctx context.Context, uid int64, token string) (Preview, error) {
	hash, err := inviteDigest(token)
	if err != nil {
		return Preview{}, err
	}
	return preview(ctx, s.db, uid, hash)
}

func (s *Store) Accept(ctx context.Context, uid int64, token string) (string, error) {
	hash, err := inviteDigest(token)
	if err != nil {
		return "", err
	}
	var id string
	err = s.transaction(ctx, false, func(tx *sql.Tx) error {
		if err := activeUser(ctx, tx, uid, true); err != nil {
			return err
		}
		err := tx.QueryRowContext(ctx, `SELECT group_id FROM openmo_shared_group_invites WHERE token_hash=$1`, hash).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInvite
		}
		if err != nil {
			return err
		}
		g, err := lockRoom(ctx, tx, id)
		if err != nil {
			return err
		}
		p, err := preview(ctx, tx, uid, hash)
		if err != nil {
			return err
		}
		if p.Joined {
			return nil
		}
		if p.Count >= 50 {
			return ErrLimit
		}
		var total int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM openmo_shared_group_members WHERE user_id=$1 AND left_at IS NULL`, uid).Scan(&total); err != nil {
			return err
		}
		if total >= 100 {
			return ErrLimit
		}
		var used int
		err = tx.QueryRowContext(ctx, `UPDATE openmo_shared_group_invites SET use_count=use_count+1
   WHERE token_hash=$1 AND group_id=$2 AND revoked_at IS NULL AND expires_at>clock_timestamp() AND use_count<max_uses RETURNING use_count`, hash, id).Scan(&used)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInvite
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO openmo_shared_group_members(group_id,user_id,joined_seq,last_read_seq)
   VALUES($1,$2,$3,$3) ON CONFLICT(group_id,user_id) DO UPDATE SET joined_at=clock_timestamp(),left_at=NULL,removed=FALSE,
    joined_seq=EXCLUDED.joined_seq,last_read_seq=EXCLUDED.last_read_seq`, id, uid, g.seq)
		if err != nil {
			return err
		}
		return touch(ctx, tx, id)
	})
	if err != nil {
		return "", err
	}
	return id, nil
}
