package chat

import (
	"context"
	"freefrom.space/nobot/chat"
	"freefrom.space/nobot/chat/room"
	"github.com/bwmarrin/snowflake"
	"github.com/lxzan/gws"
	"github.com/rs/zerolog/log"
	"strconv"
	"time"
)

type RoomUserMgr struct {
	// 本服务器当前在线连接 conn, key是用户公钥, hex格式
	onlineUsers *gws.ConcurrentMap[string, *gws.Conn]
	dbClient    *chat.Client
	sfNode      *snowflake.Node
	roomMap     *gws.ConcurrentMap[string, string]
}

const (
	CallerAutoTimeoutSeconds = 30 // 主叫30秒钟未得到回应,自动挂断
	// DailyTokenExpireTimeSeconds 视频呼叫发起之后,1分钟还没有建立通话,就过期. 继续尝试的话就 发起新的呼叫
	DailyTokenExpireTimeSeconds = 60
)

func NewRoomUserMgr(entClient *chat.Client, nodeID int64) (*RoomUserMgr, error) {
	snowflakeNode, err := snowflake.NewNode(nodeID)
	if err != nil {
		return nil, err
	}
	return &RoomUserMgr{
		onlineUsers: gws.NewConcurrentMap[string, *gws.Conn](16),
		dbClient:    entClient,
		sfNode:      snowflakeNode,
		roomMap:     gws.NewConcurrentMap[string, string](16),
	}, nil
}

func (m *RoomUserMgr) IsUserOnline(pubkey string) bool {
	_, ok := m.onlineUsers.Load(pubkey)
	return ok
}

// UserOnline on open 时调用
func (m *RoomUserMgr) UserOnline(wsc *gws.Conn) {
	userState := MustGetUserState(wsc)

	m.onlineUsers.Store(userState.Pubkey, wsc)
	time.AfterFunc(time.Second*(CallerAutoTimeoutSeconds+3), func() {
		m.TimeoutCheck(wsc, userState)
	})
	log.Debug().
		Str("user", userState.Pubkey).
		Msg("ws opened")
}

// UserOffline on close 用户断开连接时执行
func (m *RoomUserMgr) UserOffline(wsc *gws.Conn) {
	userState := MustGetUserState(wsc)
	// 从在线用户中删除
	m.onlineUsers.Delete(userState.Pubkey)

	// 按照设计, 聊天开始后,用户意外断线需要保存状态,以便重连
	//if userState.RoomState == StateStarted {}

	userState.OffLine()
	log.Info().
		Str("user", userState.Pubkey).
		Msg("ws on close")
}

func (m *RoomUserMgr) getPeerUser(userState *UserState) {
	//if peerSock, exist := m.onlineUsers.Load(userState.PeerPubkey); exist {
	//}
}

// TimeoutCheck 主叫 开始呼叫30秒之后, 如果没有接通 或者拒绝,则超时结束.
// 主叫在线时会发来取消消息. 如果收不到服务器也自动做对应清理
func (m *RoomUserMgr) TimeoutCheck(wsc *gws.Conn, userState *UserState) {

}

func (m *RoomUserMgr) CreateCall(ctx context.Context,
	userState *UserState, request *CreateChatReq) (*CreateChatRes, error) {

	// 检查参数 被叫不能是自己
	if userState.Pubkey == request.PeerPubkey ||
		userState.RoomState != StateInit || userState.Role != CallRoleCaller {
		return nil, ErrBadRequestValidate
	}

	resp := &CreateChatRes{Error: &CreateCallFailed{}}

	// 检查 被叫 当前的状态. 创建新连接时,被叫应该不在线. 在线则视为已经参与到另外的呼叫中了
	_, exist := m.onlineUsers.Load(request.PeerPubkey)
	if exist {
		resp.Error.Code = 1
		resp.Error.ToastKey = "video_call_toast_on_call_block"
		return resp, nil
	}
	// 限定一个用户只能发起一个连接之后, 用户在一台设备发起通话之后,再别的设备就没法建立连接了. 错误另外处理
	//resp.Error.ToastKey = "video_call_toast_device_block"
	content, err := userState.CreateRoom(m.sfNode, request.PeerPubkey)
	if err != nil {
		return nil, err
	}

	m.roomMap.Store(userState.Pubkey, request.PeerPubkey)

	resp.Error = nil
	resp.Content = content
	return resp, nil
}

func (m *RoomUserMgr) CancelCall(ctx context.Context, userState *UserState, request *CancelChatReq) (*CancelChatRes, error) {
	res := &CancelChatRes{Ok: false}
	if !userState.CanCancel() {
		res.Reason = "invalid state cannot cancel"
		return res, nil
	}

	// 更新房间 状态 为 已取消
	if !userState.Cancel() {
		return res, nil
	}

	callee, exist := m.roomMap.Load(userState.Pubkey)
	if !exist {
		res.Reason = "internal error"
		return res, nil
	}
	// 如果被叫方已经接入,但还处于等待状态(没有选择 加入 还是 拒绝), 通知📢被叫方呼叫已取消
	if peerSock, exist := m.onlineUsers.Load(callee); exist {
		log.Info().Msg("callee online, notify cancel msg")
		SendMsgToClient(peerSock, NotifyCancelChat, CancelChatNotify{
			RoomID: userState.RoomID.String(),
			Reason: request.Reason,
		})
	} else {
		log.Info().Msg("callee not found, skip notify cancel msg")
	}
	res.Ok = true
	return res, nil
}

func (m *RoomUserMgr) AcceptChat(ctx context.Context, userState *UserState,
	request *AcceptChatReq) (*AcceptChatRes, error) {
	// 处理所有错误情况的返回值
	defaultCatchAllErrResp := &AcceptChatRes{
		Error: &AcceptCallFailed{
			Code:     1,
			Reason:   "bad_request",
			ToastKey: "video_call_toast_failed_to_create_call",
		},
	}

	// room id是数字: 已经在请求参数校验中检查,所以这里跳过
	roomID, _ := strconv.Atoi(request.RoomID)
	tRoom, err := m.dbClient.Room.Query().
		Where(room.IDEQ(int64(roomID)),
			// 直接在查询时严格检查各个条件
			room.CallerEQ(request.PeerPubkey),
			room.CalleeEQ(userState.Pubkey),
			room.StateEQ(room.StateCreated),
			room.StartedAtIsNil(),
			room.EndedAtIsNil(),
		).
		First(ctx)
	if chat.IsNotFound(err) {
		return defaultCatchAllErrResp, nil
	} else if err != nil {
		return nil, err
	}

	// 通知主叫. 如果主叫不在线,按错误处理
	peerSock, exist := m.onlineUsers.Load(tRoom.Caller)
	if !exist {
		return defaultCatchAllErrResp, nil
	}

	now := time.Now()
	peerUserState := MustGetUserState(peerSock)
	if !userState.JoinRoom(peerUserState, &now) {
		return defaultCatchAllErrResp, nil
	}
	SendMsgToClient(peerSock, NotifyAcceptChat, EmptyMsgNotify{})

	// 参数有效后, 更新db状态
	err = m.dbClient.Room.UpdateOne(tRoom).
		SetState(room.StateStarted).
		SetStartedAt(now).
		Exec(ctx)
	if err != nil {
		return nil, err
	}

	// 创建token
	defaultCatchAllErrResp.Error = nil
	defaultCatchAllErrResp.Content = &AcceptCallOK{
		DailyRoomURL: tRoom.DailyRoomURL,
	}
	if tRoom.DailyExpiredTime != nil {
		defaultCatchAllErrResp.Content.TokenExpiredTime = tRoom.DailyExpiredTime.Unix()
	}

	return defaultCatchAllErrResp, nil
}

func (m *RoomUserMgr) RejectChat(ctx context.Context, userState *UserState,
	request *RejectChatReq) (*RejectChatRes, error) {
	res := &RejectChatRes{Ok: false}

	roomID, _ := strconv.Atoi(request.RoomID)
	tRoom, err := m.dbClient.Room.Query().
		Where(room.IDEQ(int64(roomID)),
			room.CalleeEQ(userState.Pubkey),
		).
		First(ctx)
	if chat.IsNotFound(err) {
		return res, nil
	} else if err != nil {
		return nil, err
	}

	// 参数有效后, 更新db状态
	err = m.dbClient.Room.UpdateOne(tRoom).
		SetState(room.StateRejected).
		SetEndedAt(time.Now()).
		Exec(ctx)
	if err != nil {
		return nil, err
	}

	// 通知主叫 TODO 恰好主叫不在线,这种情况暂不处理
	if peerSock, exist := m.onlineUsers.Load(tRoom.Caller); exist {
		SendMsgToClient(peerSock, NotifyRejectChat, EmptyMsgNotify{})
	}
	// 创建token
	res.Ok = true
	return res, nil
}

func (m *RoomUserMgr) EndChat(ctx context.Context, userState *UserState,
	request *EndChatReq) (*EndChatRes, error) {
	roomID, _ := strconv.Atoi(request.RoomID)
	res := &EndChatRes{
		Ok: false,
	}

	if userState.RoomState != StateStarted {
		return res, nil
	}

	tRoom, err := m.dbClient.Room.Query().
		Where(
			room.IDEQ(int64(roomID)),
			room.StateEQ(room.StateStarted),
			room.StartedAtNotNil(),
			room.EndedAtIsNil(),
		).
		First(ctx)
	if chat.IsNotFound(err) {
		return res, nil
	} else if err != nil {
		return nil, err
	}

	now := time.Now()
	err = m.dbClient.Room.UpdateOne(tRoom).
		SetState(room.StateEnded).
		SetEndedAt(now).
		Exec(ctx)

	var peerPubKey string
	if tRoom.Caller == userState.Pubkey {
		peerPubKey = tRoom.Callee
	} else if tRoom.Callee == userState.Pubkey {
		peerPubKey = tRoom.Caller
	}

	if peerSock, exist := m.onlineUsers.Load(peerPubKey); exist {
		SendMsgToClient(peerSock, NotifyEndChat, EmptyMsgNotify{})
	} else {
		log.Info().Msg("peer client maybe not online")
	}

	res.Ok = true
	return res, nil
}

func (m *RoomUserMgr) RestoreCall(ctx context.Context, userState *UserState,
	request *RestoreCallReq) (*RestoreCallRes, error) {
	res := &RestoreCallRes{}
	// 这块需要常规部分全部完成之后再调试,确定
	// 从用户公钥, 获取用户当前状态: 是否在通话中. 是的话,重新生成token, 设置为online状态,恢复
	// 无法恢复(房间不存在,房间已经结束) 返回false,用户需要发起新的呼叫请求

	_, err := m.dbClient.Room.Query().
		Where(
			room.StateIn(room.StateCreated, room.StateStarted),
			room.EndedAtIsNil(),
			room.Or(
				room.CallerEQ(userState.Pubkey),
				room.CalleeEQ(userState.Pubkey),
			),
		).
		First(ctx)
	if chat.IsNotFound(err) {
		res.Ok = false
		res.Reason = "room not found"
		return res, nil
	} else if err != nil {
		return nil, err
	}

	//var peerPubKey string
	//if tRoom.Caller == userState.Pubkey {
	//	peerPubKey = tRoom.Callee
	//} else {
	//	peerPubKey = tRoom.Caller
	//}
	//
	//if peerSock, exist := h.onlineUsers.Load(peerPubKey); exist {
	//	peerClientData := MustGetUserState(peerSock)
	//}
	expireTime := time.Now().Add(3 * time.Minute)

	res.Ok = true
	res.TokenExpiredTime = expireTime.Unix()
	return res, nil
}
