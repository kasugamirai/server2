package schema

import (
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/index"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

type Event struct{ ent.Schema }

// Relay tag_relay_fields
type Relay struct{ ent.Schema }

func (Event) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Bytes("event_id"),
		field.Bytes("pubkey"),
		field.Time("created_at"),
		field.Time("deleted_at").Optional().Nillable(),
		field.Int64("kind"),
		field.JSON("tags", [][]string{}).Default([][]string{}),
		field.String("content").Default(""),
		field.Bytes("sig"),
	}
}

func (Event) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("event_id").Unique(),
		index.Fields("pubkey"),
		index.Fields("kind"),
		index.Fields("created_at"),
	}
}

func (Event) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("relays", Relay.Type),
	}
}

func (Relay) Fields() []ent.Field {
	return []ent.Field{
		// tag_relay_fields
		field.Int64("id"),
		field.String("url").Unique().Comment("relay URL"),
		field.String("name").Default("").Comment("relay名"),
		field.Bool("online").Default(true),
		field.Bool("enable").Default(true),
		field.String("data").Default("").Comment("extra info by nostr watch like api"),
		field.String("note").Default("").Comment("notes about relay info"),

		field.Time("created_at").Optional().Default(time.Now),
		field.Time("updated_at").Optional().UpdateDefault(time.Now),
	}
}

func (Relay) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("events", Event.Type).
			Ref("relays"),
	}
}
