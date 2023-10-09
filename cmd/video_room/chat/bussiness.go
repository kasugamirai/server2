package chat

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"freefrom.space/nobot/room/room"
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

func HandleRequest(ctx context.Context, h *Handler, socket *gws.Conn, cmd, msg string) ([]byte, error) {
	log.Debug().
		Str("cmd", cmd).
		Str("msg", msg).
		Msg("on msg")

	clientData := MustGetUserInfo(socket)
	var wsResp = WsResponse{
		Cmd: cmd,
		Ok:  false,
	}
	switch cmd {
	case CmdCreateChat:
		var request CreateChatReq
		if err := json.Unmarshal([]byte(msg), &request); err != nil {
			return nil, ErrBadRequestDecodeJson
		}
		if err := validate.Struct(&request); err != nil {
			return nil, ErrBadRequestValidate
		}
		if resp, err := HandleCreateChat(ctx, h, socket, clientData, &request); err == nil {
			wsResp.Data = resp
			wsResp.Ok = true
		} else {
			return nil, ErrHandleCmdFailed
		}
	case CmdAcceptChat:
	case CmdRejectChat:
	case CmdCancelChat:
	default:
		return nil, ErrUnknownCmd
	}

	resp, err := json.Marshal(wsResp)
	if err != nil {
		return nil, ErrResponseEncode
	}
	return resp, nil
}

const (
	CmdCreateChat = "CreateChat"
	CmdAcceptChat = "AcceptChat"
	CmdRejectChat = "RejectChat"
	CmdCancelChat = "CancelChat"
)

type (
	CmdDispatcher struct {
		h      *Handler
		socket *gws.Conn
	}

	// WsResponse 服务器返回给客户端的 通用response message
	WsResponse struct {
		Cmd       string `json:"cmd"`
		Ok        bool   `json:"ok"`
		Data      any    `json:"data"`
		ErrorCode int32  `json:"error_code"`
		ErrorMsg  string `json:"error_msg,omitempty"`
	}

	CreateChatReq struct {
		DisplayName string `json:"display_name" validate:"required" mod:"trim" form:"display_name"`
		AvatarURL   string `json:"avatar_url" validate:"required" form:"avatar_url"`
		PeerPubkey  string `json:"peer_pubkey" validate:"required,hexadecimal,len=64"`
		CreatedAt   int64  `json:"created_at" validate:"required,gt=0"`
	}

	CreateChatRes struct {
		ChatID          string `json:"chat_id"`
		AllThinkerToken string `json:"all_thinker_token"`
	}
)

// 检查主叫是否已经创建过房间, 是否已经是被叫

func HandleCreateChat(ctx context.Context, h *Handler, socket *gws.Conn, clientData *ConnUser,
	request *CreateChatReq) (*CreateChatRes, error) {
	peerPubkeyHex, _ := hex.DecodeString(request.PeerPubkey)

	activeRoomList, err := h.DbClient.Room.Query().
		Where(
			room.Or(
				room.CalleeIn(clientData.PubkeyHex, peerPubkeyHex),
				room.CallerIn(clientData.PubkeyHex, peerPubkeyHex),
			),
			room.EndedAtIsNil(),
			room.StateIn(room.StateCreated, room.StateStarted),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}
	// TODO 检查 主叫 被叫 当前的状态
	for _, activeRoom := range activeRoomList {
		if activeRoom.State == room.StateCreated {
			// 房间创建
			if bytes.Equal(activeRoom.Caller, clientData.PubkeyHex) {
				// 断线重连
			} else if bytes.Equal(activeRoom.Callee, clientData.PubkeyHex) {
				// 已经以被叫身份加入房间,必须先结束之前的,才能创建新的
			}
		} else if activeRoom.State == room.StateStarted {
			// 房间已经开始
			if bytes.Equal(activeRoom.Caller, clientData.PubkeyHex) {
				// 断线重连
			} else if bytes.Equal(activeRoom.Callee, clientData.PubkeyHex) {
				// 已经以被叫身份加入房间,必须先结束之前的,才能创建新的
			}
		}
	}

	// 常规流程
	createdTime := time.Now()
	newRoom, err := h.DbClient.Room.Create().
		SetCaller(clientData.PubkeyHex).
		SetCallee(peerPubkeyHex).
		SetState(room.StateCreated).
		SetCreatedAt(createdTime).
		SetNillableEndedAt(nil).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	var res = &CreateChatRes{
		ChatID:          strconv.FormatInt(newRoom.ID, 10),
		AllThinkerToken: "abc",
	}

	return res, nil
}
