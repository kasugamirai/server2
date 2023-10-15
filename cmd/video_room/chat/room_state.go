package chat

import (
	"freefrom.space/nobot/chat"
	"freefrom.space/nobot/chat/room"
)

type (
	UserRoomStatus int
)

const (
	UrsAllOk              UserRoomStatus = 0 // 主叫和被叫当前都没有未结束的通话
	UrsCallerNotAvailable UserRoomStatus = 1 // 主叫 已经在通话中,不能创建新通话
	UrsCalleeNotAvailable UserRoomStatus = 2 // 被叫 已经在通话中,不能创建新通话
	UrsCanReUse           UserRoomStatus = 3 // 主叫被叫一致,房间状态还没有结束,可以重新进入
	// note 如果客户端已经在通话中, 重复创建和同一个被叫的呼叫, 不作为重连处理,而是直接
	// 返回主叫已经其他设备上发起通话,和 主叫不可用一样的错误提示
)

func CheckRoomUserState(roomList []*chat.Room, caller, callee string) UserRoomStatus {
	for _, currRoom := range roomList {
		// 只检查未结束的房间
		if currRoom.State == room.StateCreated || currRoom.State == room.StateStarted {
			if currRoom.Caller == caller || currRoom.Callee == caller {
				return UrsCallerNotAvailable
			} else if currRoom.Caller == callee || currRoom.Callee == callee {
				return UrsCalleeNotAvailable
			} else if currRoom.Caller == currRoom.Callee {
				// 主叫和被叫是同一个人，且房间还没有结束，可以重新使用
				return UrsCanReUse
			}
		}
	}
	return UrsAllOk
}
