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

// TrialCreditGrant records one-time trial credit awards with anti-abuse deduplication.
type TrialCreditGrant struct {
	ent.Schema
}

func (TrialCreditGrant) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "trial_credit_grants"},
	}
}

func (TrialCreditGrant) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("user_id"),
		field.String("grant_type").
			MaxLen(32).
			NotEmpty(),
		field.String("provider").
			MaxLen(32).
			NotEmpty(),
		field.String("provider_subject").
			MaxLen(255).
			NotEmpty(),
		field.Float("amount").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,8)"}).
			Default(0),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (TrialCreditGrant) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "grant_type").Unique(),
		index.Fields("provider", "provider_subject").Unique(),
		index.Fields("user_id"),
		index.Fields("created_at"),
	}
}
