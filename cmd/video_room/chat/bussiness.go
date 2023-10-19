package chat

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"freefrom.space/nobot/chat"
	"freefrom.space/nobot/chat/room"
	"github.com/carlmjohnson/requests"
	"github.com/golang-jwt/jwt/v5"
	"github.com/lxzan/gws"
	"github.com/rs/zerolog/log"
	"strconv"
	"time"
)

var (
	ErrBadRequestDecodeJson = errors.New("ws handle request: bad request decode json")
	ErrBadRequestValidate   = errors.New("ws handle request: bad request validate request")
	ErrHandleCmdFailed      = errors.New("ws handle request: handle cmd failed")
	ErrResponseEncode       = errors.New("ws handle request: response encode failed")
	ErrUnknownCmd           = errors.New("ws handle request: unknown cmd")
)

func SendMsgToClient(sock *gws.Conn, cmd string, msgPayload any) {
	var wsResp = WsResponse{
		Cmd:       cmd,
		Ok:        true,
		Data:      msgPayload,
		ErrorCode: 0,
		ErrorMsg:  "",
	}
	resp, err := json.Marshal(wsResp)
	if err != nil {
		return
	}
	err = sock.WriteMessage(gws.OpcodeText, resp)
	if err != nil {
		log.Err(err).Msg("write msg to client failed")
	}
}

func HandleRequest(ctx context.Context, h *Handler, clientData *ConnUser, cmd, msg string) ([]byte, error) {
	log.Debug().
		Str("cmd", cmd).
		Str("msg", msg).
		Msg("on msg")

	var wsResp = WsResponse{
		Cmd: cmd,
		Ok:  false,
	}
	// TODO code gen
	switch cmd {
	case CmdCreateChat:
		var request CreateChatReq
		if err := json.Unmarshal([]byte(msg), &request); err != nil {
			return nil, ErrBadRequestDecodeJson
		}
		if err := validate.Struct(&request); err != nil {
			return nil, ErrBadRequestValidate
		}
		if resp, err := HandleCreateChat(ctx, h, clientData, &request); err == nil {
			wsResp.Data = resp
			wsResp.Ok = true
		} else {
			log.Err(err).Msg("handle cmd failed")
			return nil, ErrHandleCmdFailed
		}
	case CmdAcceptChat:

		var request AcceptChatReq
		if err := json.Unmarshal([]byte(msg), &request); err != nil {
			return nil, ErrBadRequestDecodeJson
		}
		if err := validate.Struct(&request); err != nil {
			return nil, ErrBadRequestValidate
		}
		if resp, err := HandleAcceptChat(ctx, h, clientData, &request); err == nil {
			wsResp.Data = resp
			wsResp.Ok = true
		} else {
			log.Err(err).Msg("handle cmd failed")
			return nil, ErrHandleCmdFailed
		}
	case CmdRejectChat:

		var request RejectChatReq
		if err := json.Unmarshal([]byte(msg), &request); err != nil {
			return nil, ErrBadRequestDecodeJson
		}
		if err := validate.Struct(&request); err != nil {
			return nil, ErrBadRequestValidate
		}
		if resp, err := HandleRejectChat(ctx, h, clientData, &request); err == nil {
			wsResp.Data = resp
			wsResp.Ok = true
		} else {
			log.Err(err).Msg("handle cmd failed")
			return nil, ErrHandleCmdFailed
		}
	case CmdCancelChat:
		var request CancelChatReq
		if err := json.Unmarshal([]byte(msg), &request); err != nil {
			return nil, ErrBadRequestDecodeJson
		}
		if err := validate.Struct(&request); err != nil {
			return nil, ErrBadRequestValidate
		}
		if resp, err := HandleCancelChat(ctx, h, clientData, &request); err == nil {
			wsResp.Data = resp
			wsResp.Ok = true
		} else {
			log.Err(err).Msg("handle cmd failed")
			return nil, ErrHandleCmdFailed
		}
	case CmdEndChat:
		var request EndChatReq
		if err := json.Unmarshal([]byte(msg), &request); err != nil {
			return nil, ErrBadRequestDecodeJson
		}
		if err := validate.Struct(&request); err != nil {
			return nil, ErrBadRequestValidate
		}
		if resp, err := HandleEndChat(ctx, h, clientData, &request); err == nil {
			wsResp.Data = resp
			wsResp.Ok = true
		} else {
			log.Err(err).Msg("handle cmd failed")
			return nil, ErrHandleCmdFailed
		}
	case CmdRestoreCall:
		var request RestoreCallReq
		if err := json.Unmarshal([]byte(msg), &request); err != nil {
			return nil, ErrBadRequestDecodeJson
		}
		if err := validate.Struct(&request); err != nil {
			return nil, ErrBadRequestValidate
		}
		if resp, err := HandleRestoreCall(ctx, h, clientData, &request); err == nil {
			wsResp.Data = resp
			wsResp.Ok = true
		} else {
			log.Err(err).Msg("handle cmd failed")
			return nil, ErrHandleCmdFailed
		}
	case CmdSyncState:
		var request SyncStateReq
		if err := json.Unmarshal([]byte(msg), &request); err != nil {
			return nil, ErrBadRequestDecodeJson
		}
		if err := validate.Struct(&request); err != nil {
			return nil, ErrBadRequestValidate
		}
		if resp, err := HandleSyncState(ctx, h, clientData, &request); err == nil {
			wsResp.Data = resp
			wsResp.Ok = true
		} else {
			log.Err(err).Msg("handle cmd failed")
			return nil, ErrHandleCmdFailed
		}
	default:
		return nil, ErrUnknownCmd
	}

	resp, err := json.Marshal(wsResp)
	if err != nil {
		return nil, ErrResponseEncode
	}
	return resp, nil
}

// 交互的指令定义
const (
	// 请求-响应 命令

	CmdCreateChat  = "CreateCall"
	CmdAcceptChat  = "AcceptCall"
	CmdRejectChat  = "RejectCall"
	CmdCancelChat  = "CancelCall"
	CmdEndChat     = "EndCall"
	CmdRestoreCall = "RestoreCall" // 如果客户端 网络异常(或者是进程异常结束,重新启动后恢复),重新连上服务器获取
	// 还没有结束的会话

	CmdSyncState = "SyncState" // 状态同步命令. 客户端定时请求,服务器返回最新状态
	// 服务器检测到状态变化时,也会主动推送更新给客户端

	// 通知类消息,服务器主动发给客户端
	// 主叫取消通话后, 服务器通知 被叫的命令

	NotifyAcceptChat = "NotifyAcceptCall"
	NotifyRejectChat = "NotifyRejectCall"
	NotifyCancelChat = "NotifyCancelCall"
	NotifyEndChat    = "NotifyEndCall"

	DefaultAvatarURL = "https://i.nostrimg.com/f1f4fa4b5c0e497e32bf8ce26a99c6214e665a5e773ace166c3f8a2abcef26bc/file.jpg"
)

// 交互的消息定义
type (

	// WsResponse 服务器返回给客户端的 通用response message
	WsResponse struct {
		Cmd       string `json:"cmd"`
		Ok        bool   `json:"ok"`
		Data      any    `json:"data"`
		ErrorCode int32  `json:"error_code"`
		ErrorMsg  string `json:"error_msg,omitempty"`
	}

	RestoreCallReq struct {
		DisplayName string `json:"display_name" validate:"required" mod:"trim" form:"display_name"`
		AvatarURL   string `json:"avatar_url" validate:"" form:"avatar_url"`
	}

	RestoreCallRes struct {
		Ok               bool   `json:"ok"`
		Reason           string `json:"reason,omitempty"`
		TokenExpiredTime int64  `json:"token_expired_time"`
		Token            string `json:"token,omitempty"`
	}

	CreateChatReq struct {
		DisplayName string `json:"display_name" validate:"required" mod:"trim" form:"display_name"`
		// 可以为空, 为空时使用服务器设置的默认值
		AvatarURL  string `json:"avatar_url" validate:"" form:"avatar_url"`
		PeerPubkey string `json:"peer_pubkey" validate:"required,hexadecimal,len=64"`
		CreatedAt  int64  `json:"created_at" validate:"required,gt=0"`
	}

	CreateChatOk struct {
		RoomID           string `json:"room_id" validate:"required,number"`
		Token            string `json:"token"`
		DailyRoomURL     string `json:"daily_room_url"`
		TokenExpiredTime int64  `json:"token_expired_time"`
	}
	CreateCallFailed struct {
		Code   int    `json:"code" validate:"required, oneof=0 1 2 3"`
		Reason string `json:"reason" validate:""`
		// 被叫通话中 已在其他设备通话中
		ToastKey string `json:"toast_key" validate:"oneof=video_call_toast_on_call_block video_call_toast_device_block"`
	}

	CreateChatRes struct {
		Content *CreateChatOk     `json:"content,omitempty"`
		Error   *CreateCallFailed `json:"error,omitempty"`
	}

	AcceptChatReq struct {
		RoomID      string `json:"room_id" validate:"required,number"`
		DisplayName string `json:"display_name" validate:"required" mod:"trim" form:"display_name"`
		AvatarURL   string `json:"avatar_url" validate:"" form:"avatar_url"`
		PeerPubkey  string `json:"peer_pubkey" validate:"required,hexadecimal,len=64"`
	}

	AcceptCallOK struct {
		TokenExpiredTime int64  `json:"token_expired_time"`
		DailyRoomURL     string `json:"daily_room_url"`
		Token            string `json:"token"`
	}

	AcceptCallFailed struct {
		Code   int    `json:"code" validate:"required"`
		Reason string `json:"reason" validate:""`
		// 主叫已取消、已中断的情况
		ToastKey string `json:"toast_key" validate:"oneof=video_call_toast_failed_to_create_call bad_request"`
	}

	AcceptChatRes struct {
		Content *AcceptCallOK     `json:"content,omitempty"`
		Error   *AcceptCallFailed `json:"error,omitempty"`
	}

	RejectChatReq struct {
		RoomID     string `json:"room_id" validate:"required,number"`
		PeerPubkey string `json:"peer_pubkey" validate:"required,hexadecimal,len=64"`
	}

	RejectChatRes struct {
		Ok bool `json:"ok"`
	}

	CancelChatReq struct {
		RoomID string `json:"room_id" validate:"required,number"`
		Reason string `json:"reason"`
	}

	CancelChatRes struct {
		Ok     bool   `json:"ok"`
		Reason string `json:"reason"`
	}

	EndChatReq struct {
		RoomID string `json:"room_id" validate:"required,number"`
		Reason string `json:"reason"`
	}

	EndChatRes struct {
		Ok bool `json:"ok"`
	}

	SyncStateReq struct {
	}

	// SyncStateNotify ping 消息时 返回 对端的状态给前端. 另外 对端 open close时发送通知
	SyncStateNotify struct {
		RoomState    string `json:"room_state"`
		PeerPingTime int64  `json:"peer_ping_time"` // 主叫上次活动时间. 单位:秒数
		PeerOnline   bool   `json:"peer_online"`
	}

	EmptyMsgNotify struct {
		Reason string `json:"reason"`
	}

	CancelChatNotify struct {
		RoomID string `json:"room_id"`
		Reason string `json:"reason"`
	}
)

func HandleCreateChat(ctx context.Context, h *Handler, clientState *ConnUser,
	request *CreateChatReq) (*CreateChatRes, error) {

	// 被叫不能是自己
	if clientState.Pubkey == request.PeerPubkey {
		return nil, ErrBadRequestValidate
	}

	resp := &CreateChatRes{
		Error: &CreateCallFailed{},
	}

	// 后续或许可以换成 使用 daily API,检查是否真的在会议中
	activeRoomList, err := h.DbClient.Room.Query().
		Where(
			room.Or(
				room.CallerIn(clientState.Pubkey, request.PeerPubkey),
				room.CalleeIn(clientState.Pubkey, request.PeerPubkey),
			),
			room.EndedAtIsNil(),
			room.StateIn(room.StateCreated, room.StateStarted),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}
	// 检查 主叫 被叫 当前的状态
	status := CheckRoomUserState(activeRoomList, clientState.Pubkey, request.PeerPubkey)
	switch status {
	case UrsCallerNotAvailable:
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
	// 视频呼叫发起之后,1分钟还没有建立通话,就过期. 继续尝试的话就 发起新的呼叫
	expiredTime := createdTime.Add(3 * time.Minute)
	dailyRoomInfo, err := BuildDailyRoom(clientState, request.DisplayName,
		request.AvatarURL, expiredTime)
	if err != nil {
		return nil, err
	}

	// 常规流程
	newRoom, err := h.DbClient.Room.Create().
		SetCaller(clientState.Pubkey).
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

	roomID := strconv.FormatInt(newRoom.ID, 10)

	// 客户端获取不到 avatar url的时候,设置一个默认值,否则 AT的sdk会因为没有头像而报错
	if request.AvatarURL == "" {
		request.AvatarURL = DefaultAvatarURL
	}
	userToken, err := BuildAllThinkerToken(roomID, clientState, request.DisplayName, request.AvatarURL, expiredTime)
	if err != nil {
		return nil, err
	}

	clientState.SetAsCaller(newRoom.ID, &createdTime)

	resp.Error = nil
	resp.Content = &CreateChatOk{
		RoomID:           roomID,
		DailyRoomURL:     dailyRoomInfo.Url,
		Token:            userToken,
		TokenExpiredTime: expiredTime.Unix(),
	}
	return resp, nil
}

func HandleCancelChat(ctx context.Context, h *Handler, clientData *ConnUser,
	request *CancelChatReq) (*CancelChatRes, error) {
	res := &CancelChatRes{
		Ok: false,
	}

	chatID, _ := strconv.Atoi(request.RoomID)

	targetRoom, err := h.DbClient.Room.Query().
		Where(
			// 直接严格检查当前房间 状态是否可以取消
			room.IDEQ(int64(chatID)),
			room.StateEQ(room.StateCreated),
			room.CallerEQ(clientData.Pubkey),
			room.EndedAtIsNil(),
		).
		First(ctx)
	if chat.IsNotFound(err) {
		res.Reason = "target room not found"
		return res, nil
	} else if err != nil {
		return nil, err
	}

	// 更新房间状态 为 已取消
	now := time.Now()
	err = h.DbClient.Room.UpdateOne(targetRoom).
		SetState(room.StateCancelled).
		SetEndedAt(now).
		Exec(ctx)
	if err != nil {
		return nil, err
	}
	// 如果被叫方已经接入,但还处于等待状态(没有选择 加入 还是 拒绝), 通知📢被叫方呼叫已取消
	if peerSock, exist := h.sessions.Load(targetRoom.Callee); exist {
		SendMsgToClient(peerSock, NotifyCancelChat, CancelChatNotify{
			RoomID: request.RoomID,
			Reason: request.Reason,
		})
	}

	res.Ok = true
	return res, nil
}

func HandleAcceptChat(ctx context.Context, h *Handler, clientData *ConnUser,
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
	tRoom, err := h.DbClient.Room.Query().
		Where(room.IDEQ(int64(roomID)),
			// 直接在查询时严格检查各个条件
			room.CallerEQ(request.PeerPubkey),
			room.CalleeEQ(clientData.Pubkey),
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
	if peerSock, exist := h.sessions.Load(tRoom.Caller); exist {
		peerClientData := MustGetUserInfo(peerSock)
		clientData.SetAsCallee(peerClientData.RoomState)
		SendMsgToClient(peerSock, NotifyAcceptChat, EmptyMsgNotify{})
	} else {
		return defaultCatchAllErrResp, nil
	}

	// 参数有效后, 更新db状态
	err = h.DbClient.Room.UpdateOne(tRoom).
		SetState(room.StateStarted).
		SetStartedAt(time.Now()).
		Exec(ctx)
	if err != nil {
		return nil, err
	}

	// 创建token
	expireTime := time.Now().Add(3 * time.Minute)
	if request.AvatarURL == "" {
		request.AvatarURL = DefaultAvatarURL
	}
	userToken, err := BuildAllThinkerToken(request.RoomID, clientData, request.DisplayName, request.AvatarURL, expireTime)
	defaultCatchAllErrResp.Error = nil
	defaultCatchAllErrResp.Content = &AcceptCallOK{
		Token:        userToken,
		DailyRoomURL: tRoom.DailyRoomURL,
	}
	if tRoom.DailyExpiredTime != nil {
		defaultCatchAllErrResp.Content.TokenExpiredTime = tRoom.DailyExpiredTime.Unix()
	}

	return defaultCatchAllErrResp, nil
}

func HandleRejectChat(ctx context.Context, h *Handler, clientData *ConnUser,
	request *RejectChatReq) (*RejectChatRes, error) {
	res := &RejectChatRes{Ok: false}

	roomID, _ := strconv.Atoi(request.RoomID)
	tRoom, err := h.DbClient.Room.Query().
		Where(room.IDEQ(int64(roomID)),
			room.CalleeEQ(clientData.Pubkey),
		).
		First(ctx)
	if chat.IsNotFound(err) {
		return res, nil
	} else if err != nil {
		return nil, err
	}

	// 参数有效后, 更新db状态
	err = h.DbClient.Room.UpdateOne(tRoom).
		SetState(room.StateRejected).
		SetEndedAt(time.Now()).
		Exec(ctx)
	if err != nil {
		return nil, err
	}

	// 通知主叫 TODO 恰好主叫不在线,这种情况暂不处理
	if peerSock, exist := h.sessions.Load(tRoom.Caller); exist {
		SendMsgToClient(peerSock, NotifyRejectChat, EmptyMsgNotify{})
	}
	// 创建token
	res.Ok = true
	return res, nil
}

func HandleEndChat(ctx context.Context, h *Handler, clientData *ConnUser,
	request *EndChatReq) (*EndChatRes, error) {
	roomID, _ := strconv.Atoi(request.RoomID)
	res := &EndChatRes{
		Ok: false,
	}

	if clientData.RoomState == nil || clientData.RoomState.RoomID != int64(roomID) {
		return res, nil
	}

	tRoom, err := h.DbClient.Room.Query().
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
	err = h.DbClient.Room.UpdateOne(tRoom).
		SetState(room.StateEnded).
		SetEndedAt(now).
		Exec(ctx)

	var peerPubKey string
	if tRoom.Caller == clientData.Pubkey {
		peerPubKey = tRoom.Callee
	} else if tRoom.Callee == clientData.Pubkey {
		peerPubKey = tRoom.Caller
	}

	if peerSock, exist := h.sessions.Load(peerPubKey); exist {
		SendMsgToClient(peerSock, NotifyEndChat, EmptyMsgNotify{})
	} else {
		log.Info().Msg("peer client maybe not online")
	}

	res.Ok = true
	return res, nil
}

func HandleRestoreCall(ctx context.Context, h *Handler, clientData *ConnUser,
	request *RestoreCallReq) (*RestoreCallRes, error) {
	res := &RestoreCallRes{}
	// 这块需要常规部分全部完成之后再调试,确定
	// 从用户公钥, 获取用户当前状态: 是否在通话中. 是的话,重新生成token, 设置为online状态,恢复
	// 无法恢复(房间不存在,房间已经结束) 返回false,用户需要发起新的呼叫请求

	tRoom, err := h.DbClient.Room.Query().
		Where(
			room.StateIn(room.StateCreated, room.StateStarted),
			room.EndedAtIsNil(),
			room.Or(
				room.CallerEQ(clientData.Pubkey),
				room.CalleeEQ(clientData.Pubkey),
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

	var peerPubKey string
	if tRoom.Caller == clientData.Pubkey {
		peerPubKey = tRoom.Callee
	} else {
		peerPubKey = tRoom.Caller
	}
	if peerSock, exist := h.sessions.Load(peerPubKey); exist {
		peerClientData := MustGetUserInfo(peerSock)
		if peerClientData.RoomState != nil {
			clientData.RoomState = peerClientData.RoomState
		}
	}
	expireTime := time.Now().Add(3 * time.Minute)
	// 客户端获取不到 avatar url的时候,设置一个默认值,否则 AT的sdk会因为没有头像而报错
	if request.AvatarURL == "" {
		request.AvatarURL = DefaultAvatarURL
	}
	roomID := strconv.FormatInt(tRoom.ID, 10)

	userToken, err := BuildAllThinkerToken(roomID, clientData, request.DisplayName, request.AvatarURL, expireTime)
	if err != nil {
		return nil, err
	}

	res.Ok = true
	res.Token = userToken
	res.TokenExpiredTime = expireTime.Unix()
	return res, nil
}

func HandleSyncState(ctx context.Context, h *Handler, clientData *ConnUser,
	request *SyncStateReq) (*SyncStateNotify, error) {
	// 客户端发送ping消息, 服务器在pong消息中返回当前房间状态给客户端
	return clientData.BuildRoomState(), nil
}

var (
	// 密钥 key，当前环境固定值
	decodedSecret = MustDecodeBase64("MTIzZGY0MzU0MzI1c2FmZHNhZmRuYnJlczI0NTQzMWlndWh4Y3ZyeXNkYWdmc2RnZmRnZmRzdmh0cmo=")
)

func MustDecodeBase64(encodedString string) []byte {
	decoded, err := base64.StdEncoding.DecodeString(encodedString)
	if err != nil {
		panic(err)
	}
	return decoded
}

const (
	DailyURLBase = "https://api.daily.co/v1/"
	DailyRooms   = DailyURLBase + "rooms/"

	HeaderAuth      = "Authorization"
	HeaderAuthValue = "Bearer " + FreeFromAPIKey

	// FreeFromAPIKey https://dashboard.daily.co/developers 参考这里
	FreeFromAPIKey = "5dc2be5bbea222ab37bc926a7ecb50b6f1de0c35e38b514055c57dae1638e4d1"
)

type CreateRoomReq struct {
	Properties RoomProps `json:"properties,omitempty"`
}

// RoomProps are room creation properties relevant to this demo.
type RoomProps struct {
	Exp int64 `json:"exp,omitempty"`
	//EnablePrejoinUI bool  `json:"enable_prejoin_ui"`
}
type CreateRoomRes struct {
	Id         string    `json:"id"`
	Name       string    `json:"name"`
	ApiCreated bool      `json:"api_created"`
	Privacy    string    `json:"privacy"`
	Url        string    `json:"url"`
	CreatedAt  time.Time `json:"created_at"`
	Config     struct {
		Exp int `json:"exp"`
	} `json:"config"`
}

func BuildDailyRoom(connUser *ConnUser, name, avatar string,
	expireTime time.Time) (*CreateRoomRes, error) {
	req := CreateRoomReq{
		Properties: RoomProps{
			Exp: expireTime.Unix(),
		},
	}

	var res CreateRoomRes
	err := requests.URL(DailyRooms).
		Header(HeaderAuth, HeaderAuthValue).
		BodyJSON(req).
		ToJSON(&res).
		Fetch(context.Background())
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func BuildAllThinkerToken(roomID string, connUser *ConnUser, name, avatar string,
	expireTime time.Time) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":          "meet.freefrom.club", // 视频服务域名（可含端口），当前环境固定值
		"iss":          "freefrom",           // Issuer：业务发起端id-双方商定好的标识符，当前环境固定值
		"aud":          "freefrom_meet",      // Audience：视频服务接收端id-双方商定好的标识符，当前环境固定值
		"exp":          expireTime.Unix(),
		"maxOccupants": 2, // 最大限制人数，可自定义
		"context": map[string]any{
			"user": map[string]any{
				"id":           connUser.Pubkey, // 用户ID，即用户唯一标志符，可自定义
				"name":         name,
				"avatar":       avatar,
				"meetRoomRole": "1", // 用户角色：1 主持人 2 成员，可自定义
			},
		},
		"room": roomID,
	})

	// Sign the token using HS256 and the decoded secret key
	return token.SignedString(decodedSecret)
}
