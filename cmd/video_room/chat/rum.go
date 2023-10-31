package chat

import (
	"context"
	"freefrom.space/nobot/chat"
	"github.com/bwmarrin/snowflake"
	"github.com/lxzan/gws"
	"github.com/rs/zerolog/log"
	"time"
)

type RoomUserMgr struct {
	onlineUsers       *gws.ConcurrentMap[string, *gws.Conn] // 本服务器当前在线连接 conn, key是用户公钥, hex格式
	userMap           *gws.ConcurrentMap[string, string]    // key: callee pubkey: value: caller pubkey
	dbClient          *chat.Client
	idGenerator       *snowflake.Node
	waitingRestoreMap *gws.ConcurrentMap[string, func()] // key: offline user pubkey: value: cancel func
}

const (
	CallerAutoTimeoutSeconds = 30 // 主叫30秒钟未得到回应,自动挂断
	// DailyTokenExpireTimeSeconds 视频呼叫发起之后,1分钟还没有建立通话,就过期. 继续尝试的话就 发起新的呼叫
	DailyTokenExpireTimeSeconds = 60
	OfflineWaitingSeconds       = 15 + 1
)

func NewRoomUserMgr(entClient *chat.Client, nodeID int64) (*RoomUserMgr, error) {
	snowflakeNode, err := snowflake.NewNode(nodeID)
	if err != nil {
		return nil, err
	}
	return &RoomUserMgr{
		onlineUsers:       gws.NewConcurrentMap[string, *gws.Conn](16),
		dbClient:          entClient,
		idGenerator:       snowflakeNode,
		userMap:           gws.NewConcurrentMap[string, string](16),
		waitingRestoreMap: gws.NewConcurrentMap[string, func()](16),
	}, nil
}

// UserOnline on open 时调用
func (m *RoomUserMgr) UserOnline(wsc *gws.Conn) {
	userState := MustGetUserState(wsc)
	log.Debug().Str("user", userState.Pubkey).Msg("ws open")

	if _, ok := m.onlineUsers.Load(userState.Pubkey); ok {
		log.Info().Msg("same pubkey user already connected, set force close")
		//ntf := DuplicateNotify{
		//	ToastKey: "video_call_toast_device_block",
		//}
		resp := &CreateChatRes{
			Error: &CreateCallFailed{
				Code:     1,
				ToastKey: "video_call_toast_device_block",
			},
		}
		SendMsgToClient(wsc, NotifyAlreadyOnline, resp)
		wsc.WriteClose(1000, []byte("duplicate session"))
		wsc.Session().Store(WsSessionKeyCloseDuplicate, true)
		return
	}

	m.onlineUsers.Store(userState.Pubkey, wsc)

	if userState.Role == CallRoleCaller {
		userState.autoCancelTimer = time.AfterFunc(time.Second*(CallerAutoTimeoutSeconds+5), func() {
			m.CallerTimeoutCheck(wsc, userState)
		})
	} else if userState.Role == CallRoleCallee {
		isCallerStillOnline := func() bool {
			if callerPubKey, found := m.userMap.Load(userState.Pubkey); found {
				if _, isInOnlineMap := m.onlineUsers.Load(callerPubKey); isInOnlineMap {
					log.Info().Msg("caller is still online")
					return true
				} else {
					log.Warn().Msg("caller is not found")
					return false
				}
			} else {
				log.Warn().
					Str("callee", userState.Pubkey).
					Msg("caller is not found in callee-caller map")
				return false
			}
		}()
		if isCallerStillOnline {
			userState.autoCancelTimer = time.AfterFunc(time.Second*(CallerAutoTimeoutSeconds+2), func() {
				m.CalleeTimeoutCheck(wsc, userState)
			})
		} else {
			log.Info().
				Str("callee", userState.Pubkey).
				Msg("caller is offline, just send cancel & close")
			SendMsgToClient(wsc, NotifyCancelChat, CancelChatNotify{
				RoomID: userState.RoomID.String(),
				Reason: "caller is not online",
			})
			wsc.WriteClose(1000, []byte("caller is not online"))
		}
	}

	if cancel, found := m.waitingRestoreMap.Load(userState.Pubkey); found {
		cancel()
	}
}

// UserOffline on close 用户断开连接时执行
func (m *RoomUserMgr) UserOffline(wsc *gws.Conn) {
	userState := MustGetUserState(wsc)
	log.Info().Str("user", userState.Pubkey).Msg("ws close, user offline")

	if userState.autoCancelTimer != nil {
		userState.autoCancelTimer.Stop()
	}

	if _, found := wsc.Session().Load(WsSessionKeyCloseDuplicate); found {
		log.Debug().Msg("force close, skip remove online user")
		return
	} else {
		log.Debug().Msg("normal offline check")
	}

	// 从在线用户中删除
	m.onlineUsers.Delete(userState.Pubkey)

	userState.mu.Lock()
	defer userState.mu.Unlock()
	// 聊天开始后,用户意外断线需要保存状态,以便重连
	if userState.RoomState == StateStarted {
		peerWsc, online := m.onlineUsers.Load(userState.PeerPubkey)
		if online {
			log.Info().Msg("offline with call end, peer is online")
			peerUserState := MustGetUserState(peerWsc)
			if peerUserState.RoomState != StateStarted {
				log.Warn().Msg("illegal state detected")
			}
			tickCtx, cancel := context.WithCancel(context.Background())
			offlineTicker := time.NewTicker(time.Second)
			go func() {
				defer func() {
					m.waitingRestoreMap.Delete(userState.Pubkey)
				}()

				var tickCount int64 = 0
				SendMsgToClient(peerWsc, CmdSyncState, SyncStateNotify{
					PeerPingTime: tickCount,
					PeerOnline:   false,
				})

				for {
					select {
					case <-offlineTicker.C:
						tickCount += 1
						if tickCount > OfflineWaitingSeconds {
							offlineTicker.Stop()
							return
						}
						if tickCount == OfflineWaitingSeconds {
							peerUserState.EndCall()
						}
						if SendMsgToClient(peerWsc, CmdSyncState, SyncStateNotify{
							PeerPingTime: tickCount,
							PeerOnline:   false,
						}) {
							return
						}
					case <-tickCtx.Done():
						offlineTicker.Stop()
						SendMsgToClient(peerWsc, CmdSyncState, SyncStateNotify{
							PeerPingTime: 0,
							PeerOnline:   true,
						})
						newWsc, found := m.onlineUsers.Load(userState.Pubkey)
						if found {
							log.Debug().Bool("old new wsc should be different", newWsc != wsc).
								Msg("cancel before call timeout")
							newUS := MustGetUserState(newWsc)
							if !newUS.Rejoin(userState) {
								log.Info().Msg("rejoin failed")
							}
						}
						return
					}
				}
			}()
			m.waitingRestoreMap.Store(userState.Pubkey, cancel)
		}
	}
}

// CallerTimeoutCheck 主叫 开始呼叫30秒之后, 如果没有接通 或者拒绝,则超时结束.
// 主叫在线时会发来取消消息. 如果收不到服务器也自动做对应清理
func (m *RoomUserMgr) CallerTimeoutCheck(wsc *gws.Conn, userState *UserState) {
	log.Info().Msg("")
	if userState.IsWaitingForCreate() {
		wsc.WriteClose(1000, []byte("should create call"))
	} else if userState.IsWaitingForStart() {
		wsc.WriteClose(1000, []byte("should cancel, reject or accept"))
		calleeWsc, found := m.onlineUsers.Load(userState.PeerPubkey)
		if found {
			pus := MustGetUserState(calleeWsc)
			pus.OnCancel()
			SendMsgToClient(calleeWsc, NotifyCancelChat, CancelChatNotify{
				RoomID: userState.RoomID.String(),
				Reason: "timeout auto cancel",
			})
		}
	}
}

func (m *RoomUserMgr) CalleeTimeoutCheck(wsc *gws.Conn, userState *UserState) {
	if userState.IsWaitingForAcceptOrReject() {
		SendMsgToClient(wsc, NotifyCancelChat, CancelChatNotify{
			RoomID: userState.RoomID.String(),
			Reason: "timeout auto cancel",
		})
		wsc.WriteClose(1000, []byte("callee timeout auto reject"))
	}
}

func (m *RoomUserMgr) CreateCall(ctx context.Context,
	userState *UserState, request *CreateChatReq) (*CreateChatRes, error) {

	// 检查参数 被叫不能是自己
	if userState.Pubkey == request.PeerPubkey ||
		userState.RoomState != StateInit || userState.Role != CallRoleCaller {
		log.Info().
			Msgf("bad args & state: %v", userState)
		return nil, ErrBadRequestValidate
	}

	resp := &CreateChatRes{Error: &CreateCallFailed{}}

	// 检查 被叫 当前的状态. 创建新连接时,被叫应该不在线. 在线则视为已经参与到另外的呼叫中了
	if _, exist := m.onlineUsers.Load(request.PeerPubkey); exist {
		resp.Error.Code = 1
		resp.Error.ToastKey = "video_call_toast_on_call_block"
		return resp, nil
	}
	// 限定一个用户只能发起一个连接之后, 用户在一台设备发起通话之后,再别的设备就没法建立连接了. 错误另外处理
	//resp.Error.ToastKey = "video_call_toast_device_block"
	content, err := userState.CreateRoom(m.idGenerator, request.PeerPubkey)
	if err != nil {
		return nil, err
	}

	m.userMap.Store(request.PeerPubkey, userState.Pubkey)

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

	// 如果被叫方已经接入,但还处于等待状态(没有选择 加入 还是 拒绝), 通知📢被叫方呼叫已取消
	if peerSock, exist := m.onlineUsers.Load(userState.PeerPubkey); exist {
		log.Info().Msg("callee online, notify cancel msg")

		pus := MustGetUserState(peerSock)
		pus.OnCancel()

		SendMsgToClient(peerSock, NotifyCancelChat, CancelChatNotify{
			RoomID: userState.RoomID.String(),
			Reason: request.Reason,
		})
	} else {
		log.Info().Msg("callee not found, skip notify cancel msg")
	}
	res.Ok = true

	m.userMap.Delete(userState.PeerPubkey)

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
	if !userState.CanJoin() {
		log.Debug().Msg("state error, cannot join")
		return defaultCatchAllErrResp, nil
	}

	// 从服务器端保存的 呼叫信息中,找到被叫对应的主叫
	callerPubkey, shouldExist := m.userMap.Load(userState.Pubkey)
	if !shouldExist {
		log.Debug().Msg("caller not found")
		return defaultCatchAllErrResp, nil
	}

	// 通知主叫. 如果主叫不在线,按错误处理
	callerSock, exist := m.onlineUsers.Load(callerPubkey)
	if !exist {
		log.Debug().Msg("caller not online")
		return defaultCatchAllErrResp, nil
	}

	now := time.Now()
	callerUserState := MustGetUserState(callerSock)
	if !userState.JoinRoom(callerUserState, &now) {
		return defaultCatchAllErrResp, nil
	}

	SendMsgToClient(callerSock, NotifyAcceptChat, EmptyMsgNotify{})

	// 获取主叫创建房间时的 daily room URL
	defaultCatchAllErrResp.Error = nil
	defaultCatchAllErrResp.Content = &AcceptCallOK{
		DailyRoomURL:     callerUserState.RoomDailyURL,
		TokenExpiredTime: callerUserState.CreatedAt.Add(DailyTokenExpireTimeSeconds * time.Second).Unix(),
	}
	return defaultCatchAllErrResp, nil
}

func (m *RoomUserMgr) RejectChat(ctx context.Context, userState *UserState,
	request *RejectChatReq) (*RejectChatRes, error) {
	res := &RejectChatRes{Ok: false}

	if !userState.CanReject() {
		return res, nil
	}
	callerPubKey, exist := m.userMap.Load(userState.Pubkey)
	if !exist {
		log.Info().Msg("reject call: caller not found")
		return res, nil
	}

	if !userState.Reject() {
		log.Info().Msg("reject failed")
	}

	m.userMap.Delete(userState.Pubkey)

	// 通知主叫 TODO 恰好主叫不在线,这种情况暂不处理
	if peerSock, exist := m.onlineUsers.Load(callerPubKey); exist {
		peerUserState := MustGetUserState(peerSock)
		peerUserState.OnReject()
		SendMsgToClient(peerSock, NotifyRejectChat, EmptyMsgNotify{})
	} else {
		log.Warn().Msg("caller not found")
	}

	res.Ok = true
	return res, nil
}

func (m *RoomUserMgr) EndChat(ctx context.Context, userState *UserState, request *EndChatReq) (*EndChatRes, error) {
	res := &EndChatRes{Ok: false}

	if !userState.CanEnd() {
		return res, nil
	}

	peerPubKey := userState.PeerPubkey
	if peerSock, exist := m.onlineUsers.Load(peerPubKey); exist {
		peerUserState := MustGetUserState(peerSock)
		peerUserState.OnPeerEndCall()
		SendMsgToClient(peerSock, NotifyEndChat, EmptyMsgNotify{})
	} else {
		log.Info().Msg("peer client maybe not online")
	}
	if userState.EndCall() {
		res.Ok = true
		var callee string
		if userState.Role == CallRoleCaller {
			callee = userState.PeerPubkey
		} else if userState.Role == CallRoleCallee {
			callee = userState.Pubkey
		}
		m.userMap.Delete(callee)
	} else {
		log.Warn().Msg("end call failed")
	}
	return res, nil
}

func (m *RoomUserMgr) RestoreCall(ctx context.Context, userState *UserState, request *RestoreCallReq) (*RestoreCallRes, error) {
	res := &RestoreCallRes{}
	res.Ok = userState.Restore()
	log.Info().
		Interface("us", userState).
		Bool("ok?", res.Ok).
		Msg("restore call")
	return res, nil
}
