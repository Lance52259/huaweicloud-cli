package cli

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
)

const (
	OBS_SERVER   = "obs"
	IAM_SERVER   = "iam"
	CDN_SERVER   = "cdn"
	REGION_ODINL = "br-iaas-odin1"
	CN_NORTH_SIX = "cn-north-6"

	PROJECT_ID    = "project_id"
	X_AUTH_TOKEN  = "x-auth-token"
	AUTHORIZATION = "authorization"
	DATE          = "date"
	CONTENT_TYPE  = "content-type"

	typeStr     = "type"
	arrayStr    = "array"
	requiredStr = "required"
	inStr       = "in"

	MAX_WAIT_LOOP = 60 /* 5 * 60,  300 seconds, almost 5 minutes */
)

type CmdType string

const (
	SYSTEM  CmdType = "SYSTEM"
	SERVICE CmdType = "SERVICE"
)

type ParamPosition string

const (
	PATH      ParamPosition = "path"
	QUERY     ParamPosition = "query"
	BODY      ParamPosition = "body"
	HEADER    ParamPosition = "header"
	OPTION    ParamPosition = "option"
	FORM_DATA ParamPosition = "formData"
	OTHER     ParamPosition = "OTHER"
)

type ParamType string

const (
	STRING  ParamType = "string"
	INTEGER ParamType = "integer"
	BOOLEAN ParamType = "boolean"
	ARRAY   ParamType = "array"
	OBJECT  ParamType = "object"
	FILE    ParamType = "file"
)

type ParamMap struct {
	name map[string]interface{}
}

var OptionsLib = []string{
	config.REGION,
	config.PROJECT,
	config.DEBUG,
	config.OUTPUT,
	config.PROFILE,
	config.HELP,
	config.MODE,
	config.JSON_INPUT,
}

var UserAuthentication = []string{
	USERNAME,
	PASSWORD,
	DOMAIN_NAME,
}

var (
	ParamsLib            = make([]meta.InnerParam, 100)
	NormalGlobalService  = []string{CDN_SERVER}
	SpecialGlobalService = []string{IAM_SERVER}
)
