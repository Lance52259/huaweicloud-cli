// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"crypto/tls"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"net"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"
)

func (s *SkipSecureVerify) SetIsSkipSecureVerify(flag bool) {
	s.isSkipSecureVerify = flag
}

func BuildHttpClient(readTimeout, connectTimeout time.Duration) (*http.Client, error) {
	tlsClientConfig := &tls.Config{MinVersion: tls.VersionTLS12, MaxVersion: tls.VersionTLS13}
	if ClientSkipSecureVerify == nil {
		if util.IsBetaEnv() {
			tlsClientConfig = &tls.Config{InsecureSkipVerify: true}
		}
	} else if ClientSkipSecureVerify.isSkipSecureVerify {
		tlsClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	if util.IsBetaEnv() {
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
		return nil, util.CliTagError(err)
	}
	return setClient(tlsClientConfig, readTimeout, connectTimeout, jar), nil
}

func verificationSkipSecureVerify() (bool, error) {
	if ClientSkipSecureVerify == nil || ClientSkipSecureVerify.command == nil {
		return util.IsBetaEnv(), nil
	}
	if ClientSkipSecureVerify.isHandled {
		return ClientSkipSecureVerify.isSkipSecureVerify, nil
	}
	ClientSkipSecureVerify.isHandled = true
	if ClientSkipSecureVerify.skipSecureVerifyParam != nil {
		if ClientSkipSecureVerify.skipSecureVerifyParam.Value == util.TrueStr {
			skipValue, err := config.AskSkipSecureVerify(false)
			if err != nil {
				return util.IsBetaEnv(), util.UseTagError(err)
			}
			ClientSkipSecureVerify.SetIsSkipSecureVerify(skipValue)
			if skipValue {
				recordSkipLog()
			}
		} else {
			ClientSkipSecureVerify.SetIsSkipSecureVerify(false)
		}
		return ClientSkipSecureVerify.isSkipSecureVerify, nil
	}
	if ClientSkipSecureVerify.command.Conf.CustomProfile == nil {
		noConfig, err := setProfileForCommandByParam()
		if err != nil {
			if noConfig {
				ClientSkipSecureVerify.isSkipSecureVerify = util.IsBetaEnv()
				return ClientSkipSecureVerify.isSkipSecureVerify, nil
			}
			return util.IsBetaEnv(), err
		}
	}
	ClientSkipSecureVerify.isSkipSecureVerify = ClientSkipSecureVerify.command.Conf.CustomProfile.SkipSecureVerify == util.TrueStr
	return ClientSkipSecureVerify.isSkipSecureVerify, nil
}

// 跳过证书时，记录日志
func recordSkipLog() {
	tempCommand := ClientSkipSecureVerify.command
	if tempCommand == nil {
		return
	}
	if tempCommand.Service == util.NullString || tempCommand.Service == TemplateOperate || tempCommand.Service == UpdateOperate {
		util.CliLogError(util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_LOG_FOR_COMMAND))
	} else if tempCommand.Operation == util.NullString {
		util.CliLogError(util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_LOG_WITH_SERVICE, tempCommand.Service))
	} else {
		util.CliLogError(util.GetMessageWithTwoParam(util.MSG_SKIP_SECURE_VERIFY_LOG_WITH_SERVICE_AND_API, tempCommand.Service, tempCommand.Operation))
	}
}

// 通过profile以及cli-profile参数给command的customProfile属性赋值
func setProfileForCommandByParam() (bool, error) {
	var profileKey string
	var profileValue *meta.UserParamValue
	if !ClientSkipSecureVerify.command.IsAutoComplete {
		promptProfilePriority()
	}
	if ClientSkipSecureVerify.cliProfileParam != nil {
		profileKey = config.ProfileFieldWithCli
		profileValue = ClientSkipSecureVerify.cliProfileParam
	} else if ClientSkipSecureVerify.profileParam != nil {
		profileKey = config.ProfileField
		profileValue = ClientSkipSecureVerify.profileParam
	}
	if profileKey == util.NullString || profileValue == nil {
		err := config.LoadCurrentProfile(ClientSkipSecureVerify.command.Conf)
		if err != nil {
			// 此处的true标识未设置配置项
			return config.NoConfigExistError(err.Error()), err
		}
	} else {
		err := ClientSkipSecureVerify.command.GetApiCommandCustomProfileByParam(profileValue, profileKey)
		if err != nil {
			return false, err
		}
	}
	return false, nil
}

// 判断是否需要提示cli-profile优先
func promptProfilePriority() {
	if ClientSkipSecureVerify.cliProfileParam != nil && ClientSkipSecureVerify.profileParam != nil &&
		ClientSkipSecureVerify.profileParam.ParamType != meta.ApiTypeParam {
		util.Warnln(util.GetMessageWithFourParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP, config.ProfileFieldWithCli, config.ProfileField, config.ProfileFieldWithCli, util.CliName))
		ClientSkipSecureVerify.profileParam.ParamType = meta.ApiTypeParam
	}
}

func BuildSkipSecureVerify(command *Command, inputCmd meta.UserParams) error {
	var err error
	ClientSkipSecureVerify = &SkipSecureVerify{command: command}
	if !command.IsAutoComplete {
		if skipSecureVerifyValue, ok := inputCmd[config.SkipSecureVerify]; ok {
			ClientSkipSecureVerify.skipSecureVerifyParam = skipSecureVerifyValue
			delete(inputCmd, config.SkipSecureVerify)
		}
	}

	if profileValue, ok := inputCmd[config.ProfileField]; ok {
		ClientSkipSecureVerify.profileParam = profileValue
	}
	if cliProfileValue, ok := inputCmd[config.ProfileFieldWithCli]; ok {
		ClientSkipSecureVerify.cliProfileParam = cliProfileValue
	}

	if ClientSkipSecureVerify.skipSecureVerifyParam != nil {
		if ClientSkipSecureVerify.skipSecureVerifyParam != nil {
			if err = setSkipSecureVerify(ClientSkipSecureVerify); err != nil {
				return err
			}
		}
	}
	ClientSkipSecureVerify.isSkipSecureVerify, err = verificationSkipSecureVerify()
	return err
}

func setSkipSecureVerify(ClientSkipSecureVerify *SkipSecureVerify) error {
	skipParam := ClientSkipSecureVerify.skipSecureVerifyParam
	if skipParam.IsCustom && !skipParam.HasParsed {
		if ClientSkipSecureVerify.command.Conf.CustomProfile == nil {
			_, err := setProfileForCommandByParam()
			if err != nil {
				return util.ResetErrorMessage(err, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, config.SkipSecureVerify, err.Error()))
			}
		}
		err := config.GetCustomParamValue(*(ClientSkipSecureVerify.command.Conf.CustomProfile), config.SkipSecureVerify, skipParam)
		if err != nil {
			return err
		}
		skipParam.HasParsed = true
	}
	if !util.IsElemInSlice(skipParam.Value, config.BoolValueList) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, config.SkipSecureVerify, util.LeftBracket+strings.Join(config.BoolValueList, util.VerticalLine)+util.RightBracket))
	}
	return nil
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

func isConnectError(statusCode int) bool {
	return statusCode == 503
}
