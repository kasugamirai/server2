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

func NewWsAuthorize(h *Handler) func(*http.Request, gws.SessionStorage) bool {
	return func(request *http.Request, session gws.SessionStorage) bool {
		createRoomReq, err := decodeCreateRoomRequest(request)
		if err != nil {
			return false
		}
		if !createRoomReq.Verify() {
			return false
		}
		session.Store(WsSessionKeyClientID, createRoomReq)
		return true
	}
}

func NewWebsocketHandler(entClient *room.Client) func(http.ResponseWriter, *http.Request) {
	// 检查签名, 通过后完成upgrade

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
		// 检查主叫是否已经创建过房间, 是否已经是被叫
		// 检查被叫的状态是否ok, 全部ok之后,才能建立房间, 升级到ws协议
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

const (
	PingInterval = 3 * time.Second
	PingWait     = 2 * time.Second
)

func (h *Handler) OnOpen(ws *gws.Conn) {
	// 设置 读写超时时间, ping + 等待间隔
	_ = ws.SetDeadline(time.Now().Add(PingInterval + PingWait))
	log.Info().
		Msgf("ws on open: %p", ws)
	log.Info().
		Interface("wsc", ws).
		Msg("ws opened")
}

func (h *Handler) OnClose(socket *gws.Conn, err error) {
	log.Info().Msg("ws closed")
}

func (h *Handler) OnPing(socket *gws.Conn, payload []byte) {
	_ = socket.SetDeadline(time.Now().Add(PingInterval + PingWait))
	_ = socket.WritePong(nil)
}

func (h *Handler) OnPong(socket *gws.Conn, payload []byte) {
}

func (h *Handler) OnMessage(socket *gws.Conn, message *gws.Message) {
	defer message.Close()

	//defer func(message *gws.Message) {
	//	_ = message.Close()
	//}(message)

	log.Info().
		Str("msg", string(message.Bytes())).
		Msg("on msg")

	_ = socket.WriteMessage(message.Opcode, message.Bytes())
}
