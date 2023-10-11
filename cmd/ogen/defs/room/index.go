package room

import (
	_ "embed"
	"freefrom.space/nobot/cmd/ogen/bs"
	"freefrom.space/nobot/cmd/ogen/defs/room/cc"
	"github.com/ogen-go/ogen"
	"github.com/rs/zerolog/log"
)

const (
	apiVersion   = "1.0.0"
	openAPITitle = "FromFrom Chat API"
)

//go:embed info.md
var infoDesc string

func BasicDefs() *ogen.Spec {
	s := ogen.NewSpec()
	s.Init()
	s.Tags = append(s.Tags, cc.TagList...)

	s.SetOpenAPI("3.0.3").
		SetInfo(ogen.NewInfo().SetTitle(openAPITitle).
			SetDescription(infoDesc).
			SetVersion(apiVersion).
			SetLicense(ogen.NewLicense().
				SetName("Proprietary License").
				SetURL("https://freefrom.space")).
			SetTermsOfService("https://freefrom.space").
			SetContact(ogen.NewContact().
				SetName("dev").
				SetEmail("david@freefrom.space").
				SetURL("https://freefrom.space"))).
		AddServers(
			ogen.NewServer().
				SetDescription("dev server").
				SetURL("http://localhost:8050/chat"),
			ogen.NewServer().
				SetDescription("development server").
				SetURL("https://chat-dev.freefrom.space/chat"),
			ogen.NewServer().
				SetDescription("production server").
				SetURL("https://chat.freefrom.space/chat"),
		)
	return s
}

func CreateSpec() *ogen.Spec {
	log.Trace().Msg("creating spec")

	// 设置文档信息， 添加安全方案
	s := BasicDefs()

	ChatAPIDefs(s)
	// 所有模块共用的请求参数 等

	// order matters, must be the last
	log.Trace().
		Msg("adding operation security settings")
	bs.SetOperationSecurity(s, cc.PublicOperations)

	return s
}
