package cc

import "github.com/ogen-go/ogen"

const (
	TagRoom = "room"

	OpGetRoomState    = "GetRoomState"
	PathVerifiedUsers = "/ws"
)

const (
	SummaryGetRoomState = "获取服务器状态"
	DescGetRoomState    = `## 获取服务器状态
- 活跃的ws连接
- 房间数量
`
)

var (
	PublicOperations = map[string]bool{
		OpGetRoomState: false,
	}

	TagList = []ogen.Tag{
		{
			Name:        TagRoom,
			Description: "verified user crud",
		},
	}
)
