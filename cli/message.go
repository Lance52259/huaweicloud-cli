package cli

import (
        "fmt"
        "hwcloudcli/config"
)

var dict = make(map[string]string)

const (
        MSG_CODE_LINK            = "_"
        MSG_UNKNOW_COMMAND_ERROR = "UNKNOW_COMMAND_ERROR"
        //文本编码
        MSG_REGION_OR_PROJECT_TIP    = "REGION_OR_PROJECT_TIP"
        MSG_ASSOCIATION_SERVICE_TIP  = "ASSOCIATION_SERVICE_TIP"
        MSG_OPERATION_INVALID_ERROR  = "OPERATION_INVALID_ERROR"
        MSG_OPERATION_NO_ERROR       = "OPERATION_INVALID_NO_ERROR"
        MSG_OPERATION_HELP_TIP       = "OPERATION_HELP_TIP"
        MSG_SERVICE_GET_FAILED_ERROR = "SERVICE_GET_FAILED_ERROR"
        MSG_APIS_GET_FAILED_ERROR    = "APIS_GET_FAILED_ERROR"
        MSG_SERVICE_NO_ERROR         = "NO_SERVICE_ERROR"
        MSG_SERVICE_INVALID_ERROR    = "INVALID_SERVICE_ERROR"
        MSG_SERVICE_NO_API_ERROR     = "SERVICE_NO_API_ERROR"
        //参数
        MSG_PARAM_FORMAT_ERROR              = "PARAM_FORMAT_ERROR"
        MSG_PARAM_INVALID_POSITION_ERROR    = "PARAM_INVALID_POSITION_ERROR"
        MSG_PARAM_INVALID_ERROR             = "PARAM_INVALID_ERROR"
        MSG_PARAM_INVALID_VALUE_ERROR       = "PARAM_INVALID_VALUE_ERROR"
        MSG_PARAM_UNSUPPORT_REGION_ERROR    = "PARAM_UNSUPPORT_REGION_ERROR"
        MSG_ONLINE_HELP_TIP                 = "ONLINE_HELP_TIP"
        MSG_PARAM_UNKNOW_TYPE_ERROR         = "PARAM_UNKNOW_TYPE_ERROR"
        MSG_PARAM_UNSUPPORT_TYPE_ERROR      = "PARAM_UNSUPPORT_TYPE_ERROR"
        MSG_PARAM_JSON_PARSE_FAILED_ERROR   = "PARAM_JSON_PARSE_FAILED_ERROR"
        MSG_PARAM_JSON_GETPATH_FAILED_ERROR = "PARAM_JSON_GETPATH_FAILED_ERROR"
        MSG_PARAM_REQUIRED_MISSING_ERROR    = "PARAM_REQUIRED_MISSING_ERROR"
        MSG_PARAM_MISMATCH_ERROR            = "PARAM_MISMATCH_ERROR"
        MSG_PARAM_INVALID_LENGTH_ERROR      = "PARAM_INVALID_LENGTH_ERROR"
        MSG_PARAM_INVALID_INTEGER_ERROR     = "PARAM_INVALID_INTEGER_ERROR"
        MSG_PARAM_OUTOFRANGE_ERROR          = "PARAM_OUTOFRANGE_ERROR"
        MSG_PARAM_ARRAY_INDEX_INVALID_ERROR = "PARAM_ARRAY_INDEX_INVALID_ERROR"
        MSG_PARAM_ARRAY_INDEX_0_ERROR       = "PARAM_ARRAY_INDEX_0_ERROR"
        MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR  = "PARAM_ARRAY_NOCONTINUOUS_ERROR"
        MSG_PARAM_DUPLICATE_ERROR           = "PARAM_DUPLICATE_ERROR"
        MSG_PARAM_OBJECT_FORMAT_TIP         = "PARAM_OBJECT_FORMAT_TIP"
        MSG_GETOBJ_BY_META_FAILED_ERROR     = "GETOBJ_BY_META_FAILED_ERROR"

        MSG_INPUT_VALID_REGION_TIP       = "INPUT_VALID_REGION"
        MSG_PARAM_ITEMS_OUTOFRANGE_ERROR = "PARAM_ITEMS_OUTOFRANGE_ERROR"
        MSG_META_BODY_PARSE_FAILED_ERROR = "META_BODY_PARSE_FAILED_ERROR"
        MSG_META_PARAM_NOT_ARRAY_ERROR   = "META_PARAM_NOT_ARRAY_ERROR"
        MSG_META_CONSTRUCT_ERROR         = "ETA_CONSTRUCT_ERROR"
        MSG_ENDPOINT_FAILED_ERROR        = "ENDPOINT_FAILED_ERROR"
        MSG_ENDPOINT_REMOTE_FAILED_ERROR = "ENDPOINT_REMOTE_FAILED_ERROR"

        MSG_READ_RESPONSE_FAILED              = "READ_RESPONSE_FAILED"
        MSG_APIINFO_RESPONSE_BODY_EMPTY_ERROR = "APIINFO_RESPONSE_BODY_EMPTY_ERROR"
        MSG_RESPONSE_PARSE_FAILED_ERROR       = "RESPONSE_PARSE_FAILED_ERROR"
        MSG_PARSE_RESPONSE_FAILED             = "PARSE_RESPONSE_FAILED"
        MSG_SAVE_FILE_FAILED                  = "SAVE_FILE_FAILED"

        MSG_SET_CONFIGURE_SUCCESS      = "SET_CONFIGURE_SUCCESS"
        MSG_WAIT_TIMEOUT_ERROR         = "WAIT_TIMEOUT_ERROR"
        MSG_PROFILE_FORBID_ERROR       = "PROFILE_FORBID_ERROR"
        MSG_PROFILE_USAGE_TIP          = "PROFILE_USAGE_TIP"
        MSG_OUTPUT_USAGE_TIP           = "OUTPUT_USAGE_TIP"
        MSG_MODE_USAGE_TIP             = "MODE_USAGE_TIP"
        MSG_DEBUG_USAGE_TIP            = "DEBUG_USAGE_TIP"
        MSG_REGION_USAGE_TIP           = "REGION_USAGE_TIP"
        MSG_PROJECTID_USAGE_TIP        = "PROJECTID_USAGE_TIP"
        MSG_JSONINPUT_USAGE_TIP        = "JSONINPUT_USAGE_TIP"
        MSG_HELP_USAGE_TIP             = "HELP_USAGE_TIP"
        MSG_ASSOCIATION_OPERATIONS_TIP = "ASSOCIATION_OPERATIONS_TIP"

        MSG_AUTH_FAILED_ERROR           = "AUTH_FAILED_ERROR"
        MSG_OUTPUT_UNKNOW_ERROR         = "OUTPUT_UNKNOW_ERROR"
        MSG_HISTORY_USAGE_TIP           = "HISTORY_USAGE_TIP"
        MSG_UPDATE_REQUEST_FAILED_ERROR = "UPDATE_REQUEST_FAILED_ERROR"
        MSG_UPDATE_USAGE_TIP            = "UPDATE_USAGE_TIP"
        MSG_UPDATE_FAILED_ERROR         = "UPDATE_FAILED_ERROR"
        MSG_UPDATE_SUCCESS              = "UPDATE_SUCCESS"
        MSG_UPDATE_STATEMENT            = "UPDATE_STATEMENT"
        MSG_UPDATE_USER_DISAGREE        = "UPDATE_USER_DISAGREE"
)

func init() {
        dict[MSG_REGION_OR_PROJECT_TIP+MSG_CODE_LINK+config.LANG_CN] = "若之前在配置里添加过%s，调用时可以不输入，也可以输入特定的%s；若未在配置中添加过，调用时必须输入"
        dict[MSG_REGION_OR_PROJECT_TIP+MSG_CODE_LINK+config.LANG_EN] = "Enter a %s if you have not added it during configuration. Otherwise, you can choose not to define the parameter or to specify a specific %s."
        dict[MSG_ASSOCIATION_SERVICE_TIP+MSG_CODE_LINK+config.LANG_CN] = "您可能是需要如下操作:"
        dict[MSG_ASSOCIATION_SERVICE_TIP+MSG_CODE_LINK+config.LANG_EN] = "You may be looking for one of the following APIs:"
        dict[MSG_OPERATION_INVALID_ERROR+MSG_CODE_LINK+config.LANG_CN] = "不支持的operation:%s"
        dict[MSG_OPERATION_INVALID_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Unsupported operation:%s"
        dict[MSG_OPERATION_HELP_TIP+MSG_CODE_LINK+config.LANG_CN] = "运行 hcloud %s <operation> --help 获取更多的关于operation的使用帮助"
        dict[MSG_OPERATION_HELP_TIP+MSG_CODE_LINK+config.LANG_EN] = "Run hcloud %s <operation> --help to obtain the detailed operation guide."
        dict[MSG_SERVICE_GET_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "获取服务列表失败"
        dict[MSG_SERVICE_GET_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Failed to obtain the service list."
        dict[MSG_APIS_GET_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "获取API列表失败"
        dict[MSG_APIS_GET_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Failed to obtain the API list."
        dict[MSG_ONLINE_HELP_TIP+MSG_CODE_LINK+config.LANG_CN] = "访问%s获取更多信息"
        dict[MSG_ONLINE_HELP_TIP+MSG_CODE_LINK+config.LANG_EN] = "For more help information, see %s."
        dict[MSG_PARAM_INVALID_POSITION_ERROR+MSG_CODE_LINK+config.LANG_CN] = "参数[%s]的位置[%s]不正确"
        dict[MSG_PARAM_INVALID_POSITION_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Incorrect position[%s] of the parameter [%s]."

        dict[MSG_PARAM_INVALID_ERROR+MSG_CODE_LINK+config.LANG_CN] = "不正确的参数:%s"
        dict[MSG_PARAM_INVALID_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Invalid parameter:%s"
        dict[MSG_PARAM_UNSUPPORT_REGION_ERROR+MSG_CODE_LINK+config.LANG_CN] = "服务:%s不支持region:%s"
        dict[MSG_PARAM_UNSUPPORT_REGION_ERROR+MSG_CODE_LINK+config.LANG_EN] = "The %s service is not supported in %s."

        dict[MSG_INPUT_VALID_REGION_TIP+MSG_CODE_LINK+config.LANG_CN] = "请输入正确的region"
        dict[MSG_INPUT_VALID_REGION_TIP+MSG_CODE_LINK+config.LANG_EN] = "Enter a valid region."

        dict[MSG_PARAM_UNKNOW_TYPE_ERROR+MSG_CODE_LINK+config.LANG_CN] = "不支持参数:%s值对应的类型"
        dict[MSG_PARAM_UNKNOW_TYPE_ERROR+MSG_CODE_LINK+config.LANG_EN] = "The type of the parameter %s is not supported."
        dict[MSG_PARAM_JSON_PARSE_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "解析JSON文件参数失败"
        dict[MSG_PARAM_JSON_PARSE_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Failed to parse the JSON file."
        dict[MSG_META_BODY_PARSE_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "解析元数据文件body失败"
        dict[MSG_META_BODY_PARSE_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Failed to parse the metadata file body."

        dict[MSG_ENDPOINT_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "获取endpoint失败"
        dict[MSG_ENDPOINT_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Failed to obtain the endpoint."

        dict[MSG_ENDPOINT_REMOTE_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "获取endpoint失败，尝试使用本地endpoint缓存"
        dict[MSG_ENDPOINT_REMOTE_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Failed to obtain the endpoint. Use a local endpoint for caching."

        dict[MSG_PARAM_FORMAT_ERROR+MSG_CODE_LINK+config.LANG_CN] = "参数:%s的格式错误，正确格式为：--param=value"
        dict[MSG_PARAM_FORMAT_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Incorrect format of the parameter %s. The correct format is: --param=value"
        dict[MSG_SERVICE_NO_ERROR+MSG_CODE_LINK+config.LANG_CN] = "请输入service"
        dict[MSG_SERVICE_NO_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Enter a service."

        dict[MSG_SERVICE_INVALID_ERROR+MSG_CODE_LINK+config.LANG_CN] = "不正确的服务:%s"
        dict[MSG_SERVICE_INVALID_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Invalid service:%s"

        dict[MSG_OPERATION_NO_ERROR+MSG_CODE_LINK+config.LANG_CN] = "请输入operation"
        dict[MSG_OPERATION_NO_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Enter a operation."

        dict[MSG_READ_RESPONSE_FAILED+MSG_CODE_LINK+config.LANG_CN] = "Response数据读取失败"
        dict[MSG_READ_RESPONSE_FAILED+MSG_CODE_LINK+config.LANG_EN] = "Failed to read the response data."
        dict[MSG_PARSE_RESPONSE_FAILED+MSG_CODE_LINK+config.LANG_CN] = "Response数据解析失败"
        dict[MSG_PARSE_RESPONSE_FAILED+MSG_CODE_LINK+config.LANG_EN] = "Failed to parse the response data."

        dict[MSG_SAVE_FILE_FAILED+MSG_CODE_LINK+config.LANG_CN] = "保存文件失败"
        dict[MSG_SAVE_FILE_FAILED+MSG_CODE_LINK+config.LANG_EN] = "Failed to save the file."
        dict[MSG_SET_CONFIGURE_SUCCESS+MSG_CODE_LINK+config.LANG_CN] = "设置配置成功"
        dict[MSG_SET_CONFIGURE_SUCCESS+MSG_CODE_LINK+config.LANG_EN] = "Profile set successfully."

        dict[MSG_UNKNOW_COMMAND_ERROR+MSG_CODE_LINK+config.LANG_CN] = "不支持的命令:%s"
        dict[MSG_UNKNOW_COMMAND_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Unsupported comand: %s"
        dict[MSG_PARAM_REQUIRED_MISSING_ERROR+MSG_CODE_LINK+config.LANG_CN] = "缺少必填参数:%s"
        dict[MSG_PARAM_REQUIRED_MISSING_ERROR+MSG_CODE_LINK+config.LANG_EN] = "The mandatory parameter is missing: %s"
        dict[MSG_PARAM_MISMATCH_ERROR+MSG_CODE_LINK+config.LANG_CN] = "参数格式不一致，实际输入:%s,期待:%s"
        dict[MSG_PARAM_MISMATCH_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Incorrect parameter format. Actual: %s. Expected: %s."
        dict[MSG_PARAM_JSON_GETPATH_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "获取JSON文件目录失败"
        dict[MSG_PARAM_JSON_GETPATH_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Failed to obtain the JSON file directory."

        dict[MSG_PARAM_INVALID_LENGTH_ERROR+MSG_CODE_LINK+config.LANG_CN] = "参数:%s的长度不正确，minLength=%s,maxLength=%s"
        dict[MSG_PARAM_INVALID_LENGTH_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Invalid length of the parameter %s. Length allowed: %s - %s"

        dict[MSG_PARAM_INVALID_INTEGER_ERROR+MSG_CODE_LINK+config.LANG_CN] = "Integer参数:%s的值:%s不正确"
        dict[MSG_PARAM_INVALID_INTEGER_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Invalid value of the parameter %s. The value %s is not an integer."

        dict[MSG_PARAM_OUTOFRANGE_ERROR+MSG_CODE_LINK+config.LANG_CN] = "参数:%s的值:%s超出限制，min=%s,max=%s"
        dict[MSG_PARAM_OUTOFRANGE_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Invalid value of the parameter %s. The value %s is not within the allowed range (%s - %s)."

        dict[MSG_PARAM_ITEMS_OUTOFRANGE_ERROR+MSG_CODE_LINK+config.LANG_CN] = "数组类型参数:%s元素个数超出限制，min=%s,max=%s"
        dict[MSG_PARAM_ITEMS_OUTOFRANGE_ERROR+MSG_CODE_LINK+config.LANG_EN] = "The number of values for the array parameter %s is not within the allowed range (%s - %s)."

        dict[MSG_PARAM_INVALID_VALUE_ERROR+MSG_CODE_LINK+config.LANG_CN] = "错误的参数值:key=%s,value=%s,type=%s"
        dict[MSG_PARAM_INVALID_VALUE_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Incorrect value of the parameter: key=%s,value=%s,type=%s"

        dict[MSG_PARAM_UNSUPPORT_TYPE_ERROR+MSG_CODE_LINK+config.LANG_CN] = "不支持的参数类型:key=%s,type=%s"
        dict[MSG_PARAM_UNSUPPORT_TYPE_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Unsupported type of the parameter:key=%s,type=%s"

        dict[MSG_PARAM_ARRAY_INDEX_INVALID_ERROR+MSG_CODE_LINK+config.LANG_CN] = "数组参数:%s下标为无效数字"
        dict[MSG_PARAM_ARRAY_INDEX_INVALID_ERROR+MSG_CODE_LINK+config.LANG_EN] = "The index of the array parameter %s is an invalid number."

        dict[MSG_PARAM_ARRAY_INDEX_0_ERROR+MSG_CODE_LINK+config.LANG_CN] = "数组参数:%s下标不能为0"
        dict[MSG_PARAM_ARRAY_INDEX_0_ERROR+MSG_CODE_LINK+config.LANG_EN] = "The index of the array parameter %s cannot be 0."

        dict[MSG_META_PARAM_NOT_ARRAY_ERROR+MSG_CODE_LINK+config.LANG_CN] = "body中%s不是数组"
        dict[MSG_META_PARAM_NOT_ARRAY_ERROR+MSG_CODE_LINK+config.LANG_EN] = "The %s in the body is not an array."

        dict[MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR+MSG_CODE_LINK+config.LANG_CN] = "数组参数%s下标必须是连续的"
        dict[MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR+MSG_CODE_LINK+config.LANG_EN] = "The index of the array parameter %s bust be continuous"
        dict[MSG_GETOBJ_BY_META_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "通过元数据文件body获取对象%s失败"
        dict[MSG_GETOBJ_BY_META_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Failed to get object %s by the metadata file body"

        dict[MSG_WAIT_TIMEOUT_ERROR+MSG_CODE_LINK+config.LANG_CN] = "等待命令:%s完成超时"
        dict[MSG_WAIT_TIMEOUT_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Waiting for the command:%s completion timed out."
        dict[MSG_PARAM_DUPLICATE_ERROR+MSG_CODE_LINK+config.LANG_CN] = "重复的参数:%s"
        dict[MSG_PARAM_DUPLICATE_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Duplicate parameter: %s"

        dict[MSG_PROFILE_FORBID_ERROR+MSG_CODE_LINK+config.LANG_CN] = "当输入access-key和secret-key的时候，选项--profile不能使用"
        dict[MSG_PROFILE_FORBID_ERROR+MSG_CODE_LINK+config.LANG_EN] = "The --profile option cannot be used when access-key and secret-key is entered."
        dict[MSG_PROFILE_USAGE_TIP+MSG_CODE_LINK+config.LANG_CN] = "指定profile"
        dict[MSG_PROFILE_USAGE_TIP+MSG_CODE_LINK+config.LANG_EN] = "Specifies a profile."
        dict[MSG_OUTPUT_USAGE_TIP+MSG_CODE_LINK+config.LANG_CN] = "使用特定的输出格式，JSON或者table"
        dict[MSG_OUTPUT_USAGE_TIP+MSG_CODE_LINK+config.LANG_EN] = "Specifies the output format, JSON or table."
        dict[MSG_MODE_USAGE_TIP+MSG_CODE_LINK+config.LANG_CN] = "指定鉴权模式，AK/SK或者Token"
        dict[MSG_MODE_USAGE_TIP+MSG_CODE_LINK+config.LANG_EN] = "Specifies the authentication mode, AK/SK or Token."
        dict[MSG_DEBUG_USAGE_TIP+MSG_CODE_LINK+config.LANG_CN] = "开启调试模式，打印调试信息"
        dict[MSG_DEBUG_USAGE_TIP+MSG_CODE_LINK+config.LANG_EN] = "Enables debugging and prints debugging information."
        dict[MSG_REGION_USAGE_TIP+MSG_CODE_LINK+config.LANG_CN] = "指定区域"
        dict[MSG_REGION_USAGE_TIP+MSG_CODE_LINK+config.LANG_EN] = "Specifies a region."
        dict[MSG_PROJECTID_USAGE_TIP+MSG_CODE_LINK+config.LANG_CN] = "指定项目ID"
        dict[MSG_PROJECTID_USAGE_TIP+MSG_CODE_LINK+config.LANG_EN] = "Specifies a project ID."
        dict[MSG_JSONINPUT_USAGE_TIP+MSG_CODE_LINK+config.LANG_CN] = "指定JSON文件的方式设置参数"
        dict[MSG_JSONINPUT_USAGE_TIP+MSG_CODE_LINK+config.LANG_EN] = "Sets parameters by specifying a JSON file."
        dict[MSG_HELP_USAGE_TIP+MSG_CODE_LINK+config.LANG_CN] = "打印帮助信息"
        dict[MSG_HELP_USAGE_TIP+MSG_CODE_LINK+config.LANG_EN] = "Shows help information."

        dict[MSG_PARAM_OBJECT_FORMAT_TIP+MSG_CODE_LINK+config.LANG_CN] = "格式为--key1=value1 --key2=value2 ..."
        dict[MSG_PARAM_OBJECT_FORMAT_TIP+MSG_CODE_LINK+config.LANG_EN] = "The correct format is:--key1=value1 --key2=value2 ...."
        dict[MSG_ASSOCIATION_OPERATIONS_TIP+MSG_CODE_LINK+config.LANG_CN] = "你可能是需要如下操作:"
        dict[MSG_ASSOCIATION_OPERATIONS_TIP+MSG_CODE_LINK+config.LANG_EN] = "You may be looking for one of the following APIs:"
        dict[MSG_AUTH_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "鉴权失败"
        dict[MSG_AUTH_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Authentication failed."
        dict[MSG_OUTPUT_UNKNOW_ERROR+MSG_CODE_LINK+config.LANG_CN] = "未知错误，原始信息将展示给您"
        dict[MSG_OUTPUT_UNKNOW_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Unknown error. The raw information will be displayed."

        dict[MSG_APIINFO_RESPONSE_BODY_EMPTY_ERROR+MSG_CODE_LINK+config.LANG_CN] = "API详情响应body为空"
        dict[MSG_APIINFO_RESPONSE_BODY_EMPTY_ERROR+MSG_CODE_LINK+config.LANG_EN] = "The response body is empty."
        dict[MSG_RESPONSE_PARSE_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "解析%s失败"
        dict[MSG_RESPONSE_PARSE_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Failed to parse %s."
        dict[MSG_SERVICE_NO_API_ERROR+MSG_CODE_LINK+config.LANG_CN] = "接口数为0"
        dict[MSG_SERVICE_NO_API_ERROR+MSG_CODE_LINK+config.LANG_EN] = "The count of api is 0."

        dict[MSG_META_CONSTRUCT_ERROR+MSG_CODE_LINK+config.LANG_CN] = "构造元数据失败"
        dict[MSG_META_CONSTRUCT_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Failed to generate the metadata."
        dict[MSG_HISTORY_USAGE_TIP+MSG_CODE_LINK+config.LANG_CN] = "展示最近执行的50条命令"
        dict[MSG_HISTORY_USAGE_TIP+MSG_CODE_LINK+config.LANG_EN] = "Shows the latest 50 commands."

        dict[MSG_UPDATE_REQUEST_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "发送升级请求失败"
        dict[MSG_UPDATE_REQUEST_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Failed to send the upgrade request."
        dict[MSG_UPDATE_USAGE_TIP+MSG_CODE_LINK+config.LANG_CN] = "将CLI工具升级到最新版本"
        dict[MSG_UPDATE_USAGE_TIP+MSG_CODE_LINK+config.LANG_EN] = "Upgrade the CLI tool to the latest version."
        dict[MSG_UPDATE_FAILED_ERROR+MSG_CODE_LINK+config.LANG_CN] = "升级失败"
        dict[MSG_UPDATE_FAILED_ERROR+MSG_CODE_LINK+config.LANG_EN] = "Upgrade failed."
        dict[MSG_UPDATE_SUCCESS+MSG_CODE_LINK+config.LANG_CN] = "升级成功"
        dict[MSG_UPDATE_SUCCESS+MSG_CODE_LINK+config.LANG_EN] = "Upgrade successful."
        dict[MSG_UPDATE_STATEMENT+MSG_CODE_LINK+config.LANG_CN] = "CLI工具将升级到最新版本，请您确认是否继续(Y/N)"
        dict[MSG_UPDATE_STATEMENT+MSG_CODE_LINK+config.LANG_EN] = "The CLI tool will be upgraded to the latest version. Are you sure you want to continue? (Y/N)."
        dict[MSG_UPDATE_USER_DISAGREE+MSG_CODE_LINK+config.LANG_CN] = "升级取消"
        dict[MSG_UPDATE_USER_DISAGREE+MSG_CODE_LINK+config.LANG_EN] = "You have canceled the upgrade."

}
func GetMessage1(msgCode string, str string) (message string) {
        message = dict[msgCode+MSG_CODE_LINK+config.Language]
        message = fmt.Sprintf(message, str)
        return
}

func GetMessage(msgCode string) (message string) {
        message = dict[msgCode+MSG_CODE_LINK+config.Language]
        return
}

func GetMessage2(msgCode string, str1, str2 string) (message string) {
        message = dict[msgCode+MSG_CODE_LINK+config.Language]
        message = fmt.Sprintf(message, str1, str2)
        return
}

func GetMessage3(msgCode string, str1, str2, str3 string) (message string) {
        message = dict[msgCode+MSG_CODE_LINK+config.Language]
        message = fmt.Sprintf(message, str1, str2, str3)
        return
}

func GetMessage4(msgCode string, str1, str2, str3, str4 string) (message string) {
        message = dict[msgCode+MSG_CODE_LINK+config.Language]
        message = fmt.Sprintf(message, str1, str2, str3, str4)
        return
}
