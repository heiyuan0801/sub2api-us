package sharedgroups

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
)

func (s *Store) Dissolve(ctx context.Context, uid int64, id string) error {
	return s.change(ctx, uid, id, true, func(tx *sql.Tx, g room) error {
		for _, statement := range []string{
			`UPDATE openmo_shared_groups SET dissolved_at=clock_timestamp(),revision=revision+1 WHERE id=$1`,
			`UPDATE openmo_shared_group_members SET left_at=clock_timestamp() WHERE group_id=$1 AND left_at IS NULL`,
			`UPDATE openmo_shared_group_companions SET removed_at=clock_timestamp() WHERE group_id=$1 AND removed_at IS NULL`,
			`UPDATE openmo_shared_group_invites SET revoked_at=clock_timestamp() WHERE group_id=$1 AND revoked_at IS NULL`,
		} {
			if _, err := tx.ExecContext(ctx, statement, id); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) RemoveMember(ctx context.Context, uid int64, id string, target int64) error {
	return s.change(ctx, uid, id, false, func(tx *sql.Tx, g room) error {
		if target == g.owner || (uid != target && uid != g.owner) {
			return ErrDenied
		}
		var member int64
		err := tx.QueryRowContext(ctx, `UPDATE openmo_shared_group_members SET left_at=clock_timestamp(),removed=$3
   WHERE group_id=$1 AND user_id=$2 AND left_at IS NULL RETURNING user_id`, id, target, uid != target).Scan(&member)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrMissing
		}
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE openmo_shared_group_companions SET removed_at=clock_timestamp()
    WHERE group_id=$1 AND owner_user_id=$2 AND removed_at IS NULL`, id, target); err != nil {
			return err
		}
		return touch(ctx, tx, id)
	})
}

func (s *Store) AddCompanion(ctx context.Context, uid int64, id, localID string, p Profile) (string, error) {
	if !keyPattern.MatchString(localID) || !p.clean() {
		return "", ErrInvalid
	}
	bot := uuid.NewString()
	err := s.change(ctx, uid, id, false, func(tx *sql.Tx, g room) error {
		var total int
		var duplicate bool
		err := tx.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(BOOL_OR(local_bot_id=$3),FALSE) FROM openmo_shared_group_companions
    WHERE group_id=$1 AND owner_user_id=$2 AND removed_at IS NULL`, id, uid, localID).Scan(&total, &duplicate)
		if err != nil {
			return err
		}
		if duplicate {
			return ErrConflict
		}
		if total >= 5 {
			return ErrLimit
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO openmo_shared_group_companions(id,group_id,owner_user_id,local_bot_id,name,avatar,avatar_color,description)
   VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, bot, id, uid, localID, p.Name, p.Avatar, p.Color, p.Description)
		if err != nil {
			return err
		}
		return touch(ctx, tx, id)
	})
	if err != nil {
		return "", err
	}
	return bot, nil
}

func (s *Store) EditCompanion(ctx context.Context, uid int64, id, bot string, p Profile) error {
	if !p.clean() {
		return ErrInvalid
	}
	return s.change(ctx, uid, id, false, func(tx *sql.Tx, g room) error {
		var changed string
		err := tx.QueryRowContext(ctx, `UPDATE openmo_shared_group_companions SET name=$4,avatar=$5,avatar_color=$6,description=$7,updated_at=clock_timestamp()
   WHERE group_id=$1 AND id=$2 AND owner_user_id=$3 AND removed_at IS NULL RETURNING id`, id, bot, uid, p.Name, p.Avatar, p.Color, p.Description).Scan(&changed)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrDenied
		}
		if err != nil {
			return err
		}
		return touch(ctx, tx, id)
	})
}

func (s *Store) RemoveCompanion(ctx context.Context, uid int64, id, bot string) error {
	return s.change(ctx, uid, id, false, func(tx *sql.Tx, g room) error {
		var removed string
		err := tx.QueryRowContext(ctx, `UPDATE openmo_shared_group_companions SET removed_at=clock_timestamp()
   WHERE group_id=$1 AND id=$2 AND (owner_user_id=$3 OR $4) AND removed_at IS NULL RETURNING id`, id, bot, uid, uid == g.owner).Scan(&removed)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrDenied
		}
		if err != nil {
			return err
		}
		return touch(ctx, tx, id)
	})
}

func (s *Store) Read(ctx context.Context, uid int64, id string, seq int64) error {
	if seq < 0 {
		return ErrInvalid
	}
	return s.change(ctx, uid, id, false, func(tx *sql.Tx, g room) error {
		if seq > g.seq {
			return ErrInvalid
		}
		_, err := tx.ExecContext(ctx, `UPDATE openmo_shared_group_members SET last_read_seq=GREATEST(last_read_seq,$3)
   WHERE group_id=$1 AND user_id=$2 AND left_at IS NULL AND last_read_seq<$3`, id, uid, seq)
		return err
	})
}
