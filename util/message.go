package util

import (
        "fmt"
)

var dict = make(map[string]string)

const (
        MSG_CODE_LINK            = "_"
        MSG_UNKNOW_COMMAND_ERROR = "UNKNOW_COMMAND_ERROR"
        //文本编码
        MSG_REGION_OR_PROJECT_TIP    = "REGION_OR_PROJECT_TIP"
        MSG_OPERATION_INVALID_ERROR  = "OPERATION_INVALID_ERROR"
        MSG_OPERATION_NO_ERROR       = "OPERATION_INVALID_NO_ERROR"
        MSG_OPERATION_HELP_TIP       = "OPERATION_HELP_TIP"
        MSG_SERVICE_GET_FAILED_ERROR = "SERVICE_GET_FAILED_ERROR"
        MSG_APIS_GET_FAILED_ERROR    = "APIS_GET_FAILED_ERROR"
        MSG_SERVICE_NO_ERROR         = "NO_SERVICE_ERROR"
        MSG_SERVICE_INVALID_ERROR    = "INVALID_SERVICE_ERROR"
        MSG_SERVICE_NO_API_ERROR     = "SERVICE_NO_API_ERROR"
        //参数
        MSG_PARAM_NO_ERROR                  = "PARAM_NO_ERROR"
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
        MSG_VERSION_USAGE_TIP          = "VERSION_USAGE_TIP"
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

        MSG_CONFIG_SET_SUCCESS                  = "CONFIG_SET_SUCCESS"
        MSG_CONFIG_PROFILE_NOTEXIST_ERROR       = "CONFIG_PROFILE_NOTEXIST_ERROR"
        MSG_CONFIG_CONFIGURATION_LOAD_ERROR     = "CONFIG_CONFIGURATION_LOAD_ERROR"
        MSG_CONFIG_PROFILE_UNKNOW_ERROR         = "CONFIG_PROFILE_UNKNOW_ERROR"
        MSG_CONFIG_CURRENT_PROFILE_NOSET_ERROR  = "CONFIG_CURRENT_PROFILE_NOSET_ERROR"
        MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR = "CONFIG_CONFIGURATION_NOTEXIST_ERROR"
        MSG_CONFIG_TOKEN_DISABLED_ERROR         = "CONFIG_TOKEN_DISABLED_ERROR"
        MSG_CONFIG_AKSK_MUST_ERROR              = "CONFIG_AKSK_MUST_ERROR"
        MSG_CONFIG_AKSK_DISABLED_ERROR          = "CONFIG_AKSK_DISABLED_ERROR"
        MSG_CONFIG_TOKEN_MUST_ERROR             = "CONFIG_TOKEN_MUST_ERROR"
        MSG_CONFIG_MODE_UNSUPPORT_ERROR         = "CONFIG_MODE_UNSUPPORT_ERROR"
        MSG_CONFIG_INIT_SUCCESS                 = "CONFIG_INIT_SUCCESS"
        MSG_CONFIG_AKSKORTOKEN_MUST_ERROR       = "CONFIG_AKSKORTOKEN_MUST_ERROR"
        MSG_CONFIG_AKSK_VERIFY_FAILED_ERROR     = "CONFIG_AKSK_VERIFY_FAILED_ERROR"
        MSG_CONFIG_NOCHANGE_TIP                 = "CONFIG_NOCHANGE_TIP"
        MSG_CONFIG_AKSK_NOTOGETHER_ERROR        = "CONFIG_AKSK_NOTOGETHER_ERROR"
        MSG_CONFIG_LANGUAGE_UNSUPPORT_ERROR     = "CONFIG_LANGUAGE_UNSUPPORT_ERROR"
        MSG_CONFIG_PROFILE_DELETE_SUCCESS       = "CONFIG_PROFILE_DELETE_SUCCESS"
        MSG_CONFIG_PROFILE_DELETE_ERROR         = "CONFIG_PROFILE_DELETE_ERROR"
        MSG_CONFIG_INIT_USAGE_TIP               = "CONFIG_INIT_USAGE_TIP"
        MSG_CONFIG_SET_USAGE_TIP                = "CONFIG_SET_USAGE_TIP"
        MSG_CONFIG_LIST_USAGE_TIP               = "CONFIG_LIST_USAGE_TIP"
        MSG_CONFIG_SHOW_USAGE_TIP               = "CONFIG_SHOW_USAGE_TIP"
        MSG_CONFIG_DELETE_USAGE_TIP             = "CONFIG_DELETE_USAGE_TIP"
        MSG_CONFIG_HELP_TIP                     = "CONFIG_HELP_TIP"
        MSG_CONFIG_PROFILE_INVALID_ERROR        = "CONFIG_PROFILE_INVALID_ERROR"
        MSG_CONFIG_PARAM_EMPTY_ERROR            = "CONFIG_PARAM_EMPTY_ERROR"

        MSG_CACHE_READ_FAILED_ERROR  = "CACHE_READ_FAILED_ERROR"
        MSG_CACHE_LOAD_FAILED_ERROR  = "CACHE_LOAD_FAILED_ERROR"
        MSG_CACHE_UNKNOW_TYPE_ERROR  = "CACHE_UNKNOW_TYPE_ERROR"
        MSG_CACHE_NOLOAD_ERROR       = "CACHE_NOLOAD_ERROR"
        MSG_CACHE_UPDATETIME_ERROR   = "CACHE_UPDATETIME_ERROR"
        MSG_CACHE_WRITE_FAILED_ERROR = "CACHE_WRITE_FAILED_ERROR"
        MSG_CACHE_CLEAR_SUCCESS      = "CACHE_CLEAR_SUCCESS"
)



func init() {
        paramInit()
        updateInit()
        configInit()
        metaInit()
        usageInit()
        apiexplorerInit()
        otherInit()
}
func paramInit(){
        dict[MSG_PARAM_UNKNOW_TYPE_ERROR+MSG_CODE_LINK+"cn"] = "不支持参数:%s值对应的类型"
        dict[MSG_PARAM_UNKNOW_TYPE_ERROR+MSG_CODE_LINK+"en"] = "The type of the parameter %s is not supported."
        dict[MSG_PARAM_JSON_PARSE_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "解析JSON文件参数失败"
        dict[MSG_PARAM_JSON_PARSE_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to parse the JSON file."
        dict[MSG_PARAM_FORMAT_ERROR+MSG_CODE_LINK+"cn"] = "参数:%s的格式错误，正确格式为：--param=value"
        dict[MSG_PARAM_FORMAT_ERROR+MSG_CODE_LINK+"en"] = "Incorrect format of the parameter %s. The correct format is: --param=value"
        dict[MSG_PARAM_REQUIRED_MISSING_ERROR+MSG_CODE_LINK+"cn"] = "缺少必填参数:%s"
        dict[MSG_PARAM_REQUIRED_MISSING_ERROR+MSG_CODE_LINK+"en"] = "The mandatory parameter is missing: %s"
        dict[MSG_PARAM_MISMATCH_ERROR+MSG_CODE_LINK+"cn"] = "参数格式不一致，实际输入:%s,期待:%s"
        dict[MSG_PARAM_MISMATCH_ERROR+MSG_CODE_LINK+"en"] = "Incorrect parameter format. Actual: %s. Expected: %s."
        dict[MSG_PARAM_JSON_GETPATH_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "获取JSON文件目录失败"
        dict[MSG_PARAM_JSON_GETPATH_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to obtain the JSON file directory."
        dict[MSG_PARAM_INVALID_LENGTH_ERROR+MSG_CODE_LINK+"cn"] = "参数:%s的长度不正确，minLength=%s,maxLength=%s"
        dict[MSG_PARAM_INVALID_LENGTH_ERROR+MSG_CODE_LINK+"en"] = "Invalid length of the parameter %s. Length allowed: %s - %s"
        dict[MSG_PARAM_INVALID_INTEGER_ERROR+MSG_CODE_LINK+"cn"] = "Integer参数:%s的值:%s不正确"
        dict[MSG_PARAM_INVALID_INTEGER_ERROR+MSG_CODE_LINK+"en"] = "Invalid value of the parameter %s. The value %s is not an integer."
        dict[MSG_PARAM_OUTOFRANGE_ERROR+MSG_CODE_LINK+"cn"] = "参数:%s的值:%s超出限制，min=%s,max=%s"
        dict[MSG_PARAM_OUTOFRANGE_ERROR+MSG_CODE_LINK+"en"] = "Invalid value of the parameter %s. The value %s is not within the allowed range (%s - %s)."
        dict[MSG_PARAM_ITEMS_OUTOFRANGE_ERROR+MSG_CODE_LINK+"cn"] = "数组类型参数:%s元素个数超出限制，min=%s,max=%s"
        dict[MSG_PARAM_ITEMS_OUTOFRANGE_ERROR+MSG_CODE_LINK+"en"] = "The number of values for the array parameter %s is not within the allowed range (%s - %s)."
        dict[MSG_PARAM_INVALID_VALUE_ERROR+MSG_CODE_LINK+"cn"] = "错误的参数值:key=%s,value=%s,type=%s"
        dict[MSG_PARAM_INVALID_VALUE_ERROR+MSG_CODE_LINK+"en"] = "Incorrect value of the parameter: key=%s,value=%s,type=%s"
        dict[MSG_PARAM_UNSUPPORT_TYPE_ERROR+MSG_CODE_LINK+"cn"] = "不支持的参数类型:key=%s,type=%s"
        dict[MSG_PARAM_UNSUPPORT_TYPE_ERROR+MSG_CODE_LINK+"en"] = "Unsupported type of the parameter:key=%s,type=%s"
        dict[MSG_PARAM_ARRAY_INDEX_INVALID_ERROR+MSG_CODE_LINK+"cn"] = "数组参数:%s下标为无效数字"
        dict[MSG_PARAM_ARRAY_INDEX_INVALID_ERROR+MSG_CODE_LINK+"en"] = "The index of the array parameter %s is an invalid number."
        dict[MSG_PARAM_ARRAY_INDEX_0_ERROR+MSG_CODE_LINK+"cn"] = "数组参数:%s下标不能为0"
        dict[MSG_PARAM_ARRAY_INDEX_0_ERROR+MSG_CODE_LINK+"en"] = "The index of the array parameter %s cannot be 0."
        dict[MSG_PARAM_OBJECT_FORMAT_TIP+MSG_CODE_LINK+"cn"] = "格式为--key1=value1 --key2=value2 ..."
        dict[MSG_PARAM_OBJECT_FORMAT_TIP+MSG_CODE_LINK+"en"] = "The correct format is:--key1=value1 --key2=value2 ...."
        dict[MSG_PARAM_DUPLICATE_ERROR+MSG_CODE_LINK+"cn"] = "重复的参数:%s"
        dict[MSG_PARAM_DUPLICATE_ERROR+MSG_CODE_LINK+"en"] = "Duplicate parameter: %s"
        dict[MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR+MSG_CODE_LINK+"cn"] = "数组参数%s下标必须是连续的"
        dict[MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR+MSG_CODE_LINK+"en"] = "The index of the array parameter %s bust be continuous"
        dict[MSG_PARAM_INVALID_POSITION_ERROR+MSG_CODE_LINK+"cn"] = "参数[%s]的位置[%s]不正确"
        dict[MSG_PARAM_INVALID_POSITION_ERROR+MSG_CODE_LINK+"en"] = "Incorrect position[%s] of the parameter [%s]."
        dict[MSG_PARAM_NO_ERROR+MSG_CODE_LINK+"cn"] = "参数为空"
        dict[MSG_PARAM_NO_ERROR+MSG_CODE_LINK+"en"] = "No parameter."
        dict[MSG_PARAM_INVALID_ERROR+MSG_CODE_LINK+"cn"] = "不正确的参数:%s"
        dict[MSG_PARAM_INVALID_ERROR+MSG_CODE_LINK+"en"] = "Invalid parameter:%s"
        dict[MSG_PARAM_UNSUPPORT_REGION_ERROR+MSG_CODE_LINK+"cn"] = "服务:%s不支持region:%s"
        dict[MSG_PARAM_UNSUPPORT_REGION_ERROR+MSG_CODE_LINK+"en"] = "The %s service is not supported in %s."
}

func updateInit(){
        dict[MSG_UPDATE_REQUEST_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "发送升级请求失败"
        dict[MSG_UPDATE_REQUEST_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to send the upgrade request."
        dict[MSG_UPDATE_USAGE_TIP+MSG_CODE_LINK+"cn"] = "将CLI工具升级到最新版本"
        dict[MSG_UPDATE_USAGE_TIP+MSG_CODE_LINK+"en"] = "Upgrade the CLI tool to the latest version."
        dict[MSG_UPDATE_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "升级失败"
        dict[MSG_UPDATE_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Upgrade failed."
        dict[MSG_UPDATE_SUCCESS+MSG_CODE_LINK+"cn"] = "升级成功"
        dict[MSG_UPDATE_SUCCESS+MSG_CODE_LINK+"en"] = "Upgrade successful."
        dict[MSG_UPDATE_STATEMENT+MSG_CODE_LINK+"cn"] = "CLI工具将升级到最新版本，请您确认是否继续(Y/N)"
        dict[MSG_UPDATE_STATEMENT+MSG_CODE_LINK+"en"] = "The CLI tool will be upgraded to the latest version. Are you sure you want to continue? (Y/N)."
        dict[MSG_UPDATE_USER_DISAGREE+MSG_CODE_LINK+"cn"] = "升级取消"
        dict[MSG_UPDATE_USER_DISAGREE+MSG_CODE_LINK+"en"] = "You have canceled the upgrade."
        dict[MSG_VERSION_USAGE_TIP+MSG_CODE_LINK+"cn"] = "打印CLI版本"
        dict[MSG_VERSION_USAGE_TIP+MSG_CODE_LINK+"en"] = "Print CLI version"
}
func configInit() {
        dict[MSG_CONFIG_SET_SUCCESS+MSG_CODE_LINK+"cn"] = "设置配置成功"
        dict[MSG_CONFIG_SET_SUCCESS+MSG_CODE_LINK+"en"] = "Profile set successfully."
        dict[MSG_CONFIG_PROFILE_NOTEXIST_ERROR+MSG_CODE_LINK+"cn"] = "Profile配置不存在:%s"
        dict[MSG_CONFIG_PROFILE_NOTEXIST_ERROR+MSG_CODE_LINK+"en"] = "The profile does not exist: %s"
        dict[MSG_CONFIG_CONFIGURATION_LOAD_ERROR+MSG_CODE_LINK+"cn"] = "加载配置文件失败:%s"
        dict[MSG_CONFIG_CONFIGURATION_LOAD_ERROR+MSG_CODE_LINK+"en"] = "Failed to load the configuration file: %s"
        dict[MSG_CONFIG_PROFILE_UNKNOW_ERROR+MSG_CODE_LINK+"cn"] = "未知的profile:%s"
        dict[MSG_CONFIG_PROFILE_UNKNOW_ERROR+MSG_CODE_LINK+"en"] = "Unknown profile: %s"
        dict[MSG_CONFIG_CURRENT_PROFILE_NOSET_ERROR+MSG_CODE_LINK+"cn"] = "当前配置不存在:%s"
        dict[MSG_CONFIG_CURRENT_PROFILE_NOSET_ERROR+MSG_CODE_LINK+"en"] = "The current profile does not exist: %s"
        dict[MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR+MSG_CODE_LINK+"cn"] = "配置文件不存在，请您先使用configure init命令进行配置后再使用"
        dict[MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR+MSG_CODE_LINK+"en"] = "No configuration file. Run configure init first."
        dict[MSG_CONFIG_TOKEN_DISABLED_ERROR+MSG_CODE_LINK+"cn"] = "当mode为AKSK时参数X-Auth-Token是禁止的"
        dict[MSG_CONFIG_TOKEN_DISABLED_ERROR+MSG_CODE_LINK+"en"] = "When mode is set to AKSK, X-Auth-Token is disabled."
        dict[MSG_CONFIG_AKSK_MUST_ERROR+MSG_CODE_LINK+"cn"] = "当mode为AKSK时参数access-key和secret-key是必须的"
        dict[MSG_CONFIG_AKSK_MUST_ERROR+MSG_CODE_LINK+"en"] = "When mode is set to AK/SK, access-key and secret-key are mandatory."
        dict[MSG_CONFIG_AKSK_DISABLED_ERROR+MSG_CODE_LINK+"cn"] = "当mode为token时参数access-key和secret-key是禁止的"
        dict[MSG_CONFIG_AKSK_DISABLED_ERROR+MSG_CODE_LINK+"en"] = "When mode is set to Token, access-key and secret-key are disabled."
        dict[MSG_CONFIG_TOKEN_MUST_ERROR+MSG_CODE_LINK+"cn"] = "当mode为token时参数X-Auth-Token是必须的"
        dict[MSG_CONFIG_TOKEN_MUST_ERROR+MSG_CODE_LINK+"en"] = "When mode is set to Token, X-Auth-Token is mandatory."
        dict[MSG_CONFIG_MODE_UNSUPPORT_ERROR+MSG_CODE_LINK+"cn"] = "不支持的mode:%s"
        dict[MSG_CONFIG_MODE_UNSUPPORT_ERROR+MSG_CODE_LINK+"en"] = "Unsupported mode: %s"
        dict[MSG_CONFIG_INIT_SUCCESS+MSG_CODE_LINK+"cn"] = "初始化配置成功"
        dict[MSG_CONFIG_INIT_SUCCESS+MSG_CODE_LINK+"en"] = "Init configuration successfully."
        dict[MSG_CONFIG_AKSKORTOKEN_MUST_ERROR+MSG_CODE_LINK+"cn"] = "access-key和secret-key或者X-Auth-Token必须输入"
        dict[MSG_CONFIG_AKSKORTOKEN_MUST_ERROR+MSG_CODE_LINK+"en"] = "Enter access-key and secret-key, or X-Auth-Token."
        dict[MSG_CONFIG_AKSK_VERIFY_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "%s检验失败"
        dict[MSG_CONFIG_AKSK_VERIFY_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to verify %s."
        dict[MSG_CONFIG_NOCHANGE_TIP+MSG_CODE_LINK+"cn"] = "没有变动的项"
        dict[MSG_CONFIG_NOCHANGE_TIP+MSG_CODE_LINK+"en"] = "No attribute needs to be updated."
        dict[MSG_CONFIG_AKSK_NOTOGETHER_ERROR+MSG_CODE_LINK+"cn"] = "access-key和secret-key必须同时输入"
        dict[MSG_CONFIG_AKSK_NOTOGETHER_ERROR+MSG_CODE_LINK+"en"] = "Both access-key and secret-key must be specified."
        dict[MSG_CONFIG_LANGUAGE_UNSUPPORT_ERROR+MSG_CODE_LINK+"cn"] = "不支持的语言:%s"
        dict[MSG_CONFIG_LANGUAGE_UNSUPPORT_ERROR+MSG_CODE_LINK+"en"] = "Unsupported language:%s"
        dict[MSG_CONFIG_PROFILE_DELETE_SUCCESS+MSG_CODE_LINK+"cn"] = "删除配置成功:%s"
        dict[MSG_CONFIG_PROFILE_DELETE_SUCCESS+MSG_CODE_LINK+"en"] = "Delete profile successfully: %s"
        dict[MSG_CONFIG_PROFILE_DELETE_ERROR+MSG_CODE_LINK+"cn"] = "删除配置失败:%s"
        dict[MSG_CONFIG_PROFILE_DELETE_ERROR+MSG_CODE_LINK+"en"] = "Failed to delete profile:%s"
        dict[MSG_CONFIG_HELP_TIP+MSG_CODE_LINK+"cn"] = "配置管理，进行profile配置添加、删除和修改等操作"
        dict[MSG_CONFIG_HELP_TIP+MSG_CODE_LINK+"en"] = "Configuration management, including adding, deleting, and modifying profiles."
        dict[MSG_CONFIG_PROFILE_INVALID_ERROR+MSG_CODE_LINK+"cn"] = "profile配置不正确:%s。您可以运行 hcloud configure show --profile=%s 进行检查"
        dict[MSG_CONFIG_PROFILE_INVALID_ERROR+MSG_CODE_LINK+"en"] = "Incorrect profile: %s. Run hcloud configure show --profile=%s to check the profile."
        dict[MSG_CONFIG_PARAM_EMPTY_ERROR+MSG_CODE_LINK+"cn"] = "参数不能为空:%s"
        dict[MSG_CONFIG_PARAM_EMPTY_ERROR+MSG_CODE_LINK+"en"] = "Parameter can not be empty: %s"
        dict[MSG_PROFILE_FORBID_ERROR+MSG_CODE_LINK+"cn"] = "当输入access-key和secret-key的时候，选项--profile不能使用"
        dict[MSG_PROFILE_FORBID_ERROR+MSG_CODE_LINK+"en"] = "The --profile option cannot be used when access-key and secret-key is entered."
}

func metaInit() {
        dict[MSG_META_BODY_PARSE_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "解析元数据文件body失败"
        dict[MSG_META_BODY_PARSE_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to parse the metadata file body."
        dict[MSG_META_PARAM_NOT_ARRAY_ERROR+MSG_CODE_LINK+"cn"] = "body中%s不是数组"
        dict[MSG_META_PARAM_NOT_ARRAY_ERROR+MSG_CODE_LINK+"en"] = "The %s in the body is not an array."
        dict[MSG_META_CONSTRUCT_ERROR+MSG_CODE_LINK+"cn"] = "构造元数据失败"
        dict[MSG_META_CONSTRUCT_ERROR+MSG_CODE_LINK+"en"] = "Failed to generate the metadata."
        dict[MSG_CACHE_READ_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "读取缓存文件失败:%s"
        dict[MSG_CACHE_READ_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to read the cache file: %s"
        dict[MSG_CACHE_LOAD_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "加载缓存数据失败:%s"
        dict[MSG_CACHE_LOAD_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to load the cache: %s"
        dict[MSG_CACHE_UNKNOW_TYPE_ERROR+MSG_CODE_LINK+"cn"] = "未知的缓存类型:%s"
        dict[MSG_CACHE_UNKNOW_TYPE_ERROR+MSG_CODE_LINK+"en"] = "Unknown cache type: %s"
        dict[MSG_CACHE_NOLOAD_ERROR+MSG_CODE_LINK+"cn"] = "缓存未加载:%s"
        dict[MSG_CACHE_NOLOAD_ERROR+MSG_CODE_LINK+"en"] = "The cache is not loaded: %s"
        dict[MSG_CACHE_UPDATETIME_ERROR+MSG_CODE_LINK+"cn"] = "更新缓存失败:%s"
        dict[MSG_CACHE_UPDATETIME_ERROR+MSG_CODE_LINK+"en"] = "Failed to update the cache: %s"
        dict[MSG_CACHE_WRITE_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "写缓存文件失败:%s"
        dict[MSG_CACHE_WRITE_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to write the cache file: %s"
        dict[MSG_CACHE_CLEAR_SUCCESS+MSG_CODE_LINK+"cn"] = "缓存清理成功"
        dict[MSG_CACHE_CLEAR_SUCCESS+MSG_CODE_LINK+"en"] = "Cache cleared successfully."
        dict[MSG_GETOBJ_BY_META_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "通过元数据文件body获取对象%s失败"
        dict[MSG_GETOBJ_BY_META_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to get object %s by the metadata file body"
}

func usageInit(){
        dict[MSG_PROFILE_USAGE_TIP+MSG_CODE_LINK+"cn"] = "指定profile"
        dict[MSG_PROFILE_USAGE_TIP+MSG_CODE_LINK+"en"] = "Specifies a profile."
        dict[MSG_OUTPUT_USAGE_TIP+MSG_CODE_LINK+"cn"] = "使用特定的输出格式，JSON或者table"
        dict[MSG_OUTPUT_USAGE_TIP+MSG_CODE_LINK+"en"] = "Specifies the output format, JSON or table."
        dict[MSG_MODE_USAGE_TIP+MSG_CODE_LINK+"cn"] = "指定鉴权模式，AK/SK或者Token"
        dict[MSG_MODE_USAGE_TIP+MSG_CODE_LINK+"en"] = "Specifies the authentication mode, AK/SK or Token."
        dict[MSG_DEBUG_USAGE_TIP+MSG_CODE_LINK+"cn"] = "开启调试模式，打印调试信息"
        dict[MSG_DEBUG_USAGE_TIP+MSG_CODE_LINK+"en"] = "Enables debugging and prints debugging information."
        dict[MSG_REGION_USAGE_TIP+MSG_CODE_LINK+"cn"] = "指定区域"
        dict[MSG_REGION_USAGE_TIP+MSG_CODE_LINK+"en"] = "Specifies a region."
        dict[MSG_PROJECTID_USAGE_TIP+MSG_CODE_LINK+"cn"] = "指定项目ID"
        dict[MSG_PROJECTID_USAGE_TIP+MSG_CODE_LINK+"en"] = "Specifies a project ID."
        dict[MSG_JSONINPUT_USAGE_TIP+MSG_CODE_LINK+"cn"] = "指定JSON文件的方式设置参数"
        dict[MSG_JSONINPUT_USAGE_TIP+MSG_CODE_LINK+"en"] = "Sets parameters by specifying a JSON file."
        dict[MSG_HELP_USAGE_TIP+MSG_CODE_LINK+"cn"] = "打印帮助信息"
        dict[MSG_HELP_USAGE_TIP+MSG_CODE_LINK+"en"] = "Shows help information."
        dict[MSG_CONFIG_INIT_USAGE_TIP+MSG_CODE_LINK+"cn"] = "初始化并且添加一个默认的profile，或者修改当前默认配置"
        dict[MSG_CONFIG_INIT_USAGE_TIP+MSG_CODE_LINK+"en"] = "Initializes and adds a default profile, or modifies the current default profile."
        dict[MSG_CONFIG_SET_USAGE_TIP+MSG_CODE_LINK+"cn"] = "修改profile属性或者新增一个profile"
        dict[MSG_CONFIG_SET_USAGE_TIP+MSG_CODE_LINK+"en"] = "Modifies profile attributes or adds a profile."
        dict[MSG_CONFIG_LIST_USAGE_TIP+MSG_CODE_LINK+"cn"] = "列出所有profile信息"
        dict[MSG_CONFIG_LIST_USAGE_TIP+MSG_CODE_LINK+"en"] = "Lists information of all profiles."
        dict[MSG_CONFIG_SHOW_USAGE_TIP+MSG_CODE_LINK+"cn"] = "打印特定profile信息"
        dict[MSG_CONFIG_SHOW_USAGE_TIP+MSG_CODE_LINK+"en"] = "Show information of a specified profile."
        dict[MSG_CONFIG_DELETE_USAGE_TIP+MSG_CODE_LINK+"cn"] = "删除特定的profile"
        dict[MSG_CONFIG_DELETE_USAGE_TIP+MSG_CODE_LINK+"en"] = "Delete a specified profile."
        dict[MSG_HISTORY_USAGE_TIP+MSG_CODE_LINK+"cn"] = "展示最近执行的50条命令"
        dict[MSG_HISTORY_USAGE_TIP+MSG_CODE_LINK+"en"] = "Shows the latest 50 commands."
}
func otherInit(){
        dict[MSG_REGION_OR_PROJECT_TIP+MSG_CODE_LINK+"cn"] = "若之前在配置里添加过%s，调用时可以不输入，也可以输入特定的%s；若未在配置中添加过，调用时必须输入"
        dict[MSG_REGION_OR_PROJECT_TIP+MSG_CODE_LINK+"en"] = "Enter a %s if you have not added it during configuration. Otherwise, you can choose not to define the parameter or to specify a specific %s."
        dict[MSG_OPERATION_INVALID_ERROR+MSG_CODE_LINK+"cn"] = "不支持的operation:%s"
        dict[MSG_OPERATION_INVALID_ERROR+MSG_CODE_LINK+"en"] = "Unsupported operation:%s"
        dict[MSG_OPERATION_HELP_TIP+MSG_CODE_LINK+"cn"] = "运行 hcloud %s <operation> --help 获取更多的关于operation的使用帮助"
        dict[MSG_OPERATION_HELP_TIP+MSG_CODE_LINK+"en"] = "Run hcloud %s <operation> --help to obtain the detailed operation guide."

        dict[MSG_ONLINE_HELP_TIP+MSG_CODE_LINK+"cn"] = "访问%s获取更多信息"
        dict[MSG_ONLINE_HELP_TIP+MSG_CODE_LINK+"en"] = "For more help information, see %s."
        dict[MSG_SERVICE_NO_ERROR+MSG_CODE_LINK+"cn"] = "请输入service"
        dict[MSG_SERVICE_NO_ERROR+MSG_CODE_LINK+"en"] = "Enter a service."

        dict[MSG_SERVICE_INVALID_ERROR+MSG_CODE_LINK+"cn"] = "不正确的服务:%s"
        dict[MSG_SERVICE_INVALID_ERROR+MSG_CODE_LINK+"en"] = "Invalid service:%s"

        dict[MSG_OPERATION_NO_ERROR+MSG_CODE_LINK+"cn"] = "请输入operation"
        dict[MSG_OPERATION_NO_ERROR+MSG_CODE_LINK+"en"] = "Enter a operation."

        dict[MSG_UNKNOW_COMMAND_ERROR+MSG_CODE_LINK+"cn"] = "不支持的命令:%s"
        dict[MSG_UNKNOW_COMMAND_ERROR+MSG_CODE_LINK+"en"] = "Unsupported comand: %s"

        dict[MSG_WAIT_TIMEOUT_ERROR+MSG_CODE_LINK+"cn"] = "等待命令:%s完成超时"
        dict[MSG_WAIT_TIMEOUT_ERROR+MSG_CODE_LINK+"en"] = "Waiting for the command:%s completion timed out."

        dict[MSG_ASSOCIATION_OPERATIONS_TIP+MSG_CODE_LINK+"cn"] = "你可能是需要如下操作:"
        dict[MSG_ASSOCIATION_OPERATIONS_TIP+MSG_CODE_LINK+"en"] = "You may be looking for one of the following APIs:"
        dict[MSG_AUTH_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "鉴权失败"
        dict[MSG_AUTH_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Authentication failed."
        dict[MSG_OUTPUT_UNKNOW_ERROR+MSG_CODE_LINK+"cn"] = "未知错误，原始信息将展示给您"
        dict[MSG_OUTPUT_UNKNOW_ERROR+MSG_CODE_LINK+"en"] = "Unknown error. The raw information will be displayed."
        dict[MSG_SAVE_FILE_FAILED+MSG_CODE_LINK+"cn"] = "保存文件失败"
        dict[MSG_SAVE_FILE_FAILED+MSG_CODE_LINK+"en"] = "Failed to save the file."
}
func apiexplorerInit(){
        dict[MSG_APIINFO_RESPONSE_BODY_EMPTY_ERROR+MSG_CODE_LINK+"cn"] = "API详情响应body为空"
        dict[MSG_APIINFO_RESPONSE_BODY_EMPTY_ERROR+MSG_CODE_LINK+"en"] = "The response body is empty."
        dict[MSG_RESPONSE_PARSE_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "解析%s失败"
        dict[MSG_RESPONSE_PARSE_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to parse %s."
        dict[MSG_SERVICE_NO_API_ERROR+MSG_CODE_LINK+"cn"] = "接口数为0"
        dict[MSG_SERVICE_NO_API_ERROR+MSG_CODE_LINK+"en"] = "The count of api is 0."
        dict[MSG_READ_RESPONSE_FAILED+MSG_CODE_LINK+"cn"] = "Response数据读取失败"
        dict[MSG_READ_RESPONSE_FAILED+MSG_CODE_LINK+"en"] = "Failed to read the response data."
        dict[MSG_PARSE_RESPONSE_FAILED+MSG_CODE_LINK+"cn"] = "Response数据解析失败"
        dict[MSG_PARSE_RESPONSE_FAILED+MSG_CODE_LINK+"en"] = "Failed to parse the response data."
        dict[MSG_SERVICE_GET_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "获取服务列表失败"
        dict[MSG_SERVICE_GET_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to obtain the service list."
        dict[MSG_APIS_GET_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "获取API列表失败"
        dict[MSG_APIS_GET_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to obtain the API list."
        dict[MSG_INPUT_VALID_REGION_TIP+MSG_CODE_LINK+"cn"] = "请输入正确的region"
        dict[MSG_INPUT_VALID_REGION_TIP+MSG_CODE_LINK+"en"] = "Enter a valid region."
        dict[MSG_ENDPOINT_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "获取endpoint失败"
        dict[MSG_ENDPOINT_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to obtain the endpoint."
        dict[MSG_ENDPOINT_REMOTE_FAILED_ERROR+MSG_CODE_LINK+"cn"] = "获取endpoint失败，尝试使用本地endpoint缓存"
        dict[MSG_ENDPOINT_REMOTE_FAILED_ERROR+MSG_CODE_LINK+"en"] = "Failed to obtain the endpoint. Use a local endpoint for caching."
}
func GetMessage1(msgCode string, lang string, str string) (message string) {
        message = dict[msgCode+MSG_CODE_LINK+lang]
        message = fmt.Sprintf(message, str)
        return
}

func GetMessage(msgCode string, lang string) (message string) {
        message = dict[msgCode+MSG_CODE_LINK+lang]
        return
}

func GetMessage2(msgCode string, lang string, str1, str2 string) (message string) {
        message = dict[msgCode+MSG_CODE_LINK+lang]
        message = fmt.Sprintf(message, str1, str2)
        return
}

func GetMessage3(msgCode string, lang string, str1, str2, str3 string) (message string) {
        message = dict[msgCode+MSG_CODE_LINK+lang]
        message = fmt.Sprintf(message, str1, str2, str3)
        return
}

func GetMessage4(msgCode string, lang string, str1, str2, str3, str4 string) (message string) {
        message = dict[msgCode+MSG_CODE_LINK+lang]
        message = fmt.Sprintf(message, str1, str2, str3, str4)
        return
}
