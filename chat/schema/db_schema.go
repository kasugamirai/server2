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
		field.Time("created_at").Comment("房间创建时间"),

		field.Enum("state").
			Values("Created", "Started", "Ended",
				"Cancelled", "Rejected").
			Default("Created").
			Comment(`房间状态:
	- 创建: 主叫发起通话后的初始状态
	- 开始: 创建后 被叫接听,进入开始
	- 结束: 开始状态后, 网络异常 或者双方 任意一方主动结束后, 正常结束
	- 取消: 创建后 主叫在接听前取消, 进入取消, 结束;
	- 拒绝: 创建后, 被叫拒绝接听,或者超时未接听, 算作拒绝状态. 结束.
`),
		field.Time("started_at").Nillable().Optional().Comment("接通时间"),
		field.String("daily_room_id").Optional().
			Comment("daily room id"),
		field.String("daily_room_url").Optional().
			Comment("daily room url"),
		field.Time("daily_expired_time").Nillable().Optional().
			Comment(`daily room expired time.
过期后就不可以加入了. 还有选项可以过期后直接结束房间`),
		field.Time("ended_at").Nillable().Optional().Comment("通话结束时间. 通话结束和取消/拒绝结束都使用此字段"),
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
