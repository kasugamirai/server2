package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// 整理好的 可以发布到nostr的内容. (可以配置发布计划,发布间隔等. (可以避免识别为bot账号, 被relay限速等. 或者nostr支持bot关联的协议之后,标记为bot账号))
type Note struct{ ent.Schema }

// rss source list rss_source_fields
type RssSource struct{ ent.Schema }

// 从rrs源获取到的原始内容 rss_note_fields
type RssNote struct{ ent.Schema }

// note发布策略: 发布到哪些账号,哪些relay
type RssNotePublishPolicy struct{ ent.Schema }

// note发布历史
type RssNotePublishHistory struct{ ent.Schema }

// note发布历史
type PublishHistoryEntry struct{ ent.Schema }

// relay tag_relay_fields
type Relay struct{ ent.Schema }

// account, aka keys
type Account struct{ ent.Schema }

// cron batch job & admin's operation log
type OperationLog struct{ ent.Schema }

// tag for note, rss source, rss notes, etc.
type Tag struct{ ent.Schema }

type VerifiedUser struct{ ent.Schema }

func (VerifiedUser) Fields() []ent.Field {
	return []ent.Field{
		field.Bytes("hex_pub_key").Unique().Comment("pub key in hex format"),
		field.String("kind"),
		field.String("desc").Optional(),
	}
}

func (RssSource) Fields() []ent.Field {
	return []ent.Field{
		// rss_source_fields
		field.String("name").Default(""),
		field.String("url").Unique(),
		field.String("desc").Optional(),
		field.String("lang").Default(""),
		field.String("note").Optional(),
		field.Int("weight").Default(0),
		field.Bool("enabled").Default(true),
		field.Bool("is_official").Default(true),
	}
}
func (RssSource) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("mirror_account", Account.Type).Unique(),
		edge.To("tags", Tag.Type),
	}
}

func (Tag) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").Unique(),
		field.String("desc"),
	}
}
func (Tag) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("sources", RssSource.Type).
			Ref("tags"),
	}
}

func (Account) Annotations() []schema.Annotation {
	return []schema.Annotation{}
}

func (Account) Fields() []ent.Field {
	return []ent.Field{
		field.String("nsec_key").Unique(),
		field.String("npub_key"),
		field.String("private_key_hex"),
		field.String("public_key_hex"),
		field.String("name").Default("<no name>"),
		field.String("profile_url").Default(""),
		field.String("nip5_identifier").Default(""),
		field.Bool("enable").Default(true),
		field.String("notes").Default(""),

		field.Time("created_at").Default(time.Now),
	}
}

func (Account) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("used_by_policy", RssNotePublishPolicy.Type).
			Ref("publish_with_account"),
		edge.To("publish_history", RssNotePublishHistory.Type),
	}
}

func (Account) Indexes() []ent.Index {
	return []ent.Index{}
}

func (RssNotePublishPolicy) Fields() []ent.Field {
	return []ent.Field{
		field.String("policy_name").Default(""), // TODO a better name
		field.Time("publish_time").Optional().Nillable().
			Comment("初始为空, 表示还没有发布; 成功发布处理之后,会设置为发布时间. 顺便设置发布结果, 用于展示给运维人员和重试等"),
		field.Int("publish_ok_count").Default(0).
			Comment("发布成功的relay数量"),
		field.String("notes").Default(""),
	}
}

func (RssNotePublishPolicy) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("publish_with_account", Account.Type),
		edge.To("publish_to_relays", Relay.Type),
	}
}

func (RssNotePublishHistory) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("event_id").Optional().Nillable().
			Comment("nostr event id"),
		field.String("author").Optional().Nillable().
			Comment("author pub key"),
		field.Time("publish_time").
			Comment("发布时间"),
		field.Time("event_time").Optional().Nillable().
			Comment("event时间"),
		field.String("notes").Default(""),
	}
}

func (RssNotePublishHistory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("relay_status", PublishHistoryEntry.Type),
		edge.From("original_note", RssNote.Type).
			Ref("publish_history").Unique(),
		edge.From("using_account", Account.Type).
			Ref("publish_history").Unique(),
	}
}

func (PublishHistoryEntry) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("relay_url").Optional().Nillable(),
		field.String("status").
			Comment("publish status"),
	}
}

func (PublishHistoryEntry) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", RssNotePublishHistory.Type).
			Ref("relay_status"),

		edge.To("relay", Relay.Type).Unique(),
	}
}

func (Relay) Annotations() []schema.Annotation {
	return []schema.Annotation{}
}

func (Relay) Fields() []ent.Field {
	return []ent.Field{
		// tag_relay_fields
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
		edge.From("used_by_policy", RssNotePublishPolicy.Type).
			Ref("publish_to_relays"),
	}
}

func (RssNote) Annotations() []schema.Annotation {
	return []schema.Annotation{}
}

func (RssNote) Fields() []ent.Field {
	return []ent.Field{
		// rss_note_fields
		field.Time("fetch_at").Default(time.Now),
		field.String("title"),
		field.String("content").Default(""),
		field.String("content_raw").Default(""),
		field.String("content_plain").Default(""),
		field.String("description").Default(""),
		field.String("description_raw").Default(""),
		field.String("description_plain").Default(""),
		field.Bool("skip_publish").Default(false),
		field.Time("published_time").Optional(),
		field.String("guid").Optional(),
		field.String("link").Optional(),
		field.String("image_json").Optional().Default(""),
	}
}

func (RssNote) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("publish_policy", RssNotePublishPolicy.Type).
			Unique(),
		edge.To("from_feed", RssSource.Type).
			Unique(),
		edge.To("publish_history", RssNotePublishHistory.Type),
	}
}

func (Note) Annotations() []schema.Annotation {
	return []schema.Annotation{}
}

func (Note) Fields() []ent.Field {
	return []ent.Field{
		field.String("content"),
		field.String("note"),
	}
}
func (Note) Edges() []ent.Edge {
	return []ent.Edge{}
}

func (OperationLog) Annotations() []schema.Annotation {
	return []schema.Annotation{}
}

func (OperationLog) Fields() []ent.Field {
	return []ent.Field{
		// not null
		field.String("name"),
		field.String("data"),
		field.Time("at").Comment("operation time").Optional().UpdateDefault(time.Now),
		field.Int("category").Comment("operation category, e.g cron batch, operator daily routine"),
	}
}

func (OperationLog) Edges() []ent.Edge {
	return []ent.Edge{}
}
