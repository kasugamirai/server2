package schema

import (
	"time"

	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/index"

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
		edge.To("post", Post.Type).
			Unique(),
		edge.To("user", User.Type).
			Unique(),
		edge.To("reaction", Reaction.Type).
			Unique(),
		edge.To("relationship", Relationship.Type).
			Unique(),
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

// 用户实体
type User struct{ ent.Schema }

// 定义用户实体的字段
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.Bytes("pubkey").Unique(),
		field.String("npub"),
		field.String("profile"),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("posts", Post.Type),
		edge.To("following", User.Type).
			From("user").
			Through("relationship", Relationship.Type),
		edge.To("reacted_posts", Post.Type).
			Through("reactions", Reaction.Type),
		edge.From("events", Event.Type).
			Ref("user").
			Unique(),
	}
}

type Relationship struct {
	ent.Schema
}

// 定义用户实体的字段
func (Relationship) Fields() []ent.Field {
	return []ent.Field{
		field.Time("created_at"),
		field.Int("user_id"),
		field.Int("following_id"),
	}
}

// Edges of the User.
func (Relationship) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("user", User.Type).
			Required().
			Unique().
			Field("user_id"),
		edge.To("following", User.Type).
			Required().
			Unique().
			Field("following_id"),
		edge.From("events", Event.Type).
			Required().
			Ref("relationship").
			Unique(),
	}
}

// 推文实体
type Post struct{ ent.Schema }

// Fields of the Post.
func (Post) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").Unique(),
		field.Text("content"),
		field.Time("timestamp"),
		field.Int("reacts"),
		field.Int("reposts"),
		field.Float("entropy"),
		field.String("language"),
		field.Float("rank_score"),
		field.Time("last_updated"),
		field.Int("parent_id").
			Optional(),
	}
}

// 定义推文实体的边关系
func (Post) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("events", Event.Type).
			Ref("post").
			Unique().
			Required(),
		edge.From("user", User.Type).
			Ref("posts").
			Unique().
			Required(),
		edge.From("reacted_users", User.Type).
			Ref("reacted_posts").
			Through("reactions", Reaction.Type),
		edge.To("children", Post.Type).
			From("parent").
			Unique().
			Field("parent_id"),
		edge.To("images", Image.Type),
		edge.To("tags", Hashtag.Type),
	}
}

// 图片实体
type Image struct{ ent.Schema }

// 定义图片实体的字段
func (Image) Fields() []ent.Field {
	return []ent.Field{
		field.String("url"),
		field.Float("drawings"),
		field.Float("hentai"),
		field.Float("neutral"),
		field.Float("porn"),
		field.Float("sexy"),
	}
}

func (Image) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("posts", Post.Type).
			Ref("images"),
	}
}

// 点赞实体
type Reaction struct {
	ent.Schema
}

//	func (Reaction) Annotations() []schema.Annotation {
//	    return []schema.Annotation{
//	        field.ID("user_id", "tweet_id"),
//	    }
//	}
//
// 定义点赞实体的字段
func (Reaction) Fields() []ent.Field {
	return []ent.Field{
		field.String("emoji"),
		field.JSON("tags", [][]string{}).
			Optional(),
		field.Int("user_id"),
		field.Int("post_id"),
	}
}

func (Reaction) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("events", Event.Type).
			Ref("reaction").
			Unique().
			Required(),
		edge.To("user", User.Type).
			Unique().
			Required().
			Field("user_id"),
		edge.To("post", Post.Type).
			Unique().
			Required().
			Field("post_id"),
	}
}

type Hashtag struct{ ent.Schema }

// 定义Hashtag实体的字段
func (Hashtag) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			Unique(),
		field.String("tag"),
	}
}

func (Hashtag) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("posts", Post.Type).
			Ref("tags"),
	}
}
