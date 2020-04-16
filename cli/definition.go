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
        //参数项目id  配置中的项目id 用project-id 在config包中定义
        PROJECT_ID    = "project_id"
        X_AUTH_TOKEN  = "x-auth-token"
        AUTHORIZATION = "authorization"
        DATE          = "date"
        CONTENT_TYPE  = "content-type"

        typeStr  = "type"
        REQUIRED = "required"
        inStr    = "in"

        MAX_WAIT_LOOP = 60 /* 5 * 60,  300 seconds, almost 5 minutes */

        RECORD_COUNT   = 50
        MAX_PARAMA_NUM = 100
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
	STRING         ParamType = "string"
	INTEGER        ParamType = "integer"
	BOOLEAN        ParamType = "boolean"
	ARRAY          ParamType = "array"
	ARRAY_STRING   ParamType = "array<string>"
	ARRAY_INTERGER ParamType = "array<integer>"
	ARRAY_OBJECT   ParamType = "array<object>"
	OBJECT         ParamType = "object"
	FILE           ParamType = "file"
)

var OptionsLib = []string{
        config.REGION,
        config.PROJECT_ID,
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
        ParamsLib            = make([]meta.InnerParam, MAX_PARAMA_NUM)
	Definitions          = make(map[string]interface{})
	Parameters           = make(map[string]interface{})
        NormalGlobalService  = []string{CDN_SERVER}
        SpecialGlobalService = []string{IAM_SERVER}
        InnerRequestFlag     = false
)
