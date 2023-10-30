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

type TwitterProfile struct{ ent.Schema }
type TwitterNote struct{ ent.Schema }
type AppVersion struct{ ent.Schema }
type Platform struct{ ent.Schema }

// TwitterFetchHistory 存储profile获取历史等,
// 可以用来追踪随时间变化的关注者数量, 历史签名, 历史头像等信息, 也算是可能重复获取的profile没有浪费
type TwitterFetchHistory struct{ ent.Schema }

type TwitterNotesFetchHistory struct{ ent.Schema }

func (Platform) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			Unique(),
	}
}

func (Platform) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("app_versions", AppVersion.Type),
	}
}

func (AppVersion) Fields() []ent.Field {
	return []ent.Field{
		field.String("version").
			//Unique().
			Comment("Version string, e.g., v1.2.3"),
		field.String("description").
			Optional().
			Comment("Description or changelog for this version"),
		field.Time("release_date").
			Default(time.Now).
			Comment("Release date for this version"),
	}
}

func (AppVersion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("platform", Platform.Type).
			Ref("app_versions").
			Unique().
			Required(),
	}
}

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

func (TwitterProfile) Fields() []ent.Field {
	return []ent.Field{
		// required
		field.String("user_id").Unique().Comment("数字型唯一id, 如: 1687343259759349761"),
		field.String("user_name").Unique().Comment("用户可见的 唯一id: 如: Chai20230817 可修改,同一时间点不能重复"),
		field.String("name").Comment("显示名 如 柴静"),
		field.String("raw_yaml").Comment("raw profile data"),
		field.Bool("active").Optional().Comment("内部字段,是否继续更新此profile所对应的推文"),

		field.Time("joined_time").Optional().Comment("joined field on profile"),
		field.Int("likes_count").Optional().Comment("like count"),
		field.Int("listed_count").Optional().Comment("listed count"),
		field.Int("followers_count").Optional().Comment(""),
		field.Int("following_count").Optional().Comment(""),
		field.Int("friends_count").Optional().Comment(""),
		field.Int("twitter_count").Optional().Comment(""),
		field.String("pinned_note_id").Optional().Comment("原字段是多个值,这里只取第一个吧"),

		field.String("avatar").Optional().Comment(""),
		field.String("banner").Optional().Comment(""),
		field.String("biography").Optional().Comment(""),
		field.String("birthday").Optional().Comment(""),
		field.String("location").Optional().Comment(""),
		field.String("url").Optional().Comment(""),
		field.String("website").Optional().Comment(""),

		field.String("nsec_key").Unique().Optional(),
		field.String("npub_key").Optional(),
		field.String("private_key_hex").Optional(),
		field.String("public_key_hex").Optional(),
		field.Bool("publish_nostr").Default(false).Optional(),
	}
}
func (TwitterNote) Fields() []ent.Field {
	return []ent.Field{
		// required
		field.String("id").Unique().Comment("note unique id"),

		field.String("user_id").Comment("author id, (先不使用外键约束)"),
		field.String("user_name").Comment("user name"),
		field.String("conversation_id").Comment("conversation id"),
		field.String("text").Comment("原文形式的推文"),

		field.Int("likes").Comment("like count"),
		field.Int("replies").Comment("replies count"),
		field.Int("retweets").Comment("retweets count"),
		field.Int("views").Comment("view count"),

		field.Strings("photo_ids").Optional().Comment("photo ids"),
		field.Strings("photo_urls").Optional().Comment("photo urls"),

		field.Strings("video_id").Optional().Comment("video urls"),
		field.Strings("video_preview").Optional().Comment("video preview"),
		field.Strings("video_urls").Optional().Comment("video urls"),

		field.Strings("mention_id").Optional().Comment("mention id"),
		field.Strings("mention_username").Optional().Comment("mention username"),
		field.Strings("mention_name").Optional().Comment("mention name"),

		field.String("retweeted_status_id").Optional().Comment("retweeted target"),
		field.Bool("is_retweet").Optional(),

		field.Time("post_at").Comment("post time").Optional(),
		field.Strings("urls").Optional(),

		field.String("html_text").Optional().Comment("content in html format"),
		field.String("permanent_url").Optional(),
		field.Bool("is_reply").Optional(),
		field.Bool("is_pin").Optional(),
		field.Bool("sensitive_content").Optional(),
		field.String("reply_to").Optional(),
		field.String("raw_yaml").Comment("raw twitter data in yaml format"),
		field.Strings("hash_tags").Comment("twitter tags"),

		field.String("event").Optional().Comment("nostr event"),
		field.String("event_id").Optional().Comment("event id"),
		field.String("publish_status").Optional().Comment("发布结果: relay: status map"),
		field.Time("published_at").Optional().Comment("成功发布时间"),

		field.Time("fetched_at").Optional().Comment("note 初次获取时间,重复获取时此字段不更新"),
	}
}

func (TwitterFetchHistory) Fields() []ent.Field {
	return []ent.Field{
		field.String("item_id").Comment("profile id, twitter id, ..."),
		field.String("name").Comment("readable name"),
		field.String("fetch_type").Comment("profile twitter ..."),
		field.Time("fetch_at").Default(time.Now),
		field.String("content").Comment("fetch result in yaml format"),
	}
}

func (TwitterNotesFetchHistory) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Comment("auto inc id"),
		field.String("user_id").Comment("twitter user name"),
		field.String("username").Optional().Comment("twitter user name. 冗余字段,只是为了方便没有工具时查看, 减少join 操作."),
		field.String("name").Optional().Comment("twitter user name. 冗余字段,只是为了方便没有工具时查看, 减少join 操作."),
		field.Time("fetched_at").Comment("fetched time"),
		field.Int("fetch_count").Comment("fetched count"),
		field.Int("new_count").Comment("new count"),
	}
}
