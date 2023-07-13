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

// 用户实体
type User struct{ ent.Schema }

// 定义用户实体的字段
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.Int("user_id").Unique(),
		field.String("npub"),
		field.String("profile"),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("posts", Post.Type),
		edge.To("followers", User.Type),
		edge.To("following", User.Type),
		edge.To("reacts", Reaction.Type),
		edge.To("replies", Reply.Type),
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
		field.Int("reactions"),
		field.Int("reposts"),
		field.Float("entropy"),
		field.String("language"),
		field.Float("rank_score"),
		field.Time("last_updated"),
	}
}

// 定义推文实体的边关系
func (Post) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("posts").
			Unique(),
		edge.To("images", Image.Type),
	}
}

// 图片实体
type Image struct{ ent.Schema }

// 定义图片实体的字段
func (Image) Fields() []ent.Field {
	return []ent.Field{
		field.Int("image_id").Unique(),
		field.String("url"),
	}
}

func (Image) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("nsfw_result", NSFWResult.Type).Unique(),
		edge.From("posts", Post.Type).Ref("images"),
	}
}

// NSFW检测结果实体
type NSFWResult struct{ ent.Schema }

// Fields of the NSFWResult.
func (NSFWResult) Fields() []ent.Field {
	return []ent.Field{
		field.Int("result_id").Unique(),
		field.Int("image_id"),
		field.Float("drawings"),
		field.Float("hentai"),
		field.Float("neutral"),
		field.Float("porn"),
		field.Float("sexy"),
	}
}

// 定义NSFW检测结果实体的边关系
func (NSFWResult) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("image", Image.Type).
			Ref("nsfw_result"),
	}
}

// 点赞实体
type Reaction struct {
	ent.Schema
}

// 定义点赞实体的字段
func (Reaction) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Bytes("event_id"),
		field.String("emoji"),
	}
}

func (Reaction) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("owner", User.Type).Unique(),
		edge.To("post", Post.Type),
	}
}

// 评论实体
type Reply struct {
	ent.Schema
}

// 定义评论实体的字段
func (Reply) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Bytes("event_id"),
		field.Text("content"),
		field.Time("created_at"),
	}
}
func (Reply) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("author", User.Type).Unique(),
		edge.To("user", User.Type),
		edge.To("post", Post.Type),
	}
}
