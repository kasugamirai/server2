package chat

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/carlmjohnson/requests"
	"github.com/lxzan/gws"
	"github.com/rs/zerolog/log"
	"time"
)

var (
	ErrBadRequestDecodeJson = errors.New("ws handle request: bad request decode json")
	ErrBadRequestValidate   = errors.New("ws handle request: bad request validate request")
	ErrHandleCmdFailed      = errors.New("ws handle request: handle cmd failed")
	ErrResponseEncode       = errors.New("ws handle request: response encode failed")
	ErrUnknownCmd           = errors.New("ws handle request: unknown cmd")
	ErrStateException       = errors.New("ws handle request: error state")
	ErrNoResp               = errors.New("ws handle request: sync as ping, no resp")
)

func SendMsgToClient(sock *gws.Conn, cmd string, msgPayload any) bool {
	var wsResp = WsResponse{
		Cmd:       cmd,
		Ok:        true,
		Data:      msgPayload,
		ErrorCode: 0,
		ErrorMsg:  "",
	}
	resp, err := json.Marshal(wsResp)
	if err != nil {
		return false
	}
	err = sock.WriteMessage(gws.OpcodeText, resp)
	if err != nil {
		if errors.Is(err, gws.ErrConnClosed) {
			return true
		}
		log.Err(err).Msg("write msg to client failed")
		return false
	}

	if us := MustGetUserState(sock); us.CloseOnFinish {
		sock.WriteClose(1000, []byte("session finished with close flag"))
	}
	return false
}

func HandleRequest(ctx context.Context, h *WsHandler, wsc *gws.Conn, clientData *UserState, cmd, msg string) ([]byte, error) {
	if cmd != CmdSyncState {
		log.Info().
			Str("cmd", cmd).
			Str("msg", msg).
			Msg("ws on msg")
	}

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

		if resp, err := h.rum.CreateCall(ctx, clientData, &request); err == nil {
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

		if resp, err := h.rum.AcceptChat(ctx, clientData, &request); err == nil {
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
		if resp, err := h.rum.RejectChat(ctx, clientData, &request); err == nil {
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
		if resp, err := h.rum.CancelCall(ctx, clientData, &request); err == nil {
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
		if resp, err := h.rum.EndChat(ctx, clientData, &request); err == nil {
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
		if resp, err := h.rum.RestoreCall(ctx, clientData, &request); err == nil {
			wsResp.Data = resp
			wsResp.Ok = true
		} else {
			log.Err(err).Msg("handle cmd failed")
			return nil, ErrHandleCmdFailed
		}
	case CmdSyncState:
		h.OnPing(wsc, nil)
		return nil, ErrNoResp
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

	NotifyAlreadyOnline = "NotifyAlreadyOnline"

	// 通知类消息,服务器主动发给客户端
	// 主叫取消通话后, 服务器通知 被叫的命令

	NotifyAcceptChat = "NotifyAcceptCall"
	NotifyRejectChat = "NotifyRejectCall"
	NotifyCancelChat = "NotifyCancelCall"
	NotifyEndChat    = "NotifyEndCall"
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
		DisplayName string `json:"display_name" validate:"" mod:"trim" form:"display_name"`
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
		RoomID      string `json:"room_id" validate:""`
		DisplayName string `json:"display_name" validate:"" mod:"trim" form:"display_name"`
		AvatarURL   string `json:"avatar_url" validate:"" form:"avatar_url"`
		PeerPubkey  string `json:"peer_pubkey" validate:""`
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
		RoomID     string `json:"room_id" validate:""`     //number
		PeerPubkey string `json:"peer_pubkey" validate:""` //`validate:"hexadecimal,len=64"`
	}

	RejectChatRes struct {
		Ok bool `json:"ok"`
	}

	CancelChatReq struct {
		RoomID string `json:"room_id" validate:""`
		Reason string `json:"reason"`
	}

	CancelChatRes struct {
		Ok     bool   `json:"ok"`
		Reason string `json:"reason"`
	}

	EndChatReq struct {
		RoomID string `json:"room_id" validate:""`
		Reason string `json:"reason"`
	}

	EndChatRes struct {
		Ok bool `json:"ok"`
	}

	SyncStateReq struct{}

	// SyncStateNotify ping 消息时 返回 对端的状态给前端. 另外 对端 open close时发送通知
	SyncStateNotify struct {
		RoomState    string `json:"room_state"`
		PeerPingTime int64  `json:"peer_ping_time"` // 主叫上次活动时间. 单位:秒数
		PeerOnline   bool   `json:"peer_online"`
	}

	DuplicateNotify struct {
		ToastKey string `json:"toast_key" validate:"oneof=video_call_toast_on_call_block video_call_toast_device_block"`
	}

	EmptyMsgNotify struct {
		Reason string `json:"reason"`
	}

	CancelChatNotify struct {
		RoomID string `json:"room_id"`
		Reason string `json:"reason"`
	}
)

// daily sdk configs
const (
	DailyURLBase = "https://api.daily.co/v1/"
	DailyRooms   = DailyURLBase + "rooms/"

	HeaderAuth      = "Authorization"
	HeaderAuthValue = "Bearer " + FreeFromAPIKey

	// FreeFromAPIKey https://dashboard.daily.co/developers 参考这里
	FreeFromAPIKey           = "5dc2be5bbea222ab37bc926a7ecb50b6f1de0c35e38b514055c57dae1638e4d1"
	EjectAfterElapsedSeconds = 60 * 120
)

type CreateRoomReq struct {
	Properties RoomProps `json:"properties,omitempty"`
}

// RoomProps are room creation properties relevant to this demo.
type RoomProps struct {
	Exp               int64 `json:"exp,omitempty"`
	MaxParticipants   int64 `json:"max_participants"`
	EjectAfterElapsed int64 `json:"eject_after_elapsed"`
	// Eject a meeting participant this many seconds after the participant joins the meeting.
	// You can use this is a default length limit to prevent long meetings.
	// This can be overridden by setting eject properties of a meeting token.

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
		Exp               int `json:"exp"`
		MaxParticipants   int `json:"max_participants"`
		EjectAfterElapsed int `json:"eject_after_elapsed"`
	} `json:"config"`
}

// BuildDailyRoom https://docs.daily.co/reference/rest-api/rooms/create-room
func BuildDailyRoom(expireTime *time.Time) (*CreateRoomRes, error) {
	req := CreateRoomReq{
		Properties: RoomProps{
			Exp:               expireTime.Unix(),
			MaxParticipants:   2,
			EjectAfterElapsed: EjectAfterElapsedSeconds,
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
	//log.Debug().Interface("daily room resp", res).Msg("build room ok")
	return &res, nil
}
