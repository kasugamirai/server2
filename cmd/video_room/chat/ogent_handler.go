package chat

import (
	"context"
	"database/sql"
	"freefrom.space/nobot/chat"
	ogent "freefrom.space/nobot/ogent/room"
	"github.com/go-faster/jx"
	"github.com/lxzan/gws"
)

type OgentHandler struct {
	Config   Config
	DbClient *chat.Client
	DB       *sql.DB
	Ws       *WsServer
}

func (o OgentHandler) GetRoomState(ctx context.Context) ([]ogent.GetRoomStateOKItem, error) {
	var respList []ogent.GetRoomStateOKItem
	o.Ws.handler.roomUserMgr.onlineUsers.Range(func(key string, value *gws.Conn) bool {
		var e jx.Encoder
		e.Str(key)
		s1 := e.Bytes()

		var e2 jx.Encoder
		e2.Str(value.RemoteAddr().String())
		s2 := e2.Bytes()

		respList = append(respList, map[string]jx.Raw{
			"key":         s1,
			"remote_addr": s2,
		})
		return true
	})
	return respList, nil
}

func NewOgentHandler(config Config, c *chat.Client, db *sql.DB, ws *WsServer) *OgentHandler {
	return &OgentHandler{
		Config:   config,
		DbClient: c,
		DB:       db,
		Ws:       ws,
	}
}

type (
	AppSecurityHandler struct{}
	appCtxKey          struct{}
)

var (
	ctxValueKey                       = &appCtxKey{}
	_           ogent.Handler         = (*OgentHandler)(nil)
	_           ogent.SecurityHandler = (*AppSecurityHandler)(nil)
)

func (p *AppSecurityHandler) HandleSecurityScheme(ctx context.Context,
	operationID string, token ogent.SecurityScheme) (context.Context, error) {
	return context.WithValue(ctx, ctxValueKey, ""), nil
}
