// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"bufio"
	"bytes"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
	"os"
	"strings"
)

type Conf struct {
	Configuration *configuration
	CustomProfile *Profile
	GetErr        error
}

// 在Conf中获取configuration对象
func (conf *Conf) GetConfiguration() (*configuration, error) {
	if conf.GetErr != nil {
		return nil, conf.GetErr
	}
	if conf.Configuration == nil {
		return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	}
	return conf.Configuration, nil
}

// 在Conf中获取指定name的profile信息，不存在时报错
func (conf *Conf) GetProfileByConf(name string) error {
	c, err := conf.GetConfiguration()
	if err != nil {
		return err
	}
	if name == util.NullString {
		name = c.CurrentProfile
	}
	profile, ok := c.GetProfile(name)
	if !ok {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, name))
	}
	conf.CustomProfile = &profile
	return nil
}

// 加载当前的profile信息
func (conf *Conf) LoadCurrentProfile() error {
	c, err := conf.GetConfiguration()
	if err != nil {
		return err
	}
	if len(c.Profiles) == 0 {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName))
	}
	profile, ok := c.GetProfile(c.CurrentProfile)
	if !ok {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, c.CurrentProfile, util.CliShortName))
	}
	conf.CustomProfile = &profile
	return nil
}

// 根据用户输入信息获取SSO Profile，并赋值SSO相关参数值
func (conf *Conf) GetSsoProfile(paramMap meta.InputParams) (*Profile, error) {
	var err error
	var p Profile
	var isProfileExit bool
	conf.Configuration, err = conf.GetConfiguration()
	if err != nil {
		if NoConfigExistError(err.Error()) {
			conf.Configuration, err = CreateConfiguration()
		}
	}
	if err != nil {
		return nil, err
	}
	profileKey, profileName := GetReservedParamValue(paramMap, ProfileField)
	if profileKey != util.NullString {
		p, isProfileExit = conf.Configuration.GetProfile(profileName.Value)
		if !isProfileExit {
			return nil, util.UseTagError(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))
		}
		if p.AuthMode != meta.Sso {
			return nil, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_MODE_WRONG_ERROR, profileKey, string(p.AuthMode)))
		}
	} else {
		p, err = conf.interactBuildSsoProfile()
		if err != nil {
			return nil, err
		}
	}
	// configure sso 命令在之前已经处理过cli-skip-secure-verify参数，此处不再交互
	ssvParamKey, ssvParamValue := GetReservedParamValue(paramMap, SkipSecureVerify)
	err = p.SetSkpSecureVerify(ssvParamKey, ssvParamValue.Value, false)
	if err != nil {
		return nil, util.UseTagError(err)
	}
	p.ConnectTimeout = int(TimeoutMap[ConnectTimeout].Seconds())
	p.ReadTimeout = int(TimeoutMap[ReadTimeout].Seconds())
	return &p, p.IsValid()
}

func (conf *Conf) interactBuildSsoProfile() (Profile, error) {
	var err error
	var p Profile
	var isProfileExit bool
	// 限制修改配置项名称次数
	var name, url, ssoRegion, region, isReWrite, scope []byte
	for i := 0; i < 5; i++ {
		name, err = getSsoParam("SSO profile name", "Input SSO profile name [required]:  ", true)
		p, isProfileExit = conf.Configuration.GetProfile(string(name))
		// 校验配置项是否为sso
		if isProfileExit && p.AuthMode != meta.Sso {
			util.InteractWithOutLineWrap(util.GetMessageWithTwoParam(util.MSG_PROFILE_MODE_WRONG_TIPS, string(p.AuthMode), string(name)))
			if isReWrite, _, err = bufio.NewReader(os.Stdin).ReadLine(); err != nil {
				return p, util.UseTagError(err)
			}
			if strings.EqualFold(string(isReWrite), "N") {
				continue
			}
		}
		break
	}
	if err != nil {
		return p, err
	}
	p.AuthMode = meta.Sso
	url, err = getSsoParam("SSO start URL", "Input SSO start URL [required]:  ", true)
	if err != nil {
		return p, err
	}
	ssoRegion, err = getSsoParam("SSO region", "Input SSO region [required]:  ", true)
	if err != nil {
		return p, err
	}
	scope, err = getSsoParam("SSO registration scopes", "Input SSO registration scopes:  ", false)
	if err != nil {
		return p, err
	}
	region, err = getSsoParam("Region", "Input Region:  ", false)
	if err != nil {
		return p, err
	}
	p.SsoParam = &SsoParam{
		StartUrl:  string(bytes.TrimSpace(url)),
		SsoRegion: string(bytes.TrimSpace(ssoRegion)),
		Scope:     string(bytes.TrimSpace(scope))}
	p.SsoAuth = &SsoAuth{ClientIdAndSecret: &ClientIdAndSecret{}, AccessTokenResult: &AccessTokenResult{}}
	p.setRegion(string(region))
	return p, nil
}

func getSsoParam(paramKey, paramMsg string, required bool) ([]byte, error) {
	util.InfoWithOutLineWrap("? ")
	util.AskWithOutLineWrap(paramMsg)
	var value []byte
	var err error
	if value, _, err = bufio.NewReader(os.Stdin).ReadLine(); err != nil {
		return value, util.UseTagError(err)
	}
	value = bytes.TrimSpace(value)
	if !required {
		return value, nil
	}
	if len(value) == 0 {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey)))
	} else {
		return value, nil
	}
	util.InfoWithOutLineWrap("? ")
	util.AskWithOutLineWrap(paramMsg)
	if value, _, err = bufio.NewReader(os.Stdin).ReadLine(); err != nil {
		return value, util.UseTagError(err)
	}
	value = bytes.TrimSpace(value)
	if len(value) == 0 {
		return value, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
	}
	return value, nil
}

// 增加或修改配置信息
func (conf *Conf) SetConfigure(paramMap meta.InputParams) {
	if _, customFlagValue := GetReservedParamValue(paramMap, CustomFlag); customFlagValue.Value == util.TrueStr {
		if util.InteractiveMode {
			util.Errorln(util.UseTagError(util.GetMessage(util.MSG_COMMAND_CAN_NOT_EXECUTE_IN_INTERACTIVE_MODE_ERROR)))
			return
		}
		setCustomParam(conf, paramMap)
		return
	}

	if err := conf.setProfileContent(paramMap); err != nil {
		util.Errorln(err)
	}
}

// 分为新建profile和修改profile
func (conf *Conf) setProfileContent(paramMap meta.InputParams) error {
	if conf.GetErr != nil {
		if NoConfigExistError(conf.GetErr.Error()) {
			if conf.Configuration, conf.GetErr = createConfigureByParam(paramMap); conf.GetErr != nil {
				return util.CliTagError(conf.GetErr)
			}
		} else {
			util.CLIDebug("Failed to obtain configuration file to modify.")
			return conf.GetErr
		}
	}
	_, profileName := GetReservedParamValue(paramMap, ProfileField)
	confirmContinue, err := continueInCloudShell(conf, profileName.Value)
	if err != nil {
		return err
	}
	if !confirmContinue {
		util.Infoln(util.GetMessage(util.MSG_CANCELED_SET_DEFAULT_PROFILE))
		util.CliLogInfo(util.GetMessage(util.MSG_CANCELED_SET_DEFAULT_PROFILE))
		return nil
	}
	if err = ModifyAndSaveConfiguration(conf.Configuration, profileName.Value, paramMap); err != nil {
		return err
	}
	util.Infoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
	util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
	return nil
}

// 删除指定配置项或其custom参数
func (conf *Conf) DeleteConfigure(paramMap meta.InputParams) {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	profileKey, profileName := GetReservedParamValue(paramMap, ProfileField)
	if profileKey == util.NullString {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, ProfileFieldWithCli)))
		return
	}
	// 若该profile不存在，直接返回，并且输出提示信息，该profile不存在
	if conf.Configuration.getProfileIndex(profileName.Value) == IndexInitValue {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))
		return
	}
	_, customFlag := GetReservedParamValue(paramMap, CustomFlag)
	customParamKey, customParamValue := GetReservedParamValue(paramMap, CustomKey)
	if customFlag.Value == util.TrueStr || customParamKey != util.NullString {
		deleteProfileCustomParam(conf.Configuration, profileName.Value, customParamValue.Value)
		return
	}
	// CloudShell场景下删除'default'配置项时进行确认
	if !util.IsMutual && profileName.Value == DefaultProfile && util.CheckCloudShell() {
		util.InteractWithOutLineWrap(util.GetMessage(util.MSG_DELETE_DEFAULT_PROFILE_IN_CLOUDSHELL_TIPS))
		flag, err := util.ReadUserConfirm()
		if err != nil {
			util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER)))
			return
		}
		if !flag {
			util.Infoln(util.GetMessage(util.MSG_CANCELED_DELETE_DEFAULT_PROFILE))
			util.CliLogInfo(util.GetMessage(util.MSG_CANCELED_DELETE_DEFAULT_PROFILE))
			return
		}
	}
	util.IsMutual = false
	deleteProfile(conf.Configuration, profileName.Value)
}

// 查看配置项
func (conf *Conf) ShowConfigure(paramMap meta.InputParams, write io.Writer) {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	var getCurrentProfile bool
	profileKey, profileName := GetReservedParamValue(paramMap, ProfileField)
	if profileKey == util.NullString {
		getCurrentProfile = true
		profileName.Value = conf.Configuration.CurrentProfile
	}
	profile, ok := conf.Configuration.GetProfile(profileName.Value)
	if !ok {
		if getCurrentProfile {
			util.Errorln(util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, profileName.Value, util.CliShortName)))
		} else {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))
		}
		return
	}
	var err error
	_, customFlagValue := GetReservedParamValue(paramMap, CustomFlag)
	if customFlagValue.Value == util.TrueStr {
		err = processSensitiveCustomValue(&profile)
	} else {
		profile.CustomParam = nil
		err = processSensitiveValue(&profile)
	}
	if err != nil {
		util.Errorln(util.CliTagError(err))
		return
	}
	var jsonStr []byte
	if customFlagValue.Value == util.TrueStr {
		jsonStr, err = getJsonByte(profile.CustomParam)
	} else {
		jsonStr, err = getJsonByte(profile)
	}
	if err != nil {
		util.CLIDebug("Failed to marshal profile. Cause: " + err.Error())
		util.Errorln(util.CliTagError(err))
		return
	}
	configCmdOutput(paramMap, write, string(jsonStr))
}

// 配置项列表查询
func (conf *Conf) ListConfigure(paramMap meta.InputParams, write io.Writer) {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	profiles := conf.Configuration.Profiles
	var customsConfig CustomsConfig
	var err error
	_, customFlagValue := GetReservedParamValue(paramMap, CustomFlag)
	if customFlagValue.Value == util.TrueStr {
		customsConfig = CustomsConfig{CurrentProfile: conf.Configuration.CurrentProfile, CustomList: []CustomList{}}
		for i := range profiles {
			profiles[i].config = conf.Configuration
			err = processSensitiveCustomValue(&profiles[i])
			if err != nil {
				util.Errorln(util.CliTagError(err))
				return
			}
			customsConfig.CustomList = append(customsConfig.CustomList, CustomList{ProfileName: profiles[i].ProfileName,
				Customs: profiles[i].CustomParam})
		}
	} else {
		for i := range profiles {
			profiles[i].config = conf.Configuration
			profiles[i].CustomParam = nil
			err = processSensitiveValue(&profiles[i])
			if err != nil {
				util.Errorln(util.CliTagError(err))
				return
			}
		}
	}
	var jsonStr []byte
	if customFlagValue.Value == util.TrueStr {
		jsonStr, err = getJsonByte(customsConfig)
	} else {
		conf.Configuration.Crypter = util.NullString
		conf.Configuration.Nonce = util.NullString
		if !util.IsElemInSlice(util.Station, util.SupportGMStation) {
			conf.Configuration.LocalDea = util.UnknownDea
		}
		jsonStr, err = getJsonByte(conf.Configuration)
	}
	if err != nil {
		util.CLIDebug("Failed to marshal the configuration: " + err.Error())
		util.Errorln(util.CliTagError(err))
	}
	configCmdOutput(paramMap, write, string(jsonStr))
}

// 检查配置文件格式是否正确
func (conf *Conf) CheckConfigureFormat() {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	util.Infoln(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
	util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
}
