package chat

import (
	"github.com/lxzan/gws"
	"github.com/rs/zerolog/log"
	"net/http"
	"time"
)

type (
	Handler struct {
		sessions *gws.ConcurrentMap[string, *gws.Conn]
	}
)

var (
	wsUpgrader = gws.NewUpgrader(&Handler{
		sessions: gws.NewConcurrentMap[string, *gws.Conn](16),
	}, &gws.ServerOption{
		ReadAsyncEnabled: true,
		CompressEnabled:  true,
	})
)

func websocketHandler(writer http.ResponseWriter, request *http.Request) {
	// 检查签名, 通过后完成upgrade
	createRoomReq, err := decodeCreateRoomRequest(request)
	if err != nil {
		log.Err(err).Msg("bad request")
		writer.WriteHeader(http.StatusBadRequest)
		_, _ = writer.Write([]byte(err.Error()))
		return
	}

	log.Info().
		Msgf("%#v", createRoomReq)
	if !createRoomReq.Verify() {
		return
	}

	// 检查主叫是否已经创建过房间, 是否已经是被叫
	// 检查被叫的状态是否ok, 全部ok之后,才能建立房间, 升级到ws协议
	ws, err := wsUpgrader.Upgrade(writer, request)
	if err != nil {
		return
	}
	log.Info().
		Msgf("ws upgrade ok %p", ws)

	go func() {
		// Blocking prevents the context from being GC.
		ws.ReadLoop()
	}()
}

const (
	PingInterval = 3 * time.Second
	PingWait     = 2 * time.Second
)

func (h *Handler) OnOpen(ws *gws.Conn) {
	// 设置 读写超时时间, ping + 等待间隔
	_ = ws.SetDeadline(time.Now().Add(PingInterval + PingWait))
	log.Info().
		Msgf("ws upgrade ok %p", ws)
	log.Info().
		Interface("wsc", ws).
		Msg("ws opened")
}

func (handle *Handler) OnClose(socket *gws.Conn, err error) {
	log.Info().Msg("ws closed")
}

func (handler *Handler) OnPing(socket *gws.Conn, payload []byte) {
	_ = socket.SetDeadline(time.Now().Add(PingInterval + PingWait))
	_ = socket.WritePong(nil)
	log.Info().Msg("ws on ping")
}

func (handler *Handler) OnPong(socket *gws.Conn, payload []byte) {
	log.Info().Msg("ws on pong")
}

func (c *Handler) OnMessage(socket *gws.Conn, message *gws.Message) {
	defer message.Close() // always return nil

	//defer func(message *gws.Message) {
	//	_ = message.Close()
	//}(message)

	log.Info().
		Str("msg", string(message.Bytes())).
		Msg("on msg")

	_ = socket.WriteMessage(message.Opcode, message.Bytes())
}
