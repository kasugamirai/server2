package chat

import (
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
		// 检查客户端请求参数, 和服务器端状态
		createRoomReq, err := decodeCreateRoomRequest(request)
		if err != nil {
			return false
		}
		if !createRoomReq.Verify() {
			return false
		}
		// 检查主叫是否已经创建过房间, 是否已经是被叫
		// 检查被叫的状态是否ok, 全部ok之后,才能建立房间, 升级到ws协议

		session.Store(WsSessionKeyClientID, createRoomReq)
		return true
	}
}

func (h *Handler) OnOpen(ws *gws.Conn) {
	// 设置 读写超时时间, ping + 等待间隔
	_ = ws.SetDeadline(time.Now().Add(PingInterval + PingWait))
	log.Info().
		Msgf("ws on open: %p", ws)
	log.Info().
		Interface("wsc", ws).
		Msg("ws opened")
}

func (h *Handler) OnMessage(socket *gws.Conn, message *gws.Message) {
	defer message.Close()
	// simulate a simple ping msg
	if b := message.Bytes(); len(b) == 4 && string(b) == "ping" {
		h.OnPing(socket, nil)
		return
	}

	log.Info().
		Str("msg", string(message.Bytes())).
		Msg("on msg")

	err := socket.WriteMessage(message.Opcode, message.Bytes())
	if err != nil {
		log.Err(err).Msg("on msg: write msg failed")
	}
	_ = socket.WritePing([]byte("test"))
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
