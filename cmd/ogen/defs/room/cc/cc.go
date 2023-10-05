package cc

import "github.com/ogen-go/ogen"

const (
	TagVerifiedUser = "verified user"
	TagVerifiedInfo = "verified info"

	OpGetVerifiedUserList = "getVerifiedUserList"
	PathVerifiedUsers     = "/verified_users"
)

const (
	SummaryGetVerifiedUserList = ""
	DescGetVerifiedUserList    = ""
)

var (
	PublicOperations = map[string]bool{
		OpGetVerifiedUserList: false,
	}

	TagList = []ogen.Tag{
		{
			Name:        TagVerifiedUser,
			Description: "verified user crud",
		},
		{
			Name:        TagVerifiedInfo,
			Description: "verified user type",
		},
	}
)
