package room

import (
	"freefrom.space/nobot/cmd/ogen/bs"
	"freefrom.space/nobot/cmd/ogen/defs/room/cc"
	"github.com/ogen-go/ogen"
	"github.com/samber/lo"
	"net/http"
)

func ChatAPIDefs(s *ogen.Spec) {
	//pubkeyProperty := bs.SetExample(ogen.String(), ogen.ExampleValue(`"f0eab82c761167393a15e0a6194b0f1f278b175ed2ac642d7677e9a7b86773e6"`)).
	//	SetDescription("pubkey in hex string format").
	//	SetMinLength(lo.ToPtr[uint64](64)).
	//	SetMaxLength(lo.ToPtr[uint64](64)).
	//	SetPattern("[0-9a-fA-F]{64}").
	//	ToProperty("pubkey")
	//
	//kindProperty := ogen.String().
	//	SetEnum([]json.RawMessage{
	//		json.RawMessage(`"blue"`),
	//		json.RawMessage(`"purple"`),
	//	}).
	//	SetDescription("pubkey verified type").
	//	ToProperty("kind")

	respSchema := ogen.NewSchema().
		AddRequiredProperties()
	respSchema.AdditionalProperties = &ogen.AdditionalProperties{
		Bool: lo.ToPtr(true),
	}

	s.AddNamedPathItems(
		ogen.NewPathItem().
			SetGet(ogen.NewOperation().
				SetSummary(cc.SummaryGetRoomState).
				SetDescription(cc.DescGetRoomState).
				AddTags(cc.TagRoom).
				SetOperationID(cc.OpGetRoomState).
				AddNamedResponses(
					ogen.NewResponse().
						SetDescription("ok").
						SetJSONContent(respSchema.AsArray()).
						ToNamed(bs.StatusCode(http.StatusOK)),
				),
			).
			ToNamed(cc.PathVerifiedUsers),
	)
}
