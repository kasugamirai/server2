package cc

import "github.com/ogen-go/ogen"

const (
	TagVerifiedUser = "verified user"
	TagVerifiedInfo = "verified info"

	OpGetVerifiedUserList    = "getVerifiedUserList"
	OpAddVerifiedUserList    = "addVerifiedUser"
	OpRemoveVerifiedUserList = "removeVerifiedUser"

	OpGetVerifiedInfoList    = "getVerifiedInfoList"
	OpAddVerifiedInfoList    = "addVerifiedInfo"
	OpRemoveVerifiedInfoList = "removeVerifiedInfo"

	PathVerifiedUsers = "/verified_users"
	PathVerifiedInfo  = "/verified_info"
)

const (
	SummaryGetVerifiedUserList    = ""
	DescGetVerifiedUserList       = ""
	SummaryAddVerifiedUserList    = ""
	DescAddVerifiedUserList       = ""
	SummaryRemoveVerifiedUserList = ""
	DescRemoveVerifiedUserList    = ""

	SummaryGetVerifiedInfoList    = ""
	DescGetVerifiedInfoList       = ""
	SummaryAddVerifiedInfoList    = ""
	DescAddVerifiedInfoList       = ""
	SummaryRemoveVerifiedInfoList = ""
	DescRemoveVerifiedInfoList    = ""
)

var (
	PublicOperations = map[string]bool{
		OpGetVerifiedUserList:  true,
		"GetLatestAppVersions": true,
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
