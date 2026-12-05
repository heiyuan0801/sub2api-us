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

// UserAutoTopUpConfig holds per-user Stripe auto top-up configuration and card summary.
type UserAutoTopUpConfig struct {
	ent.Schema
}

func (UserAutoTopUpConfig) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "user_auto_topup_configs"},
	}
}

func (UserAutoTopUpConfig) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("user_id").
			Unique(),
		field.Bool("enabled").
			Default(false),
		field.String("provider_instance_id").
			MaxLen(64).
			Default(""),
		field.String("stripe_customer_id").
			MaxLen(128).
			Default(""),
		field.String("stripe_payment_method_id").
			MaxLen(128).
			Default(""),
		field.String("card_brand").
			MaxLen(32).
			Default(""),
		field.String("card_last4").
			MaxLen(8).
			Default(""),
		field.Int("card_exp_month").
			Default(0),
		field.Int("card_exp_year").
			Default(0),
		field.Float("threshold_amount").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,2)"}).
			Default(10),
		field.Float("topup_amount").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,2)"}).
			Default(50),
		field.Float("monthly_cap").
			SchemaType(map[string]string{dialect.Postgres: "decimal(20,2)"}).
			Default(250),
		field.Int("consecutive_failures").
			Default(0),
		field.String("last_error").
			SchemaType(map[string]string{dialect.Postgres: "text"}).
			Default(""),
		field.Time("last_triggered_at").
			Optional().
			Nillable().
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

func (UserAutoTopUpConfig) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("enabled"),
	}
}
