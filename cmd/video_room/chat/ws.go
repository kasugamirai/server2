package chat

import (
	"encoding/json"
	"errors"
	"freefrom.space/nobot/room"
	"github.com/lxzan/gws"
	"github.com/rs/zerolog/log"
	"net/http"
	"time"
)

type (
	Handler struct {
		sessions  *gws.ConcurrentMap[string, *gws.Conn]
		entClient *room.Client
	}
)

const (
	PingInterval = 3 * time.Second
	PingWait     = 2 * time.Second
)

func NewWebsocketHandler(entClient *room.Client) func(http.ResponseWriter, *http.Request) {
	handler := &Handler{
		sessions:  gws.NewConcurrentMap[string, *gws.Conn](16),
		entClient: entClient,
	}
	wsUpgrader := gws.NewUpgrader(handler, &gws.ServerOption{
		ReadAsyncEnabled: true,
		CompressEnabled:  true,
		Authorize:        NewWsAuthorize(handler),
	})
	return func(writer http.ResponseWriter, request *http.Request) {
		ws, err := wsUpgrader.Upgrade(writer, request)
		if err != nil {
			log.Err(err).Msg("ws upgrade failed")
			return
		}
		go func() {
			// Blocking prevents the context from being GC.
			ws.ReadLoop()
		}()
	}
}

func NewWsAuthorize(h *Handler) func(*http.Request, gws.SessionStorage) bool {
	return func(request *http.Request, session gws.SessionStorage) bool {
		// 检查客户端请求参数是否合法, 其余的状态检查在连接建立后再检查, 这样可以简化(统一)处理,方便客户端获取错误返回值
		connUser, err := decodeConnUser(request)
		if err != nil {
			log.Err(err).Msg("decode failed")
			return false
		}
		if !connUser.Verify() {
			return false
		}

		session.Store(WsSessionKeyClientID, connUser)
		return true
	}
}

func GetConnUser(ws *gws.Conn) *ConnUser {
	crReq, exist := ws.Session().Load(WsSessionKeyClientID)
	if exist {
		return crReq.(*ConnUser)
	} else {
		return nil
	}
}

func (h *Handler) OnOpen(ws *gws.Conn) {
	// 确保一个用户只能有一个活跃的ws连接.
	// 连接建立之后, 即使断开重连,其 房间状态也不会丢失
	clientData := GetConnUser(ws)
	if clientData == nil {
		ws.WriteClose(1000, []byte("server state exception"))
		return
	}
	if conn, ok := h.sessions.Load(clientData.Pubkey); ok {
		conn.WriteClose(1000, []byte("close existing sock"))
	}

	// 设置 读写超时时间, ping + 等待间隔
	_ = ws.SetDeadline(time.Now().Add(PingInterval + PingWait))
	log.Info().
		Msgf("ws on open: %p", ws)
	log.Info().
		Interface("wsc", ws).
		Msg("ws opened")
}

func (h *Handler) KickConn(socket *gws.Conn, reason string) {
	log.Info().
		Msg("kick client")
	socket.WriteClose(1000, []byte(reason))
}

func (h *Handler) OnMessage(socket *gws.Conn, message *gws.Message) {
	defer message.Close()

	// simulate a simple ping msg
	if b := message.Bytes(); len(b) == 4 && string(b) == "ping" {
		h.OnPing(socket, nil)
		return
	}

	var strList []string
	if err := json.Unmarshal(message.Bytes(), &strList); err != nil {
		h.KickConn(socket, "invalid request format")
		return
	}
	if len(strList) != 2 {
		h.KickConn(socket, "invalid request format")
		return
	}

	resp, err := h.HandleRequest(socket, strList[0], strList[1])
	if err == nil {
		if err := socket.WriteMessage(message.Opcode, resp); err == nil {
			log.Debug().
				Str("cmd", strList[0]).
				Msg("response cmd ok")
		} else {
			log.Err(err).Msg("on msg: write msg failed")
		}
	} else {
		log.Err(err).Msg("handle request failed")

		var wsResp = WsResponse{
			Cmd:      strList[0],
			Ok:       false,
			ErrorMsg: err.Error(),
		}
		errResp, _ := json.Marshal(wsResp)
		_ = socket.WriteMessage(message.Opcode, errResp)
	}
}

var (
	ErrBadRequestDecodeJson = errors.New("ws handle request: bad request decode json")
	ErrBadRequestValidate   = errors.New("ws handle request: bad request validate request")
	ErrHandleCmdFailed      = errors.New("ws handle request: handle cmd failed")
	ErrResponseEncode       = errors.New("ws handle request: response encode failed")
	ErrUnknownCmd           = errors.New("ws handle request: unknown cmd")
)

// 检查主叫是否已经创建过房间, 是否已经是被叫

func (h *Handler) HandleRequest(socket *gws.Conn, cmd string, msg string) ([]byte, error) {
	log.Info().
		Str("cmd", cmd).
		Str("msg", msg).
		Msg("on msg")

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
		if resp, err := h.HandleCreateChat(socket, &request); err == nil {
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

func (h *Handler) HandleCreateChat(socket *gws.Conn, request *CreateChatReq) (*CreateChatRes, error) {
	var res = &CreateChatRes{
		ChatID:          "test",
		AllThinkerToken: "abc",
	}
	return res, nil
}

func (h *Handler) OnClose(socket *gws.Conn, err error) {
	log.Info().
		Str("reason", err.Error()).
		Msg("ws on close")
}

func (h *Handler) OnPing(socket *gws.Conn, payload []byte) {
	log.Info().Msg("on ping")
	_ = socket.SetDeadline(time.Now().Add(PingInterval + PingWait))
	_ = socket.WritePong([]byte("pong"))
}

func (h *Handler) OnPong(socket *gws.Conn, payload []byte) {
	log.Info().Msg("on pong")
}
