package vp

import (
	"freefrom.space/nobot/cmd/ogen/bs"
	"freefrom.space/nobot/cmd/ogen/defs/vp/cc"
	"github.com/ogen-go/ogen"
	"net/http"
)

func ViDefs(s *ogen.Spec) {
	s.AddNamedPathItems(
		ogen.NewPathItem().
			SetGet(ogen.NewOperation().
				SetSummary(cc.SummaryAddVerifiedInfoList).
				SetDescription(cc.DescAddVerifiedInfoList).
				AddTags(cc.TagVerifiedInfo).
				SetOperationID(cc.OpGetVerifiedInfoList).
				AddNamedResponses(
					ogen.NewResponse().
						SetDescription("ok").
						SetJSONContent(ogen.NewSchema().
							AddRequiredProperties(
								ogen.String().
									SetDescription("vip type").
									ToProperty("id"),
								ogen.String().
									SetDescription("icon URL").
									ToProperty("icon_url"),
								ogen.String().
									SetDescription("vip description").
									ToProperty("desc"),
							).
							AsArray()).
						ToNamed(bs.StatusCode(http.StatusOK)),
				),
			).
			SetPost(ogen.NewOperation().
				SetSummary(cc.SummaryAddVerifiedInfoList).
				SetDescription(cc.DescAddVerifiedInfoList).
				SetOperationID(cc.OpAddVerifiedInfoList).
				AddTags(cc.TagVerifiedInfo).
				AddNamedResponses(ogen.NewResponse().
					SetDescription("ok").
					SetJSONContent(ogen.NewSchema().
						AddRequiredProperties(
							ogen.Bool().ToProperty("ok"))).
					ToNamed(bs.StatusCode(http.StatusOK))),
			).
			SetDelete(ogen.NewOperation().
				SetSummary(cc.SummaryRemoveVerifiedInfoList).
				SetDescription(cc.DescRemoveVerifiedInfoList).
				SetOperationID(cc.OpRemoveVerifiedInfoList).
				AddTags(cc.TagVerifiedInfo).
				AddNamedResponses(ogen.NewResponse().
					SetDescription("ok").
					SetJSONContent(ogen.NewSchema().
						AddRequiredProperties(
							ogen.Bool().ToProperty("ok"))).
					ToNamed(bs.StatusCode(http.StatusOK)))).
			ToNamed(cc.PathVerifiedInfo),
	)
}

func VpDefs(s *ogen.Spec) {
	s.AddNamedPathItems(
		ogen.NewPathItem().
			SetGet(ogen.NewOperation().
				SetSummary(cc.SummaryGetVerifiedUserList).
				SetDescription(cc.DescGetVerifiedUserList).
				AddTags(cc.TagVerifiedUser).
				SetOperationID(cc.OpGetVerifiedUserList).
				AddNamedResponses(
					ogen.NewResponse().
						SetDescription("ok").
						SetJSONContent(ogen.NewSchema().
							AddRequiredProperties(
								ogen.String().
									SetDescription("pubkey ").
									ToProperty("pubkey"),
								ogen.String().
									SetDescription("verified user type").
									ToProperty("kind"),
							).AsArray()).
						ToNamed(bs.StatusCode(http.StatusOK)),
				),
			).
			SetPost(ogen.NewOperation().
				SetSummary(cc.SummaryAddVerifiedUserList).
				SetDescription(cc.DescAddVerifiedUserList).
				SetOperationID(cc.OpAddVerifiedUserList).
				AddTags(cc.TagVerifiedUser).
				SetRequestBody(ogen.NewRequestBody().
					SetJSONContent(ogen.NewSchema().
						AddRequiredProperties(
							ogen.String().
								SetDescription("pubkey").
								ToProperty("pub"),
							ogen.String().
								SetDescription("pubkey").
								ToProperty("kind"),
						).AsArray()),
				).
				AddNamedResponses(ogen.NewResponse().
					SetDescription("ok").
					SetJSONContent(ogen.NewSchema().
						AddRequiredProperties(
							ogen.Bool().
								SetDescription("operation ok").
								ToProperty("ok"),
						),
					).
					ToNamed(bs.StatusCode(http.StatusOK))),
			).
			SetDelete(ogen.NewOperation().
				SetSummary(cc.SummaryRemoveVerifiedUserList).
				SetDescription(cc.DescRemoveVerifiedUserList).
				SetOperationID(cc.OpRemoveVerifiedUserList).
				AddTags(cc.TagVerifiedUser).
				SetRequestBody(ogen.NewRequestBody().
					SetJSONContent(ogen.NewSchema().
						AddRequiredProperties(
							ogen.String().
								SetDescription("pub key").
								ToProperty("pub"),
						).AsArray(),
					)).
				AddNamedResponses(ogen.NewResponse().
					SetDescription("ok").
					SetJSONContent(ogen.NewSchema().
						AddRequiredProperties(
							ogen.Bool().
								SetDescription("operation ok").
								ToProperty("ok"),
						),
					).
					ToNamed(bs.StatusCode(http.StatusOK)))).
			ToNamed(cc.PathVerifiedUsers),
	)
}
