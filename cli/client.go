// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "crypto/tls"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net"
    "net/http"
    "net/http/cookiejar"
    "os"
    "regexp"
    "strconv"
    "strings"
    "time"
)

func BuildHttpClient(needCheckSkip bool, readTimeout, connectTimeout time.Duration) (*http.Client, error) {
    confirmAccessToNetwork()
    tlsClientConfig := &tls.Config{MinVersion: tls.VersionTLS12, MaxVersion: tls.VersionTLS13}
    skipFlag := util.InnerFlag
    if needCheckSkip {
        var err error
        skipFlag, err = verificationSkipSecureVerify()
        if err != nil {
            if ClientSkipSecureVerify.command.isAutoComplete {
                return nil, err
            } else if util.InteractiveMode {
                panic(err)
            } else {
                util.Errorln(err.Error())
                os.Exit(0)
            }
        }
    }
    if skipFlag {
        tlsClientConfig = &tls.Config{InsecureSkipVerify: true}
    }
    if util.InnerFlag {
        client := &http.Client{
            Timeout: readTimeout,
            Transport: &http.Transport{
                DialContext: (&net.Dialer{
                    // 拨号等待连接完成的最大时间，零表示没有超时
                    Timeout: connectTimeout,
                }).DialContext,
                TLSClientConfig: tlsClientConfig,
            },
        }
        return client, nil
    }
    jar, err := cookiejar.New(nil)
    if err != nil {
        return nil, util.CliError.FormatError(err.Error())
    }
    return setClient(tlsClientConfig, readTimeout, connectTimeout, jar), nil
}

func verificationSkipSecureVerify() (bool, error) {
    if ClientSkipSecureVerify == nil || ClientSkipSecureVerify.command == nil {
        return util.InnerFlag, nil
    }
    if ClientSkipSecureVerify.isHandled {
        return ClientSkipSecureVerify.isSkipSecureVerify, nil
    }
    ClientSkipSecureVerify.isHandled = true
    if ClientSkipSecureVerify.skipSecureVerifyParam != nil {
        if ClientSkipSecureVerify.skipSecureVerifyParam.Value == config.TrueStr {
            skipValue, err := config.AskSkipSecureVerify(false)
            if err != nil {
                return false, util.UseError.FormatError(err.Error())
            }
            ClientSkipSecureVerify.isSkipSecureVerify = skipValue
            if skipValue {
                recordSkipLog()
            }
        } else {
            ClientSkipSecureVerify.isSkipSecureVerify = false
        }
        return ClientSkipSecureVerify.isSkipSecureVerify, nil
    }
    if ClientSkipSecureVerify.command.customProfile == nil {
        noConfig, err := setProfileForCommandByParam()
        if err != nil {
            if noConfig {
                ClientSkipSecureVerify.isSkipSecureVerify = util.InnerFlag
                return ClientSkipSecureVerify.isSkipSecureVerify, nil
            }
            return false, err
        }
    }
    ClientSkipSecureVerify.isSkipSecureVerify = ClientSkipSecureVerify.command.customProfile.SkipSecureVerify == config.TrueStr
    return ClientSkipSecureVerify.isSkipSecureVerify, nil
}

// 跳过证书时，记录日志
func recordSkipLog() {
    tempCommand := ClientSkipSecureVerify.command
    if tempCommand == nil {
        return
    }
    if tempCommand.service == util.NullString || tempCommand.service == templateOperate || tempCommand.service == updateOperate {
        util.CliLogError(util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_LOG_FOR_COMMAND))
    } else if tempCommand.operation == util.NullString {
        util.CliLogError(util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_LOG_WITH_SERVICE, tempCommand.service))
    } else {
        util.CliLogError(util.GetMessageWithTwoParam(util.MSG_SKIP_SECURE_VERIFY_LOG_WITH_SERVICE_AND_API, tempCommand.service, tempCommand.operation))
    }
}

// 通过profile以及cli-profile参数给command的customProfile属性赋值
func setProfileForCommandByParam() (bool, error) {
    var profileKey string
    var profileValue *meta.UserParamValue
    if !ClientSkipSecureVerify.command.isAutoComplete {
        promptProfilePriority(ClientSkipSecureVerify)
    }
    if ClientSkipSecureVerify.cliProfileParam != nil {
        profileKey = config.ProfileFieldWithCli
        profileValue = ClientSkipSecureVerify.cliProfileParam
    } else if ClientSkipSecureVerify.profileParam != nil {
        profileKey = config.ProfileField
        profileValue = ClientSkipSecureVerify.profileParam
    }
    var err error
    var profile config.Profile
    if profileKey == util.NullString || profileValue == nil {
        profile, err = config.LoadCurrentProfile()
        if err != nil {
            // 此处的true标识未设置配置项
            return config.NoConfigExistError(err.Error()), err
        }
    } else {
        profile, err = getApiCommandCustomProfileByParam(profileKey, *ClientSkipSecureVerify.command, profileValue)
        if err != nil {
            return false, err
        }
    }
    ClientSkipSecureVerify.command.customProfile = &profile
    return false, nil
}

// 判断是否需要提示cli-profile优先
func promptProfilePriority(ClientSkipSecureVerify *SkipSecureVerify) {
    if ClientSkipSecureVerify.cliProfileParam != nil && ClientSkipSecureVerify.profileParam != nil && ClientSkipSecureVerify.profileParam.ParamType != meta.ApiTypeParam {
        util.Warnln(util.GetMessageWithThreeParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP, config.ProfileFieldWithCli, config.ProfileField, config.ProfileFieldWithCli))
        ClientSkipSecureVerify.profileParam.ParamType = meta.ApiTypeParam
    }
}

func setClient(tlsClientConfig *tls.Config, readTimeout, connectTimeout time.Duration, jar *cookiejar.Jar) *http.Client {
    return &http.Client{
        // 指定此客户端请求的时间限制。超时包括连接时间、任何重定向和读取响应正文。零表示没有超时
        Timeout: readTimeout,
        Transport: &http.Transport{
            Proxy: http.ProxyFromEnvironment,
            DialContext: (&net.Dialer{
                // 拨号等待连接完成的最大时间，零表示没有超时
                Timeout: connectTimeout,
                // 指定活动网络连接的保活探测间隔。如果为零，则使用默认值（当前为15秒）发送保活探测（如果协议和操作系统支持）。
                KeepAlive: 30 * time.Second,
                DualStack: true,
            }).DialContext,
            ForceAttemptHTTP2: true,
            MaxIdleConns:      100,
            // 空闲（保持活动）连接在关闭它之前保持空闲的最长时间。
            IdleConnTimeout: 90 * time.Second,
            // 等待TLS握手的最大时长，零表示没有超时
            TLSHandshakeTimeout: 10 * time.Second,
            // 指定在请求具有“Expect: 100-continue”标头时，在完全写入请求标头后等待服务器的第一个响应标头的时间量。零表示没有超时，并导致立即发送正文，而无需等待服务器批准。此时间不包括发送请求头的时间。
            ExpectContinueTimeout: 1 * time.Second,
            TLSClientConfig:       tlsClientConfig,
        },
        Jar: jar,
    }
}

func sendSimpleRequest(request *http.Request, readTimeout, connectTimeout time.Duration, needCheckSkip bool) (*http.Response, error) {
    client, err := BuildHttpClient(needCheckSkip, readTimeout, connectTimeout)
    if err != nil {
        return nil, err
    }
    request.Header.Add(config.UserAgentKey, getUserAgentValue())
    return client.Do(request)
}

func getUserAgentValue() string {
    if util.CheckCloudShell() {
        return fmt.Sprintf(config.UserAgentCloudShell, config.GetVersion())
    }
    return fmt.Sprintf(config.UserAgentHcloud, config.GetVersion())
}

func sendRequest(request *http.Request, retryCount int) (*http.Response, error) {
    var isTargetApi bool
    if retryCount != -1 {
        isTargetApi = true
    } else {
        retryCount = 0
    }
    request.Header.Add(config.UserAgentKey, getUserAgentValue())
    client, err := BuildHttpClient(true, config.TimeoutMap[config.ReadTimeout], config.TimeoutMap[config.ConnectTimeout])
    if err != nil {
        return nil, err
    }
    for i := 0; i < retryCount+1; i++ {
        response, err := client.Do(request)
        if err != nil {
            util.CliLogError(getMaskingIpData(err.Error()))
            if strings.Contains(err.Error(), "No connection") || strings.Contains(err.Error(), "i/o timeout") {
                continue
            } else if strings.Contains(err.Error(), "Client.Timeout") {
                return response, util.UseError.FormatError(util.GetMessage(util.MSG_READ_TIMEOUT_TIP))
            } else {
                return response, util.OpenApiError.FormatError(getMaskingIpData(err.Error()))
            }
        } else if response != nil && isConnectError(response.StatusCode) {
            util.CliLogError(fmt.Sprintf("%s %s: API response status code is %v", request.Method, request.URL.String(), response.Status))
            if i < retryCount {
                continue
            }
            if isTargetApi {
                return nil, util.OpenApiError.FormatError(util.GetMessageWithThreeParam(util.MSG_SERVICE_RETRY_ERROR,
                    strconv.Itoa(i+1), strconv.Itoa(i), response.Status))
            }
        }
        return response, nil
    }
    if isTargetApi {
        return nil, util.OpenApiError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_RETRY_ERROR,
            strconv.Itoa(retryCount+1), strconv.Itoa(retryCount)))
    }
    return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_CONNECT_TIMEOUT_ERROR))
}

func isConnectError(statusCode int) bool {
    return statusCode == 503
}

// 对调用API返回的错误信息中的IP地址脱敏
func getMaskingIpData(message string) string {
    ipv4Exp := "(2(5[0-5]|[0-4]\\d)|[0-1]?\\d{1,2})(\\.(2(5[0-5]|[0-4]\\d)|[0-1]?\\d{1,2})){3}"
    ipv6Exp := "([\\da-fA-F]{1,4})(:([\\da-fA-F]{1,4})){7}"
    ipv4Compile, err := regexp.Compile(ipv4Exp)
    if err != nil {
        ipv6Compile, err := regexp.Compile(ipv6Exp)
        if err != nil {
            return message
        }
        return string(ipv6Compile.ReplaceAll([]byte(message), []byte("*:*:*:*:*:*:*:*")))
    }
    replacedIpv4 := ipv4Compile.ReplaceAll([]byte(message), []byte("*.*.*.*"))
    ipv6Compile, err := regexp.Compile(ipv6Exp)
    if err != nil {
        return string(replacedIpv4)
    }
    return string(ipv6Compile.ReplaceAll(replacedIpv4, []byte("*:*:*:*:*:*:*:*")))
}

// 首次联网前确认
func confirmAccessToNetwork() {
    if !util.CheckCloudShell() && isFirstConnectNetwork() {
        // 若是国际化环境,不上报用户信息，不提示将会记录访问时间
        if internationalFlag == config.TrueStr {
            util.WarnWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_FIRST_TIME_NETWORK_PROMPT_INTL_TIP, baseDomain))
        } else {
            util.WarnWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_FIRST_TIME_NETWORK_PROMPT_CH_TIP, baseDomain))
        }
        if !isConnectNetwork() {
            os.Exit(0)
        }
    }
}