// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package util

import (
    "errors"
    "fmt"
    "github.com/gookit/color"
    "io"
    "strings"
)

var (
    // Error color style
    Error = &color.Theme{Name: "error", Style: color.Style{color.OpBold, color.FgRed}}
    // Info color style
    Info = &color.Theme{Name: "info", Style: color.Style{color.OpBold, color.FgGreen}}
    // Warn color style
    Warn = &color.Theme{Name: "warning", Style: color.Style{color.OpBold, color.FgYellow}}
    // Note color style
    Note = &color.Theme{Name: "note", Style: color.Style{color.OpBold, color.FgLightCyan}}
)

const (
    MSG_USAGE_TIP                                            = "USAGE_TIP"
    MSG_SIMPLE_TIP                                           = "SIMPLE_TIP"
    MSG_OPTIONS_TIP                                          = "OPTIONS_TIP"
    MSG_COMMON_OPTIONS_TIP                                   = "COMMON_OPTIONS_TIP"
    MSG_SYSTEM_COMMAND_TIP                                   = "SYSTEM_COMMAND_TIP"
    MSG_AVAILABLE_SERVICES_TIP                               = "AVAILABLE_SERVICES_TIP"
    MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR                   = "API_INFO_RESPONSE_BODY_EMPTY_ERROR"
    MSG_APIS_GET_FAILED_ERROR                                = "APIS_GET_FAILED_ERROR"
    MSG_ASSOCIATION_OPERATIONS_TIP                           = "ASSOCIATION_OPERATIONS_TIP"
    MSG_AUTH_FAILED_ERROR                                    = "AUTH_FAILED_ERROR"
    MSG_ACCESS_TARGET_API_FAILED_ERROR                       = "ACCESS_TARGET_API_FAILED_ERROR"
    MSG_AUTH_FAILED_PARAM_SET_ERROR                          = "AUTH_FAILED_PARAM_SET_ERROR"
    MSG_AUTH_FAILED_SERVICE_UNAVAILABLE_ERROR                = "AUTH_FAILED_SERVICE_UNAVAILABLE_ERROR"
    MSG_CACHE_CLEAR_SUCCESS                                  = "CACHE_CLEAR_SUCCESS"
    MSG_CACHE_CLEAR_HALF_SUCCESS                             = "CACHE_CLEAR_HALF_SUCCESS"
    MSG_CACHE_CLEAR_FAILED_BY_PERMISSION_ERROR               = "CACHE_CLEAR_FAILED_BY_PERMISSION_ERROR"
    MSG_CACHE_CLEAR_FAILED_UNKNOWN_ERROR                     = "CACHE_CLEAR_FAILED_UNKNOWN_ERROR"
    MSG_CACHE_WRITE_TO_LOCAL_ERROR                           = "CACHE_WRITE_TO_LOCAL_ERROR"
    MSG_CACHE_WRITE_TO_LOCAL_PERMISSION_ERROR                = "CACHE_WRITE_TO_LOCAL_PERMISSION_ERROR"
    MSG_CACHE_WRITE_TO_LOCAL_DIR_NOT_EXIST_ERROR             = "CACHE_WRITE_TO_LOCAL_DIR_NOT_EXIST_ERROR"
    MSG_CACHE_WRITE_TO_LOCAL_NO_SPACE_ERROR                  = "CACHE_WRITE_TO_LOCAL_NO_SPACE_ERROR"
    MSG_CACHE_MAKE_DIR_PERMISSION_ERROR                      = "CACHE_MAKE_DIR_PERMISSION_ERROR"
    MSG_CACHE_MAKE_DIR_NO_SPACE_ERROR                        = "CACHE_MAKE_DIR_NO_SPACE_ERROR"
    MSG_CACHE_MAKE_DIR_NOT_EXIST_ERROR                       = "CACHE_MAKE_DIR_NOT_EXIST_ERROR"
    MSG_CONFIG_AKSK_MUST_ERROR                               = "CONFIG_AKSK_MUST_ERROR"
    MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR                      = "CONFIG_AKSK_OR_TOKEN_MUST_ERROR"
    MSG_CONFIG_CONFIGURATION_INIT_ERROR                      = "CONFIG_CONFIGURATION_INIT_ERROR"
    MSG_READ_CONFIG_CONFIGURATION_PERMISSION_ERROR           = "READ_CONFIG_CONFIGURATION_PERMISSION_ERROR"
    MSG_READ_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR       = "READ_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR"
    MSG_READ_CONFIG_OTHER_FILE_PERMISSION_ERROR              = "READ_CONFIG_OTHER_FILE_PERMISSION_ERROR"
    MSG_READ_CONFIG_OTHER_FILE_DIR_PERMISSION_ERROR          = "READ_CONFIG_OTHER_FILE_DIR_PERMISSION_ERROR"
    MSG_READ_CONFIG_CONFIGURATION_OVERSIZE_ERROR             = "READ_CONFIG_CONFIGURATION_OVERSIZE_ERROR"
    MSG_READ_CONFIG_CONFIGURATION_FORMAT_ERROR               = "READ_CONFIG_CONFIGURATION_FORMAT_ERROR"
    MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR            = "READ_CONFIG_CONFIGURATION_DESTROYED_ERROR"
    MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR               = "READ_CONFIG_CONFIGURATION_TAMPER_ERROR"
    MSG_READ_CONFIG_CONFIGURATION_FORMAT_DESTROYED_ERROR     = "READ_CONFIG_CONFIGURATION_FORMAT_DESTROYED_ERROR"
    MSG_READ_CONFIG_CONFIGURATION_ERROR                      = "READ_CONFIG_CONFIGURATION_ERROR"
    MSG_SAVE_CONFIG_CONFIGURATION_COMPONENT_ERROR            = "SAVE_CONFIG_CONFIGURATION_COMPONENT_ERROR"
    MSG_SAVE_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR       = "SAVE_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR"
    MSG_SAVE_CONFIG_OTHER_FILE_DIR_PERMISSION_ERROR          = "SAVE_CONFIG_OTHER_FILE_DIR_PERMISSION_ERROR"
    MSG_SAVE_CONFIG_CONFIGURATION_DIR_DELETE_ERROR           = "SAVE_CONFIG_CONFIGURATION_DIR_DELETE_ERROR"
    MSG_SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR        = "SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR"
    MSG_SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR             = "SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR"
    MSG_SAVE_CONFIG_CONFIGURATION_FORMAT_ERROR               = "SAVE_CONFIG_CONFIGURATION_FORMAT_ERROR"
    MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR       = "SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR"
    MSG_SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR           = "SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR"
    MSG_READ_CONFIG_CONFIGURATION_CONTENT_PARSE_FAILED_ERROR = "READ_CONFIG_CONFIGURATION_CONTENT_PARSE_FAILED_ERROR"
    MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR                 = "CONFIG_CONFIGURATION_NOT_EXIST_ERROR"
    MSG_CONFIG_CURRENT_PROFILE_NO_SET_ERROR                  = "CONFIG_CURRENT_PROFILE_NO_SET_ERROR"
    MSG_CONFIG_DELETE_USAGE_TIP                              = "CONFIG_DELETE_USAGE_TIP"
    MSG_CONFIG_HELP_TIP                                      = "CONFIG_HELP_TIP"
    MSG_CONFIG_INIT_SUCCESS                                  = "CONFIG_INIT_SUCCESS"
    MSG_CONFIG_INIT_USAGE_TIP                                = "CONFIG_INIT_USAGE_TIP"
    MSG_CONFIG_ENUM_UNSUPPORT_ERROR                          = "CONFIG_LANGUAGE_UNSUPPORT_ERROR"
    MSG_CONFIG_LIST_USAGE_TIP                                = "CONFIG_LIST_USAGE_TIP"
    MSG_CONFIG_TEST_USAGE_TIP                                = "CONFIG_TEST_USAGE_TIP"
    MSG_CONFIG_TEST_SUCCESS                                  = "CONFIG_TEST_SUCCESS"
    MSG_CONFIG_PARAM_EMPTY_ERROR                             = "CONFIG_PARAM_EMPTY_ERROR"
    MSG_CONFIG_PROFILE_DELETE_ERROR                          = "CONFIG_PROFILE_DELETE_ERROR"
    MSG_CONFIG_PROFILE_DELETE_SUCCESS                        = "CONFIG_PROFILE_DELETE_SUCCESS"
    MSG_CONFIG_PROFILE_INVALID_ERROR                         = "CONFIG_PROFILE_INVALID_ERROR"
    MSG_CONFIG_PROFILE_NOT_EXIST_ERROR                       = "CONFIG_PROFILE_NOT_EXIST_ERROR"
    MSG_CONFIG_SET_FAILED                                    = "CONFIG_SET_FAILED"
    MSG_CONFIG_SET_SUCCESS                                   = "CONFIG_SET_SUCCESS"
    MSG_CONFIG_SET_USAGE_TIP                                 = "CONFIG_SET_USAGE_TIP"
    MSG_CONFIG_SHOW_USAGE_TIP                                = "CONFIG_SHOW_USAGE_TIP"
    MSG_DEBUG_USAGE_TIP                                      = "DEBUG_USAGE_TIP"
    MSG_INTERACTIVE_USAGE_TIP                                = "INTERACTIVE_USAGE_TIP"
    MSG_GET_OBJ_BY_META_FAILED_ERROR                         = "GET_OBJ_BY_META_FAILED_ERROR"
    MSG_HELP_USAGE_TIP                                       = "HELP_USAGE_TIP"
    MSG_INPUT_VALID_REGION_TIP                               = "INPUT_VALID_REGION"
    MSG_INPUT_VALID_REGION_FAILED                            = "INPUT_VALID_REGION_FAILED"
    MSG_JSONINPUT_USAGE_TIP                                  = "JSONINPUT_USAGE_TIP"
    MSG_META_BODY_PARSE_FAILED_ERROR                         = "META_BODY_PARSE_FAILED_ERROR"
    MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR                  = "REQUEST_FORMDATA_PARSE_FAILED_ERROR"
    MSG_META_BODY_STR_PARSE_FAILED_ERROR                     = "META_BODY_STR_PARSE_FAILED_ERROR"
    MSG_META_PARAM_NOT_ARRAY_ERROR                           = "META_PARAM_NOT_ARRAY_ERROR"
    MSG_MODE_USAGE_TIP                                       = "MODE_USAGE_TIP"
    MSG_GET_MORE_INFORMATION_TIP                             = "GET_MORE_INFORMATION_TIP"
    MSG_OPERATION_HELP_TIP                                   = "OPERATION_HELP_TIP"
    MSG_OPERATION_INVALID_ERROR                              = "OPERATION_INVALID_ERROR"
    MSG_OPERATION_NO_ERROR                                   = "OPERATION_INVALID_NO_ERROR"
    MSG_OUTPUT_UNKNOW_ERROR                                  = "OUTPUT_UNKNOW_ERROR"
    MSG_OUTPUT_CHANGE_TERMINAL_ERROR                         = "OUTPUT_CHANGE_TERMINAL_ERROR"
    MSG_PARAM_ARRAY_INDEX_0_ERROR                            = "PARAM_ARRAY_INDEX_0_ERROR"
    MSG_PARAM_ARRAY_INDEX_INVALID_ERROR                      = "PARAM_ARRAY_INDEX_INVALID_ERROR"
    MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR                       = "PARAM_ARRAY_NOCONTINUOUS_ERROR"
    MSG_PARAM_DUPLICATE_ERROR                                = "PARAM_DUPLICATE_ERROR"
    MSG_OUTPUT_FORMAT_DUPLICATE_ERROR                        = "OUTPUT_FORMAT_DUPLICATE_ERROR"
    MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR              = "RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR"
    MSG_RESERVED_PARAM_DUPLICATE_ERROR                       = "RESERVED_PARAM_DUPLICATE_ERROR"
    MSG_PARAM_FORMAT_ERROR                                   = "PARAM_FORMAT_ERROR"
    MSG_PARAM_INVALID_ERROR                                  = "PARAM_INVALID_ERROR"
    MSG_PARAM_INVALID_TYPE_VALUE_ERROR                       = "PARAM_INVALID_TYPE_VALUE_ERROR"
    MSG_PARAM_INVALID_LENGTH_ERROR                           = "PARAM_INVALID_LENGTH_ERROR"
    MSG_PARAM_INVALID_ENUM_ERROR                             = "PARAM_INVALID_ENUM_ERROR"
    MSG_PARAM_INVALID_POSITION_ERROR                         = "PARAM_INVALID_POSITION_ERROR"
    MSG_PARAM_ITEMS_OUTOFRANGE_ERROR                         = "PARAM_ITEMS_OUTOFRANGE_ERROR"
    MSG_PARAM_JSONINPUT_FORMAT_ERROR                         = "PARAM_JSONINPUT_FORMAT_ERROR"
    MSG_PARAM_JSON_PARSE_FAILED_ERROR                        = "PARAM_JSON_PARSE_FAILED_ERROR"
    MSG_PARAM_FAILED_INDEX_OUT_RANGE_ERROR                   = "PARAM_FAILED_INDEX_OUT_RANGE_ERROR"
    MSG_PARAM_MISMATCH_ERROR                                 = "PARAM_MISMATCH_ERROR"
    MSG_PARAM_NO_ERROR                                       = "PARAM_NO_ERROR"
    MSG_PARAM_OBJECT_FORMAT_TIP                              = "PARAM_OBJECT_FORMAT_TIP"
    MSG_PARAM_REQUIRED_MISSING_ERROR                         = "PARAM_REQUIRED_MISSING_ERROR"
    MSG_PARAM_REQUIRED_UNVALID_ERROR                         = "PARAM_REQUIRED_UNVALID_ERROR"
    MSG_PARAM_UNKNOW_TYPE_ERROR                              = "PARAM_UNKNOW_TYPE_ERROR"
    MSG_PARAM_UNSUPPORT_TYPE_ERROR                           = "PARAM_UNSUPPORT_TYPE_ERROR"
    MSG_PARSE_RESPONSE_FAILED                                = "PARSE_RESPONSE_FAILED"
    MSG_PROFILE_FORBID_ERROR                                 = "PROFILE_FORBID_ERROR"
    MSG_PROFILE_FORBID_WHEN_USERNAME_ERROR                   = "PROFILE_FORBID_WHEN_USERNAME_ERROR"
    MSG_PROFILE_USAGE_TIP                                    = "PROFILE_USAGE_TIP"
    MSG_PROJECTID_USAGE_TIP                                  = "PROJECTID_USAGE_TIP"
    MSG_READ_RESPONSE_FAILED                                 = "READ_RESPONSE_FAILED"
    MSG_REGION_ID_TIP                                        = "REGION_ID_TIP"
    MSG_PROJECT_ID_TIP                                       = "PROJECT_ID_TIP"
    MSG_REGION_USAGE_TIP                                     = "REGION_USAGE_TIP"
    MSG_PARAM_TYPE_NOT_DECLARED_TIP                          = "PARAM_TYPE_NOT_DECLARED_TIP"
    MSG_RESPONSE_PARSE_FAILED_ERROR                          = "RESPONSE_PARSE_FAILED_ERROR"
    MSG_READ_METADATA_FILE_ERROR                             = "READ_METADATA_FILE_ERROR"
    MSG_READ_METADATA_FILE_DIR_PERMISSION_ERROR              = "READ_METADATA_FILE_DIR_PERMISSION_ERROR"
    MSG_SAVE_FILE_FAILED                                     = "SAVE_FILE_FAILED"
    MSG_SAVE_FILE_DIR_PERMISSION_ERROR                       = "SAVE_FILE_DIR_PERMISSION_ERROR"
    MSG_SAVE_FILE_DIR_NOT_EXIST_ERROR                        = "SAVE_FILE_DIR_NOT_EXIST_ERROR"
    MSG_SAVE_FILE_DIR_NO_SPACE_ERROR                         = "SAVE_FILE_DIR_NO_SPACE_ERROR"
    MSG_SERVICE_GET_FAILED_ERROR                             = "SERVICE_GET_FAILED_ERROR"
    MSG_API_DETAILS_GET_FAILED_ERROR                         = "API_DETAILS_GET_FAILED_ERROR"
    MSG_API_DETAILS_GET_FAILED_EMPTY_KEY_ERROR               = "API_DETAILS_GET_FAILED_EMPTY_KEY_ERROR"
    MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR             = "API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR"
    MSG_API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR     = "API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR"
    MSG_API_DETAILS_GET_FAILED_PARAM_INVALID_ERROR           = "API_DETAILS_GET_FAILED_PARAM_INVALID_ERROR"
    MSG_API_DETAILS_GET_FAILED_PARAM_POSITION_ERROR          = "API_DETAILS_GET_FAILED_PARAM_POSITION_ERROR"
    MSG_API_DETAILS_GET_FAILED_PARAM_MERGE_ERROR             = "API_DETAILS_GET_FAILED_PARAM_MERGE_ERROR"
    MSG_API_DETAILS_GET_FAILED_PARAM_NOT_OBJECT_ERROR        = "API_DETAILS_GET_FAILED_PARAM_NOT_OBJECT_ERROR"
    MSG_APIEXPLORE_HAS_NO_SERVICE_ERROR                      = "APIEXPLORE_HAS_NO_SERVICE_ERROR"
    MSG_API_HAS_NO_REGION_ERROR                              = "API_HAS_NO_REGION_ERROR"
    MSG_SERVICE_INVALID_ERROR                                = "INVALID_SERVICE_ERROR"
    MSG_SERVICE_HAS_NO_API_ERROR                             = "SERVICE_HAS_NO_API_ERROR"
    MSG_UPDATE_FAILED_ERROR                                  = "UPDATE_FAILED_ERROR"
    MSG_UPDATE_GET_NEW_VERSION_ERROR                         = "UPDATE_GET_NEW_VERSION_ERROR"
    MSG_UPDATE_GET_SHA_VALUE_ERROR                           = "UPDATE_GET_SHA_VALUE_ERROR"
    MSG_UPDATE_DOWNLOAD_HCLOUD_ERROR                         = "UPDATE_DOWNLOAD_HCLOUD_ERROR"
    MSG_UPDATE_FAILED_PERMISSION_ERROR                       = "UPDATE_FAILED_PERMISSION_ERROR"
    MSG_UPDATE_FAILED_WRITE_ERROR                            = "UPDATE_FAILED_WRITE_ERROR"
    MSG_UPDATE_FAILED_NO_SPACE_ERROR                         = "UPDATE_FAILED_NO_SPACE_ERROR"
    MSG_UPDATE_STATEMENT                                     = "UPDATE_STATEMENT"
    MSG_UPDATE_SUCCESS                                       = "UPDATE_SUCCESS"
    MSG_UPDATE_USAGE_TIP                                     = "UPDATE_USAGE_TIP"
    MSG_UPDATE_USER_DISAGREE                                 = "UPDATE_USER_DISAGREE"
    MSG_VERSION_USAGE_TIP                                    = "VERSION_USAGE_TIP"
    MSG_META_USAGE_TIP                                       = "META_USAGE_TIP"
    MSG_WAIT_TIMEOUT_ERROR                                   = "WAIT_TIMEOUT_ERROR"
    MSG_UNKNOW_COMMAND_ERROR                                 = "UNKNOW_COMMAND_ERROR"
    MSG_MISS_TABLE_PARAM_ERROR                               = "MISS_TABLE_PARAM_ERROR"
    MSG_CANCELED_INITIALIZE                                  = "CANCELED_INITIALIZE"
    MSG_CANCELED_SET                                         = "CANCELED_SET"
    MSG_INVALID_PARAMETER                                    = "INVALID_PARAMETER"
    MSG_ASK_SURE_INITIALIZE                                  = "ASK_SURE_INITIALIZE"
    MSG_HCLOUD_HELP_TIP                                      = "HCLOUD_HELP_TIP"
    MSG_OPERATION_INVALID_NOTIP_ERROR                        = "OPERATION_INVALID_NOTIP_ERROR"
    MSG_ASK_SURE_INITIALIZE_CLOUDSHELL                       = "ASK_SURE_INITIALIZE_CLOUDSHELL"
    MSG_ASK_SURE_SET_CLOUDSHELL                              = "ASK_SURE_SET_CLOUDSHELL"
    MSG_GET_BINARY_PATH_ERROR                                = "GET_BINARY_PATH_ERROR"
    MSG_SET_COMMAND_AUTO_COMPLETE_ERROR                      = "SET_COMMAND_AUTO_COMPLETE_ERROR"
    MSG_DIS_COMMAND_AUTO_COMPLETE_ERROR                      = "DIS_COMMAND_AUTO_COMPLETE_ERROR"
    MSG_COMMAND_AUTO_COMPLETE_SETTED_ERROR                   = "COMMAND_AUTO_COMPLETE_SETTED_ERROR"
    MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR                    = "COMMAND_AUTO_COMPLETE_UNSET_ERROR"
    MSG_SET_COMMAND_AUTO_COMPLETE_SUCCESS                    = "SET_COMMAND_AUTO_COMPLETE_SUCCESS"
    MSG_DIS_COMMAND_AUTO_COMPLETE_SUCCESS                    = "DIS_COMMAND_AUTO_COMPLETE_SUCCESS"
    MSG_COMMAND_AUTO_COMPLETE_ENV_ERROR                      = "COMMAND_AUTO_COMPLETE_ENV_ERROR"
    MSG_WRITE_CONTENT_TO_FILE_ERROR                          = "WRITE_CONTENT_TO_FILE_ERROR"
    MSG_NO_API_VERSION_ERROR                                 = "NO_API_VERSION_ERROR"
    MSG_AUTO_COMPLETE_HELP_TIP                               = "AUTO_COMPLETE_HELP_TIP"
    MSG_AUTO_COMPLETE_ON_USAGE_TIP                           = "AUTO_COMPLETE_ON_USAGE_TIP"
    MSG_AUTO_COMPLETE_OFF_USAGE_TIP                          = "AUTO_COMPLETE_Off_USAGE_TIP"
    MSG_DOWNLOAD_FILE_STATEMENT                              = "DOWNLOAD_FILE_STATEMENT"
    MSG_GET_CURRENT_FILE_PATH_ERROR                          = "GET_CURRENT_FILE_PATH_ERROR"
    MSG_CURRENT_UPLOAD_FILE_OVERSIZED_ERROR                  = "CURRENT_UPLOAD_FILE_OVERSIZED_ERROR"
    MSG_PARAM_FILE_CANNOT_FIND_ERROR                         = "PARAM_FILE_CANNOT_FIND_ERROR"
    MSG_READ_PARAM_FILE_PERMISSION_ERROR                     = "READ_PARAM_FILE_PERMISSION_ERROR"
    MSG_READ_PARAM_FILE_DIR_PERMISSION_ERROR                 = "READ_PARAM_FILE_DIR_PERMISSION_ERROR"
    MSG_READ_PARAM_FILE_ERROR                                = "READ_PARAM_FILE_ERROR"
    MSG_READ_METADATA_FILE_OVERSIZE_ERROR                    = "READ_METADATA_FILE_OVERSIZE_ERROR"
    MSG_READ_METADATA_FILE_FORMAT_ERROR                      = "READ_METADATA_FILE_FORMAT_ERROR"
    MSG_OPEN_METADATA_FILE_ERROR                             = "OPEN_METADATA_FILE_ERROR"
    MSG_OPEN_METADATA_FILE_BY_PERMISSION_ERROR               = "OPEN_METADATA_FILE_BY_PERMISSION_ERROR"
    MSG_READ_METADATA_FILE_NOT_EXIST_ERROR                   = "READ_METADATA_FILE_NOT_EXIST_ERROR"
    MSG_TOO_MANY_COLUMNS_TO_DISPLAY_ERROR                    = "TOO_MANY_COLUMNS_TO_DISPLAY_ERROR"
    MSG_OUTPUT_COLS_USAGE_TIP                                = "OUTPUT_COLS_USAGE_TIP"
    MSG_OUTPUT_ROWS_USAGE_TIP                                = "OUTPUT_ROWS_USAGE_TIP"
    MSG_USERNAME_REQUIRED_MISSING_ERROR                      = "USERNAME_REQUIRED_MISSING_ERROR"
    MSG_AKSK_REQUIRED_MISSING_ERROR                          = "AKSK_REQUIRED_MISSING_ERROR"
    MSG_CONFIG_AKSK_GLOBAL_MUST_ERROR                        = "CONFIG_AKSK_GLOBAL_MUST_ERROR"
    MSG_CONFIG_NOT_AKSK_DOMAINID_ERROR                       = "CONFIG_NOT_AKSK_DOMAINID_ERROR"
    MSG_OUTPUT_NUM_USAGE_TIP                                 = "OUTPUT_NUM_USAGE_TIP"
    MSG_JSON_FILTER_USAGE_TIP                                = "JSON_FILTER_USAGE_TIP"
    MSG_OUTPUT_ACCESSKEY_USAGE_TIP                           = "OUTPUT_ACCESSKEY_USAGE_TIP"
    MSG_OUTPUT_SECRETKEY_USAGE_TIP                           = "OUTPUT_SECRETKEY_USAGE_TIP"
    MSG_OUTPUT_USERNAME_USAGE_TIP                            = "OUTPUT_USERNAME_USAGE_TIP"
    MSG_OUTPUT_PASSWORD_USAGE_TIP                            = "OUTPUT_PASSWORD_USAGE_TIP"
    MSG_OUTPUT_DOMAIN_USAGE_TIP                              = "OUTPUT_DOMAIN_USAGE_TIP"
    MSG_OUTPUT_DOMAINID_USAGE_TIP                            = "OUTPUT_DOMAINID_USAGE_TIP"
    MSG_LANG_USAGE_TIP                                       = "LANG_USAGE_TIP"
    MSG_SECURITY_TOKEN_USAGE_TIP                             = "SECURITY_TOKEN_USAGE_TIP"
    MSG_X_AUTH_TOKEN_USAGE_TIP                               = "X_AUTH_TOKEN_USAGE_TIP"
    MSG_READ_TIMEOUT_USAGE_TIP                               = "READ_TIMEOUT_USAGE_TIP"
    MSG_CONNECT_TIMEOUT_USAGE_TIP                            = "CONNECT_TIMEOUT_USAGE_TIP"
    MSG_RETRY_COUNT_USAGE_TIP                                = "RETRY_COUNT_USAGE_TIP"
    MSG_DRYRUN_USAGE_TIP                                     = "DRYRUN_USAGE_TIP"
    MSG_SKIP_INVOKE_IN_DRYRUN_MODE_TIP                       = "SKIP_INVOKE_IN_DRYRUN_MODE_TIP"
    MSG_JSONINPUT_FILE_PARSE_ERROR                           = "JSONINPUT_FILE_PARSE_ERROR"
    MSG_PARAMETER_POSITION_WITH_CUSTOMIZE_CONFIRM_TIP        = "PARAMETER_POSITION_WITH_CUSTOMIZE_CONFIRM_TIP"
    MSG_PARAMETER_POSITION_CONFIRM_TIP                       = "PARAMETER_POSITION_CONFIRM_TIP"
    MSG_AVOID_INTERACTION_CHANGE_PARAM_TIP                   = "AVOID_INTERACTION_CHANGE_PARAM_TIP"
    MSG_AVOID_INTERACTION_ADD_PARAM_TIP                      = "AVOID_INTERACTION_ADD_PARAM_TIP"
    MSG_JSONINPUT_INVOKE_TIP                                 = "JSONINPUT_INVOKE_TIP"
    MSG_GET_API_REGION_LIST_ERROR                            = "GET_API_REGION_LIST_ERROR"
    MSG_GET_API_REGION_LIST_NULL                             = "GET_API_REGION_LIST_NULL"
    MSG_THE_LATEST_VERSION_TIP                               = "THE_LATEST_VERSION_TIP"
    MSG_THE_CURRENT_VERSION_TIP                              = "THE_CURRENT_VERSION_TIP"
    MSG_FIND_HCLOUD_ERROR                                    = "FIND_HCLOUD_ERROR"
    MSG_WAIT_COMMAND_COMPLETE_TIMEOUT_ERROR                  = "WAIT_COMMAND_COMPLETE_TIMEOUT_ERROR"
    MSG_CHECK_THE_COMMAND_STATUS_BY_JOB_ID_ERROR             = "CHECK_THE_COMMAND_STATUS_BY_JOB_ID_ERROR"
    MSG_PARSE_PATH_FAILED_ERROR                              = "PARSE_PATH_FAILED_ERROR"
    MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR                   = "JSON_OR_XML_PARSE_FAIL_PRINT_ERROR"
    MSG_JSON_JMESPATH_QUERY_PRINT_ERROR                      = "JSON_JMESPATH_QUERY_PRINT_ERROR"
    MSG_RELEASE_FILE_LOCK_FAILED_ERROR                       = "RELEASE_FILE_LOCK_FAILED_ERROR"
    MSG_OBS_SERVICE_CREDENTIAL_ERROR                         = "OBS_SERVICE_CREDENTIAL_ERROR"
    MSG_INVALID_AKSK_ERROR                                   = "INVALID_AKSK_ERROR"
    MSG_INVALID_PROFILE_VALUE_ERROR                          = "INVALID_PROFILE_VALUE_ERROR"
    MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP                    = "INPUT_RESERVED_PARAM_PRIORITY_TIP"
    MSG_PARAMETER_CONVERSION_ERROR                           = "PARAMETER_CONVERSION_ERROR"
    MSG_READ_TIMEOUT_TIP                                     = "READ_TIMEOUT_TIP"
    MSG_CONNECT_TIMEOUT_RETRY_ERROR                          = "CONNECT_TIMEOUT_RETRY_ERROR"
    MSG_INCORRECT_FILE_TYPE_ERROR                            = "INCORRECT_FILE_TYPE_ERROR"
    MSG_AKSK_OVERWRITE_TIP                                   = "AKSK_OVERWRITE_TIP"
    MSG_CONFIGURE_PARAM_ERROR                                = "CONFIGURE_PARAM_ERROR"
    MSG_PARAM_OUT_OF_RANGE_ERROR                             = "PARAM_OUT_OF_RANGE_ERROR"
    MSG_CONNECT_TIMEOUT_ERROR                                = "CONNECT_TIMEOUT_ERROR"
    MSG_INPUT_VALID_LOG_LEVEL_ERROR                          = "INPUT_VALID_LOG_LEVEL_ERROR"
    MSG_LOG_CONFIGURATION_NOTEXIST_ERROR                     = "LOG_CONFIGURATION_NOTEXIST_ERROR"
    MSG_LOG_HELP_TIP                                         = "LOG_HELP_TIP"
    MSG_LOG_SET_USAGE_TIP                                    = "LOG_SET_USAGE_TIP"
    MSG_LOG_LEVEL_USAGE_TIP                                  = "LOG_LEVEL_USAGE_TIP"
    MSG_LOG_MAX_FILE_SIZE_USAGE_TIP                          = "LOG_MAX_FILE_SIZE_USAGE_TIP"
    MSG_LOG_MAX_FILE_NUM_USAGE_TIP                           = "LOG_MAX_FILE_NUM_USAGE_TIP"
    MSG_LOG_RETENTION_PERIOD_USAGE_TIP                       = "LOG_RETENTION_PERIOD_USAGE_TIP"
    MSG_LOG_SHOW_USAGE_TIP                                   = "LOG_SHOW_USAGE_TIP"
    MSG_PARAM_SHOULD_BE_INT_ERROR                            = "PARAM_SHOULD_BE_INT_ERROR"
    MSG_WRITE_LOG_TO_FILE_ERROR                              = "WRITE_LOG_TO_FILE_ERROR"
    MSG_REMOVE_LOG_TO_FILE_ERROR                             = "REMOVE_LOG_TO_FILE_ERROR"
    MSG_READ_LOG_CONFIGURATION_PERMISSION_ERROR              = "READ_LOG_CONFIGURATION_PERMISSION_ERROR"
    MSG_READ_LOG_CONFIGURATION_OTHER_ERROR                   = "READ_LOG_CONFIGURATION_OTHER_ERROR"
    MSG_READ_LOG_CONFIGURATION_DIR_PERMISSION_ERROR          = "READ_LOG_CONFIGURATION_DIR_PERMISSION_ERROR"
    MSG_READ_LOG_CONFIGURATION_OVERSIZE_ERROR                = "READ_LOG_CONFIGURATION_OVERSIZE_ERROR"
    MSG_READ_LOG_CONFIGURATION_FORMAT_ERROR                  = "READ_LOG_CONFIGURATION_FORMAT_ERROR"
    MSG_WRITE_LOG_FILE_ERROR                                 = "WRITE_LOG_FILE_ERROR"
    MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS                     = "ERROR_CENTER_LINK_WITH_CODE_TIPS"
    MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS                  = "ERROR_CENTER_LINK_WITH_NO_CODE_TIPS"
    MSG_TABLE_OUTPUT_ERROR                                   = "TABLE_OUTPUT_ERROR"
    MSG_CHECK_SHA256_VALUE_TIP                               = "CHECK_SHA256_VALUE_TIP"
    MSG_GET_CURRENT_USER_HOME_ERROR                          = "GET_CURRENT_USER_HOME_ERROR"
    MSG_UPDATE_RESPONSE_FAILED_ERROR                         = "UPDATE_RESPONSE_FAILED_ERROR"
    MSG_UPDATE_DELETE_OLD_HCLOUD_FAILED                      = "UPDATE_DELETE_OLD_HCLOUD_FAILED"
    MSG_REQUEST_BODY_PARSE_ERROR                             = "REQUEST_BODY_PARSE_ERROR"
    MSG_XML_REQUEST_BODY_PARSE_UNKNOW_BODY_TYPE_ERROR        = "XML_REQUEST_BODY_PARSE_UNKNOW_BODY_TYPE_ERROR"
    MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR                    = "SET_CONFIGURE_CONTENT_PARAM_ERROR"
    MSG_SERVICE_RETRY_ERROR                                  = "SERVICE_RETRY_ERROR"
    MSG_SERVICE_HELP_TIP                                     = "SERVICE_HELP_TIP"
    MSG_API_HELP_TIP                                         = "API_HELP_TIP"
    MSG_SYSTEM_HELP_TIP                                      = "SYSTEM_HELP_TIP"
    MSG_CONFIGURE_INIT_TIP                                   = "CONFIGURE_INIT_TIP"
    MSG_MULTIPLE_VERSION_OPERATION_TIP                       = "MULTIPLE_VERSION_OPERATION_TIP"
    MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR                    = "OUTPUT_ROWS_PARAM_INCORRECT_ERROR"
    MSG_OUTPUT_ROWS_PARAM_NOT_ARRAY_ERROR                    = "OUTPUT_ROWS_PARAM_NOT_ARRAY_ERROR"
    MSG_UNSUPPORTED_PRINT_ERROR                              = "UNSUPPORTED_PRINT_ERROR"
    MSG_NOT_SPECIFY_COLUMN_FIELD_ERROR                       = "NOT_SPECIFY_COLUMN_FIELD_ERROR"
    MSG_NOT_ROOT_ELEMENT_ERROR                               = "NOT_ROOT_ELEMENT_ERROR"
    MSG_ROWS_PARAM_OUT_RANGE_ERROR                           = "ROWS_PARAM_OUT_RANGE_ERROR"
    MSG_OUTPUT_ROWS_EXPRESSION_ERROR                         = "OUTPUT_ROWS_EXPRESSION_ERROR"
    MSG_EMPTY_SLICE_ERROR                                    = "EMPTY_SLICE_ERROR"
    MSG_PARAM_INVALID_VALUE_ERROR                            = "PARAM_INVALID_VALUE_ERROR"
    MSG_ROWS_PARAM_INDEX_ERROR                               = "ROWS_PARAM_INDEX_ERROR"
    MSG_OUTPUT_ROWS_SYNTAX_ERROR                             = "OUTPUT_ROWS_SYNTAX_ERROR"
    MSG_OUTPUT_PARAM_INVAILD_ERROR                           = "OUTPUT_PARAM_INVAILD_ERROR"
    MSG_OUTPUT_ROWS_CN_COLON_ERROR                           = "OUTPUT_ROWS_CN_COLON_ERROR"
    MSG_OUTPUT_ROWS_BRACKET_ERROR                            = "OUTPUT_ROWS_BRACKET_ERROR"
    MSG_OUTPUT_ROWS_BRACKET_MISSING_ERROR                    = "OUTPUT_ROWS_BRACKET_MISSING_ERROR"
    MSG_OLD_INPUT_ROWS_SYNTAX_ERROR                          = "OLD_INPUT_ROWS_SYNTAX_ERROR"
    MSG_ROOT_ELEMENT_EXPLAIN_ERROR                           = "ROOT_ELEMENT_EXPLAIN_ERROR"
    MSG_INTERACTIVE_UNKNOWN_ERROR                            = "INTERACTIVE_UNKNOWN_ERROR"
    MSG_INTERACTIVE_UNKNOWN_COMMAND_ERROR                    = "INTERACTIVE_UNKNOWN_COMMAND_ERROR"
    MSG_INTERACTIVE_QUIT_TIPS                                = "INTERACTIVE_QUIT_TIPS"
    MSG_RESPONSE_FAILED_AND_STATUS_CODE_TIPS                 = "RESPONSE_FAILED_AND_STATUS_CODE_TIPS"
    MSG_UPGRADE_SUCCESS_IN_INTERACTIVE_MODE_TIPS             = "UPGRADE_SUCCESS_IN_INTERACTIVE_MODE_TIPS"
    MAG_JSONINPUT_PARAMETERS_PRECEDING_TIPS                  = "JSONINPUT_PARAMETERS_PRECEDING_TIPS"
    MSG_EXCHANGE_CURRENT_TOKEN_FAILED_TIP                    = "EXCHANGE_CURRENT_TOKEN_FAILED_TIP"
    MSG_GET_SERVER_METADATA_FROM_REMOTE_FAILED_TIP           = "GET_SERVER_METADATA_FROM_REMOTE_FAILED_TIP"
    MSG_GET_OPERATION_METADATA_FROM_REMOTE_FAILED_TIP        = "GET_OPERATION_METADATA_FROM_REMOTE_FAILED_TIP"
    MSG_GET_REGION_METADATA_FROM_REMOTE_FAILED_TIP           = "GET_REGION_METADATA_FROM_REMOTE_FAILED_TIP"
    MSG_GET_API_DETAIL_METADATA_FROM_REMOTE_FAILED_TIP       = "GET_API_DETAIL_METADATA_FROM_REMOTE_FAILED_TIP"
    MSG_CAN_UPDATE_TIP                                       = "CAN_UPDATE_TIP"
    MSG_GET_PROJECT_ID_FAILED                                = "GET_PROJECT_ID_FAILED"
    MSG_GET_DOMAIN_ID_FAILED                                 = "GET_DOMAIN_ID_FAILED"
    MSG_PARAM_VALUE_IS_EMPTY_ERROR                           = "PARAM_VALUE_IS_EMPTY_ERROR"
    MSG_CONFIGURE_INIT_FIRST_TIP                             = "CONFIGURE_INIT_FIRST_TIP"
    MSG_MORE_THAN_ONE_AUTH_TYPE_ERROR                        = "MORE_THAN_ONE_AUTH_TYPE_ERROR"
    MSG_TEMPLATE_HELP_TIP                                    = "TEMPLATE_HELP_TIP"
    MSG_TEMPLATE_LIST_USAGE_TIP                              = "TEMPLATE_LIST_USAGE_TIP"
    MSG_TEMPLATE_DOWNLOAD_USAGE_TIP                          = "TEMPLATE_DOWNLOAD_USAGE_TIP"
    MSG_TEMPLATE_ID_USAGE_TIP                                = "TEMPLATE_TEMPLATEID_USAGE_TIP"
    MSG_TEMPLATE_DOWNLOADPATH_USAGE_TIP                      = "TEMPLATE_TEMPLATEPATH_USAGE_TIP"
    MSG_TEMPLATE_LIST_ERROR                                  = "TEMPLATE_LIST_ERROR"
    MSG_TEMPLATE_LIST_OPENAPI_ERROR                          = "TEMPLATE_LIST_OPENAPI_ERROR"
    MSG_TEMPLATE_DOWNLOAD_ERROR                              = "TEMPLATE_DOWNLOAD_ERROR"
    MSG_TEMPLATE_DOWNLOAD_PATH_ERROR                         = "TEMPLATE_DOWNLOAD_PATH_ERROR"
    MSG_TEMPLATE_DOWNLOAD_INTERACTIVE_TIP                    = "TEMPLATE_DOWNLOAD_INTERACTIVE_TIP"
    MSG_TEMPLATE_DOWNLOAD_CANCEL_TIP                         = "TEMPLATE_DOWNLOAD_CANCEL_TIP"
    MSG_TEMPLATE_DOWNLOAD_SUCCESS_TIP                        = "TEMPLATE_DOWNLOAD_SUCCESS_TIP"
    MSG_NO_PUBLISHED_TEMPLATE_TIP                            = "NO_PUBLISHED_TEMPLATE_TIP"
    MSG_DOWNLOAD_TEMPLATE_PERMISSION_ERROR                   = "DOWNLOAD_TEMPLATE_PERMISSION_ERROR"
    MSG_DOWNLOAD_TEMPLATE_NO_SPACE_ERROR                     = "DOWNLOAD_TEMPLATE_NO_SPACE_ERROR"
    MSG_TEMPLATE_NOT_EXIST_ERROR                             = "DOWNLOAD_TEMPLATE_NOT_EXIST_ERROR"
    MSG_SPEIC_QUOTE_ERROR                                    = "SPEIC_QUOTE_ERROR"
)

func init() {
    paramDictCN()
    outPutParamDictCN()
    autoCompleteDictCN()
    updateDictCN()
    configDictCN()
    metaDictCN()
    fileReadAndWriteDictCN()
    usageDictCN()
    logDictCN()
    apiExplorerDictCN()
    openApiDictCN()
    otherDictCN()
    templateDictCN()
    paramDictEN()
    outPutParamDictEN()
    autoCompleteDictEN()
    updateDictEN()
    configDictEN()
    metaDictEN()
    fileReadAndWriteDictEN()
    usageDictEN()
    logDictEN()
    apiExplorerDictEN()
    openApiDictEN()
    otherDictEN()
    templateDictEN()
}

func GetMessage(msgCode string) (message string) {
    if strings.EqualFold(Language, LangCn) {
        message = dictCN[msgCode]
    } else if strings.EqualFold(Language, LangEn) {
        message = dictEN[msgCode]
    }
    return
}

func GetMessageWithOneParam(msgCode string, str string) string {
    return fmt.Sprintf(GetMessage(msgCode), str)
}

func GetMessageWithTwoParam(msgCode string, str1, str2 string) string {
    return fmt.Sprintf(GetMessage(msgCode), str1, str2)
}

func GetMessageWithThreeParam(msgCode string, str1, str2, str3 string) string {
    return fmt.Sprintf(GetMessage(msgCode), str1, str2, str3)
}

func GetMessageWithFourParam(msgCode string, str1, str2, str3, str4 string) string {
    return fmt.Sprintf(GetMessage(msgCode), str1, str2, str3, str4)
}

// Errorln 以 Error style 打印信息
func Errorln(a ...interface{}) {
    Error.Println(a...)
}

// Infoln 以 Info style 打印信息
func Infoln(a ...interface{}) {
    Info.Println(a...)
}

// Warnln 以 Warn style 打印信息
func Warnln(a ...interface{}) {
    Warn.Println(a...)
}

// Noteln 以 Note style 打印信息
func Noteln(a ...interface{}) {
    Note.Println(a...)
}

// 控制台日志打印标识
type ErrTag string

const (
    OpenApiError ErrTag = "[OPENAPI_ERROR]"
    CliError     ErrTag = "[CLI_ERROR]"
    UseError     ErrTag = "[USE_ERROR]"
)

// 错误日志分类打印
func (errTag ErrTag) Errorln(a interface{}) {
    defer func() {
        if r := recover(); r != nil {
            return
        }
    }()
    Error.Println(fmt.Sprint(errTag, a))
}

// 错误日志加标签分类
func (errTag ErrTag) FormatError(a interface{}) error {
    return errors.New(fmt.Sprint(errTag, a))
}

// 以流的形式打印Warn日志
func WarnWrite(write io.Writer, a ...interface{}) {
    if IsWindows() {
        Warnln(a...)
    } else {
        fmt.Fprintf(write, "%s\n", color.New(color.OpBold, color.FgYellow).Sprint(a...))
    }
}

// 以流的形式打印Note日志
func NoteWrite(write io.Writer, a ...interface{}) {
    if IsWindows() {
        Noteln(a...)
    } else {
        fmt.Fprintf(write, "%s\n", color.New(color.OpBold, color.FgLightCyan).Sprint(a...))
    }
}

// 以流的形式打印Info日志
func InfoWrite(write io.Writer, a ...interface{}) {
    if IsWindows() {
        Infoln(a...)
    } else {
        fmt.Fprintf(write, "%s\n", color.New(color.OpBold, color.FgGreen).Sprint(a...))
    }
}

func DebugAndLog(str string) {
    CLIDebug(str)
    CliLogError(str)
}
