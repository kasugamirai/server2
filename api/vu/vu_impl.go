package vu

import (
	"context"
	"database/sql"
	"encoding/hex"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/verifieduser"
	ogent "freefrom.space/nobot/ogent/vp"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
)

type (
	Config struct {
		AppMode   string
		DbURL     string
		DbMigrate bool
		Port      int
		LogLevel  zerolog.Level
		Verbose   bool
		ApiPrefix string
	}

	ApiHandler struct {
		Config   Config
		DbClient *core.Client
		DB       *sql.DB
	}
)

func (p *ApiHandler) AddVerifiedInfo(ctx context.Context) (*ogent.AddVerifiedInfoOK, error) {
	//TODO implement me
	panic("implement me")
}

func (p *ApiHandler) GetVerifiedInfoList(ctx context.Context) ([]ogent.GetVerifiedInfoListOKItem, error) {
	//TODO implement me
	panic("implement me")
}

func (p *ApiHandler) RemoveVerifiedInfo(ctx context.Context) (*ogent.RemoveVerifiedInfoOK, error) {
	//TODO implement me
	panic("implement me")
}

func (p *ApiHandler) GetVerifiedUserList(ctx context.Context) ([]ogent.GetVerifiedUserListOKItem, error) {
	// TODO add a memory cache
	dbList, err := p.DbClient.VerifiedUser.Query().All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(dbList, func(item *core.VerifiedUser, index int) ogent.GetVerifiedUserListOKItem {
		return ogent.GetVerifiedUserListOKItem{
			Pubkey: hex.EncodeToString(item.HexPubKey),
			Kind:   ogent.GetVerifiedUserListOKItemKind(item.Kind),
		}
	}), nil
}

func (p *ApiHandler) AddVerifiedUser(ctx context.Context, req []ogent.AddVerifiedUserReqItem) (*ogent.AddVerifiedUserOK, error) {
	e := p.DbClient.VerifiedUser.CreateBulk(
		lo.Map(req, func(item ogent.AddVerifiedUserReqItem, index int) *core.VerifiedUserCreate {
			pubHex, err := hex.DecodeString(item.Pubkey)
			if err != nil {
				panic("never here, req is already checked by o gen")
			}
			return p.DbClient.VerifiedUser.Create().
				SetHexPubKey(pubHex).
				SetKind(string(item.Kind)).
				SetDesc(item.Desc)

		})...).OnConflictColumns(verifieduser.FieldHexPubKey).UpdateNewValues().Exec(ctx)
	if e != nil {
		return nil, e
	}
	return &ogent.AddVerifiedUserOK{
		Ok: true,
	}, nil
}
func (p *ApiHandler) RemoveVerifiedUser(ctx context.Context, req []ogent.RemoveVerifiedUserReqItem) (*ogent.RemoveVerifiedUserOK, error) {
	dc, e := p.DbClient.VerifiedUser.Delete().
		Where(verifieduser.HexPubKeyIn(
			lo.Map(req, func(item ogent.RemoveVerifiedUserReqItem, index int) []byte {
				pubHex, err := hex.DecodeString(item.Pubkey)
				if err != nil {
					panic("never here, req is already checked by o gen")
				}
				return pubHex
			})...),
		).
		Exec(ctx)
	if e != nil {
		return nil, e
	}
	log.Info().
		Int("delete count", dc).
		Msg("delete verified user ok")
	return &ogent.RemoveVerifiedUserOK{
		Ok: true,
	}, nil
}

type (
	AppSecurityHandler struct {
	}
	appCtxKey struct{}
)

func (p *AppSecurityHandler) HandleSecurityScheme(ctx context.Context,
	operationID string, token ogent.SecurityScheme) (context.Context, error) {
	return context.WithValue(ctx, ctxValueKey, ""), nil
}

var (
	ctxValueKey                       = &appCtxKey{}
	_           ogent.Handler         = (*ApiHandler)(nil)
	_           ogent.SecurityHandler = (*AppSecurityHandler)(nil)
)
