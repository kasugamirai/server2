package api

import (
	"github.com/lxzan/gws"
	"github.com/rs/zerolog/log"
	"time"
)

const (
	PingInterval = 10 * time.Second
	PingWait     = 5 * time.Second
)

type Handler struct{}

func (c *Handler) OnOpen(socket *gws.Conn) {
	_ = socket.SetDeadline(time.Now().Add(PingInterval + PingWait))
	log.Info().Msg("ws opened")
}

func (c *Handler) OnClose(socket *gws.Conn, err error) {
	log.Info().Msg("ws closed")
}

func (c *Handler) OnPing(socket *gws.Conn, payload []byte) {
	_ = socket.SetDeadline(time.Now().Add(PingInterval + PingWait))
	_ = socket.WritePong(nil)
	log.Info().Msg("ws on ping")
}

func (c *Handler) OnPong(socket *gws.Conn, payload []byte) {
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
