package chat

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"freefrom.space/nobot/chat"
	"freefrom.space/nobot/chat/room"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/schnorr"
	"github.com/go-playground/form/v4"
	"github.com/go-playground/mold/v4/modifiers"
	"github.com/go-playground/validator/v10"
	"github.com/lxzan/gws"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type RoomUserMgr struct {
	// 本服务器当前连接的 conn, key是用户公钥, hex格式
	onlineUsers *gws.ConcurrentMap[string, *gws.Conn]
	// 房间 状态 当前只在db中维护更新
	dbClient *chat.Client
}

const (
	CallerAutoTimeoutSeconds = 30 // 主叫30秒钟未得到回应,自动挂断
	// DailyTokenExpireTimeSeconds 视频呼叫发起之后,1分钟还没有建立通话,就过期. 继续尝试的话就 发起新的呼叫
	DailyTokenExpireTimeSeconds = 60
)

func NewRoomUserMgr(entClient *chat.Client) *RoomUserMgr {
	return &RoomUserMgr{
		onlineUsers: gws.NewConcurrentMap[string, *gws.Conn](16),
		dbClient:    entClient,
	}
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
	if userState.Pubkey == request.PeerPubkey {
		return nil, ErrBadRequestValidate
	}

	resp := &CreateChatRes{
		Error: &CreateCallFailed{},
	}

	// 后续或许可以换成 使用 daily API,检查是否真的在会议中
	activeRoomList, err := m.dbClient.Room.Query().
		Where(
			room.Or(
				room.CallerIn(userState.Pubkey, request.PeerPubkey),
				room.CalleeIn(userState.Pubkey, request.PeerPubkey),
			),
			room.EndedAtIsNil(),
			room.StateIn(room.StateCreated, room.StateStarted),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}

	// 检查 主叫 被叫 当前的状态
	status := CheckRoomUserState(activeRoomList, userState.Pubkey, request.PeerPubkey)
	switch status {
	case UrsCallerNotAvailable:
		// TODO 临时禁用 重复创建房间检查
		resp.Error.Code = int(status)
		resp.Error.ToastKey = "video_call_toast_device_block"
		return resp, nil
	case UrsCalleeNotAvailable:
		resp.Error.Code = int(status)
		resp.Error.ToastKey = "video_call_toast_on_call_block"
		return resp, nil
	case UrsAllOk:
	}

	createdTime := time.Now()
	expiredTime := createdTime.Add(DailyTokenExpireTimeSeconds * time.Second)
	dailyRoomInfo, err := BuildDailyRoom(userState, request.DisplayName,
		request.AvatarURL, expiredTime)
	if err != nil {
		return nil, err
	}

	// 常规流程
	newRoom, err := m.dbClient.Room.Create().
		SetCaller(userState.Pubkey).
		SetCallee(request.PeerPubkey).
		SetState(room.StateCreated).
		SetCreatedAt(createdTime).
		SetNillableEndedAt(nil).
		SetDailyRoomID(dailyRoomInfo.Id).
		SetDailyRoomURL(dailyRoomInfo.Url).
		SetDailyExpiredTime(expiredTime).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	userState.CreateRoom(newRoom.ID, &createdTime)

	roomID := strconv.FormatInt(newRoom.ID, 10)
	resp.Error = nil
	resp.Content = &CreateChatOk{
		RoomID:           roomID,
		DailyRoomURL:     dailyRoomInfo.Url,
		TokenExpiredTime: expiredTime.Unix(),
	}
	return resp, nil
}

func (m *RoomUserMgr) CancelCall(ctx context.Context, userState *UserState, request *CancelChatReq) (*CancelChatRes, error) {
	res := &CancelChatRes{
		Ok: false,
	}
	if !userState.CanCancel() {
		res.Reason = "invalid state cannot cancel"
		return res, nil
	}

	targetRoom, err := m.dbClient.Room.Query().
		Where(
			room.StateEQ(room.StateCreated),
			room.CallerEQ(userState.Pubkey),
			room.EndedAtIsNil(),
		).
		First(ctx)
	if chat.IsNotFound(err) {
		res.Reason = "target room not found"
		return res, nil
	} else if err != nil {
		return nil, err
	}

	userState.Cancel()

	// 更新房间 状态 为 已取消
	now := time.Now()
	err = m.dbClient.Room.UpdateOne(targetRoom).
		SetState(room.StateCancelled).
		SetEndedAt(now).
		Exec(ctx)
	if err != nil {
		return nil, err
	}
	// 如果被叫方已经接入,但还处于等待状态(没有选择 加入 还是 拒绝), 通知📢被叫方呼叫已取消
	if peerSock, exist := m.onlineUsers.Load(targetRoom.Callee); exist {
		SendMsgToClient(peerSock, NotifyCancelChat, CancelChatNotify{
			RoomID: request.RoomID,
			Reason: request.Reason,
		})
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

type (
	Config struct {
		AppMode   string
		DbURL     string
		DbMigrate bool
		Port      int
		LogLevel  zerolog.Level
		Verbose   bool
		ApiPrefix string
	}

	UserReqParam struct {
		// ws连接时, 客户端上传的基础信息. 通过校验后才能成功建立ws连接
		Pubkey    string   `validate:"required,hexadecimal,len=64" form:"pubkey"`
		TimeStamp int64    `validate:"required,gt=0" form:"timestamp"`
		Sign      string   `validate:"required,base64" form:"sign"`
		Role      CallRole `validate:"required,oneof=caller callee" form:"role"`
	}

	UserState struct {
		UserReqParam

		// 运行时状态
		// 创建/加入房间后的 room id.
		PeerPubkey string
		PeerOnline bool
		RoomID     int64
		RoomState  RoomState

		ConnectedAt time.Time `form:"-"` // ws连接时间
		CreatedAt   time.Time
		StartedAt   time.Time

		mu sync.Mutex
	}

	CallRole  string
	RoomState string
)

const (
	WsSessionKeyClientID = "WsSessionKeyClientID"

	CallRoleCaller CallRole = "caller"
	CallRoleCallee CallRole = "callee"

	StateInit      RoomState = "" // 用户连上ws之后,还未发送第一个创建房间/加入/拒绝房间的命令之前
	StateCreated   RoomState = "created"
	StateStarted   RoomState = "started"
	StateEnded     RoomState = "ended"
	StateRejected  RoomState = "rejected"
	StateCancelled RoomState = "cancelled"
	StateException RoomState = "exception"
)

func userStateFromRequest(r *http.Request) (*UserState, error) {
	req := &UserReqParam{}
	queryValues := r.URL.Query()
	if err := formDecoder.Decode(req, queryValues); err != nil {
		return nil, err
	}
	if err := conform.Struct(context.Background(), req); err != nil {
		return nil, err
	}
	if err := validate.Struct(req); err != nil {
		return nil, err
	}
	if !req.verify() {
		log.Error().Str("pubkey", req.Pubkey).Msg("Verification failed for pubkey")
		return nil, ErrSignatureInvalid
	}
	userState := &UserState{UserReqParam: *req}
	userState.Init()
	return userState, nil
}

var ErrSignatureInvalid = errors.New("signature invalid")

func CheckSignature(inputMsg string, sigMsg string, pubkeyHex string) (bool, error) {
	pk, err := hex.DecodeString(pubkeyHex)
	if err != nil {
		return false, fmt.Errorf("event pubkey '%s' is invalid hex: %w", pubkeyHex, err)
	}

	pubkey, err := schnorr.ParsePubKey(pk)
	if err != nil {
		return false, fmt.Errorf("event has invalid pubkey '%s': %w", pubkeyHex, err)
	}
	signBuf, err := base64.StdEncoding.DecodeString(sigMsg)
	if err != nil {
		return false, fmt.Errorf("invalid base64 input '%s': %w", sigMsg, err)
	}

	sig, err := schnorr.ParseSignature(signBuf)
	if err != nil {
		return false, fmt.Errorf("failed to parse signature: %w", err)
	}

	// check signature
	h := sha256.Sum256([]byte(inputMsg))
	return sig.Verify(h[:], pubkey), nil
}

func (us *UserReqParam) verify() bool {
	return true
}

func (us *UserState) Init() {
	us.ConnectedAt = time.Now()
	us.RoomState = StateInit
}

// OffLine ws close的调用
func (us *UserState) OffLine() {
}

func (us *UserState) CreateRoom(roomID int64, now *time.Time) {
	us.mu.Lock()
	defer us.mu.Unlock()

	us.RoomID = roomID
	us.RoomState = StateCreated
	us.CreatedAt = *now
}

func (us *UserState) OnJoinRoom(joinTime *time.Time) bool {
	us.mu.Lock()
	defer us.mu.Unlock()
	if us.RoomState != StateCreated {
		log.Warn().Msg("user room state should be created when callee join")
		return false
	}
	us.RoomState = StateStarted
	us.StartedAt = *joinTime
	return true
}

func (us *UserState) JoinRoom(peerUser *UserState, now *time.Time) bool {
	us.mu.Lock()
	defer us.mu.Unlock()
	if us.RoomState != StateInit {
		log.Warn().Msg("user room state should be init when call join")
		return false
	}
	if !peerUser.OnJoinRoom(now) {
		log.Warn().Msg("join peer user failed")
		return false
	}

	us.RoomState = StateStarted
	us.PeerPubkey = peerUser.Pubkey
	us.StartedAt = *now
	return true
}

func (us *UserState) CanCancel() bool {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.RoomState == StateCreated {
		return true
	}
	return false
}

func (us *UserState) Cancel() {
	us.mu.Lock()
	defer us.mu.Unlock()

	if us.RoomState == StateCreated {
		log.Warn().Msg("user room state should be created when cancel")
		return
	}

	us.RoomState = StateCancelled
}

var (
	formDecoder = form.NewDecoder()
	validate    = validator.New()
	conform     = modifiers.New()
)
