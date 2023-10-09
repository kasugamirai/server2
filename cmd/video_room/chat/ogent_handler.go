package chat

import (
	"context"
	"database/sql"

	"freefrom.space/nobot/chat"
	ogent "freefrom.space/nobot/ogent/room"
)

type OgentHandler struct {
	Config   Config
	DbClient *chat.Client
	DB       *sql.DB
}

func NewOgentHandler(config Config, c *chat.Client, db *sql.DB) *OgentHandler {
	return &OgentHandler{
		Config:   config,
		DbClient: c,
		DB:       db,
	}
}

func (o OgentHandler) GetVerifiedUserList(ctx context.Context) ([]ogent.GetVerifiedUserListOKItem, error) {
	return []ogent.GetVerifiedUserListOKItem{}, nil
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
