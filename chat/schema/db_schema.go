package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Room struct{ ent.Schema }
type User struct{ ent.Schema }

func (Room) Fields() []ent.Field {
	return []ent.Field{
		// required
		field.Int64("id").Unique().Comment("room auto inc id"),
		field.String("caller").Comment("主叫 pubkey"),
		field.String("callee").Comment("被叫 pubkey"),
		field.Enum("state").
			Values("Created", "Started", "Cancelled", "Ended").
			Default("Created").
			Comment("房间状态"),
		field.Time("created_at").Comment("房间创建时间"),
		field.Time("ended_at").Nillable().Optional().Comment("房间结束时间"),
	}
}

func (Room) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("state"),
		index.Fields("ended_at"),
	}
}

func (User) Fields() []ent.Field {
	// note: 当前只考虑单一服务器
	return []ent.Field{
		// required
		field.Bytes("id").Comment("user pubkey"),
		field.Enum("state").
			Values("Online", "Offline").
			Default("Offline").
			Comment("ws连接状态"),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{}
}
