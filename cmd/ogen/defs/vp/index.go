package vp

import (
	_ "embed"
	"freefrom.space/nobot/cmd/ogen/bs"
	"freefrom.space/nobot/cmd/ogen/defs/vp/cc"
	"github.com/ogen-go/ogen"
	"github.com/rs/zerolog/log"
)

const (
	apiVersion   = "1.0.0"
	openAPITitle = "FromFrom API"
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
				SetURL("http://localhost:8002/gapi"),
			ogen.NewServer().
				SetDescription("development server").
				SetURL("https://devapi.freefrom.space/gapi"),
			ogen.NewServer().
				SetDescription("production server").
				SetURL("https://api.freefrom.space/gapi"),
		)
	return s
}

func CreateSpec() *ogen.Spec {
	log.Trace().Msg("creating spec")

	// 设置文档信息， 添加安全方案
	s := BasicDefs()

	ViDefs(s)
	VpDefs(s)
	AppVersionDefs(s)
	// 所有模块共用的请求参数 等

	// order matters, must be the last
	log.Trace().
		Msg("adding operation security settings")
	bs.SetOperationSecurity(s, cc.PublicOperations)

	return s
}
