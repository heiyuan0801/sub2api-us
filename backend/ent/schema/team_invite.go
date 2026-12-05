package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// TeamInvite stores a tokenized email invitation to join a team workspace.
type TeamInvite struct {
	ent.Schema
}

func (TeamInvite) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "team_invites"},
	}
}

func (TeamInvite) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("team_id"),
		field.Int64("inviter_user_id"),
		field.String("email").
			MaxLen(255).
			NotEmpty(),
		field.String("role").
			MaxLen(20).
			Default("member"),
		field.Float("budget_limit").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,2)"}).
			Default(0),
		field.String("token").
			MaxLen(64).
			Unique(),
		field.String("status").
			MaxLen(20).
			Default("pending"),
		field.Time("expires_at").
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (TeamInvite) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("team_id"),
		index.Fields("email"),
		index.Fields("status"),
	}
}
