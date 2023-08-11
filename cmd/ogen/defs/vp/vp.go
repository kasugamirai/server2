package vp

import (
	"freefrom.space/nobot/cmd/ogen/bs"
	"freefrom.space/nobot/cmd/ogen/defs/vp/cc"
	"github.com/ogen-go/ogen"
	"net/http"
)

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
								ogen.NewSchema().
									AddRequiredProperties(
										ogen.Int64().
											SetDescription("pubkey").
											ToProperty("pub"),
										ogen.String().
											SetDescription("verified user type").
											ToProperty("kind"),
									).
									AsArray().
									ToProperty("user_list"),
							)).
						ToNamed(bs.StatusCode(http.StatusOK)),
				),
			).
			SetPost(ogen.NewOperation().
				SetSummary(cc.SummaryAddVerifiedUserList).
				SetDescription(cc.DescAddVerifiedUserList).
				SetOperationID(cc.OpAddVerifiedUserList).
				AddTags(cc.TagVerifiedUser).
				AddNamedResponses(ogen.NewResponse().
					SetDescription("ok").
					SetJSONContent(ogen.NewSchema()).
					ToNamed(bs.StatusCode(http.StatusOK))),
			).
			SetDelete(ogen.NewOperation().
				SetSummary(cc.SummaryRemoveVerifiedUserList).
				SetDescription(cc.DescRemoveVerifiedUserList).
				SetOperationID(cc.OpRemoveVerifiedUserList).
				AddTags(cc.TagVerifiedUser).
				AddNamedResponses(ogen.NewResponse().
					SetDescription("ok").
					SetJSONContent(ogen.NewSchema()).
					ToNamed(bs.StatusCode(http.StatusOK)))).
			ToNamed(cc.PathVerifiedUsers),
	)
}
