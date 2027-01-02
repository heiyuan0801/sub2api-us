package sharedgroups

import (
	"context"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
)

func CleanupUserOnDeletion(ctx context.Context, d dialect.Driver, user int64) error {
	if d.Dialect() != dialect.Postgres {
		return nil
	}
	for _, statement := range []string{
		`WITH locked AS MATERIALIZED (
    SELECT g.id FROM openmo_shared_groups g JOIN openmo_shared_group_members m ON g.id=m.group_id
    WHERE m.user_id=$1 AND m.left_at IS NULL AND g.dissolved_at IS NULL
    ORDER BY g.id FOR UPDATE OF g
  ) UPDATE openmo_shared_groups SET revision=revision+1,updated_at=clock_timestamp(),
    dissolved_at=CASE WHEN owner_user_id=$1 THEN clock_timestamp() ELSE dissolved_at END
    WHERE id IN (SELECT id FROM locked)`,
		`UPDATE openmo_shared_group_members SET left_at=clock_timestamp(),removed=TRUE WHERE left_at IS NULL
    AND (user_id=$1 OR group_id IN (SELECT id FROM openmo_shared_groups WHERE owner_user_id=$1))`,
		`UPDATE openmo_shared_group_companions SET removed_at=clock_timestamp() WHERE removed_at IS NULL
    AND group_id IN (SELECT id FROM openmo_shared_groups WHERE owner_user_id=$1)`,
		`UPDATE openmo_shared_group_companions SET removed_at=COALESCE(removed_at,clock_timestamp()),local_bot_id='deleted',
    name='AI',avatar='',avatar_color='',description='' WHERE owner_user_id=$1`,
		`UPDATE openmo_shared_group_invites SET revoked_at=clock_timestamp() WHERE created_by_user_id=$1 AND revoked_at IS NULL`,
	} {
		var result entsql.Result
		if err := d.Exec(ctx, statement, []any{user}, &result); err != nil {
			return err
		}
	}
	return nil
}
