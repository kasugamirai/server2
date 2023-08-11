package cc

import "github.com/ogen-go/ogen"

const (
	// tags
	TagVerifiedUser = "vu"

	OpGetVerifiedUserList    = "getVerifiedUserList"
	OpAddVerifiedUserList    = "addVerifiedUser"
	OpRemoveVerifiedUserList = "removeVerifiedUser"

	PathVerifiedUsers = "/verified_users"
)

const (
	SummaryGetVerifiedUserList = ""
	DescGetVerifiedUserList
	SummaryAddVerifiedUserList    = ""
	DescAddVerifiedUserList       = ""
	SummaryRemoveVerifiedUserList = ""
	DescRemoveVerifiedUserList    = ""
)

var (
	PublicOperations = map[string]bool{
		OpGetVerifiedUserList: true,
	}

	TagList = []ogen.Tag{
		{
			Name:        TagVerifiedUser,
			Description: "verified user crud",
		},
	}
)
