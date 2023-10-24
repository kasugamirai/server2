package vp

import (
	"encoding/json"
	"freefrom.space/nobot/cmd/ogen/bs"
	"freefrom.space/nobot/cmd/ogen/defs/vp/cc"
	"github.com/ogen-go/ogen"
	"github.com/samber/lo"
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
	pubkeyProperty := bs.SetExample(ogen.String(), ogen.ExampleValue(`"f0eab82c761167393a15e0a6194b0f1f278b175ed2ac642d7677e9a7b86773e6"`)).
		SetDescription("pubkey in hex string format").
		SetMinLength(lo.ToPtr[uint64](64)).
		SetMaxLength(lo.ToPtr[uint64](64)).
		SetPattern("[0-9a-fA-F]{64}").
		ToProperty("pubkey")

	kindProperty := ogen.String().
		SetEnum([]json.RawMessage{
			json.RawMessage(`"blue"`),
			json.RawMessage(`"purple"`),
		}).
		SetDescription("pubkey verified type").
		ToProperty("kind")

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
								pubkeyProperty,
								kindProperty,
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
							pubkeyProperty,
							kindProperty,
							ogen.String().
								SetDescription("additional notes").
								ToProperty("desc"),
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
							pubkeyProperty,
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

func AppVersionDefs(s *ogen.Spec) {
	s.AddNamedPathItems(
		ogen.NewPathItem().
			SetGet(ogen.NewOperation().
				SetSummary("Get Latest App Versions").
				SetDescription("Fetches the latest versions of the app for Android and iOS").
				AddTags("App").
				SetOperationID("GetLatestAppVersions").
				AddNamedResponses(
					ogen.NewResponse().
						SetDescription("ok").
						SetJSONContent(ogen.NewSchema().
							AddRequiredProperties(
								ogen.String().
									SetDescription("latest android app version").
									ToProperty("android_version"),
								ogen.String().
									SetDescription("latest ios app version").
									ToProperty("ios_version"),
							)).
						ToNamed(bs.StatusCode(http.StatusOK)),
				)).
			SetPost(ogen.NewOperation().
				SetSummary("Update App Versions").
				SetDescription("Updates the latest versions of the app for Android and iOS in the database").
				AddTags("App").
				SetOperationID("UpdateAppVersions").
				SetRequestBody(ogen.NewRequestBody().
					SetJSONContent(ogen.NewSchema().
						AddRequiredProperties(
							ogen.String().
								SetDescription("android app version").
								ToProperty("android_version"),
							ogen.String().
								SetDescription("ios app version").
								ToProperty("ios_version"),
						)).SetDescription("New app versions data")).
				AddNamedResponses(
					ogen.NewResponse().
						SetDescription("Version numbers updated successfully").
						SetJSONContent(ogen.NewSchema().
							AddRequiredProperties(
								ogen.Bool().
									SetDescription("operation ok").
									ToProperty("ok"),
							)).
						ToNamed(bs.StatusCode(http.StatusOK)),
				)).
			ToNamed("/app/versions"),
	)
}
