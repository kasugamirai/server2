package chat

import (
	"context"
	"database/sql"

	ogent "freefrom.space/nobot/ogent/room"
	"freefrom.space/nobot/room"
)

type OgentHandler struct {
	Config   Config
	DbClient *room.Client
	DB       *sql.DB
}

func NewOgentHandler(config Config, c *room.Client, db *sql.DB) *OgentHandler {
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
