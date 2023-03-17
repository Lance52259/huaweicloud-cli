// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"bytes"
	"errors"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io/ioutil"
	"os"
	"strings"
)

func (conf *Configuration) setLanguage(language string) {
	conf.Language = language
}

func (conf *Configuration) setOffline(offline string) {
	conf.Offline = offline
}

func (conf *Configuration) setCurrentProfile(CurrentProfile string) {
	conf.CurrentProfile = CurrentProfile
}

// 设置AgreePrivacy的值，并在值发生改变时记录日志
func (conf *Configuration) SetAgreePrivacy(agreePrivacy string) {
	if agreePrivacy == util.TrueStr && conf.AgreePrivacy != util.TrueStr {
		util.CliLogError(util.GetMessage(util.MSG_AGREE_PRIVACY_STATEMENT_TIP))
	} else if agreePrivacy == util.FalseStr && conf.AgreePrivacy == util.TrueStr {
		util.CliLogError(util.GetMessage(util.MSG_NOT_AGREE_PRIVACY_STATEMENT_TIP))
	}
	conf.AgreePrivacy = agreePrivacy
}

// 新增配置项时，若原参数中未指定cli-mode，则根据入参判断mode值
func autoSetMode(paramMap meta.InputParams, certMode meta.AuthMode) {
	modeKey, modeValue := GetReservedParamValue(paramMap, Mode)
	if modeKey == util.NullString {
		modeValue.Value = string(certMode)
		modeValue.HasParsed = true
		paramMap[ModeWithCli] = modeValue
	}
}

func setProfileValue(paramMap meta.InputParams, profile *Profile) error {
	_, profileName := GetReservedParamValue(paramMap, ProfileField)
	profile.setProfileName(profileName.Value)
	modeKey, modeValue := GetReservedParamValue(paramMap, Mode)
	if err := profile.SetAuthMode(modeKey, modeValue.Value); err != nil {
		return err
	}
	if err := setAuthParam(paramMap, profile); err != nil {
		return err
	}
	_, regionValue := GetReservedParamValue(paramMap, Region)
	profile.setRegion(regionValue.Value)

	retryCountParamKey, retryCountParamValue := GetReservedParamValue(paramMap, RetryCount)
	if err := profile.SetRetryCount(retryCountParamKey, retryCountParamValue); err != nil {
		return util.UseTagError(err)
	}

	ssvParamKey, ssvParamValue := GetReservedParamValue(paramMap, SkipSecureVerify)
	if err := profile.SetSkpSecureVerify(ssvParamKey, ssvParamValue.Value); err != nil {
		return util.UseTagError(err)
	}

	_, expiresAtParamValue := GetReservedParamValue(paramMap, expiresAt)
	profile.setExpiredTime(expiresAtParamValue.Value)

	readTimeoutKey, readTimeoutValue := GetReservedParamValue(paramMap, ReadTimeout)
	if err := profile.setReadTimeout(readTimeoutKey, readTimeoutValue.Value); err != nil {
		return util.UseTagError(err)
	}
	connectTimeoutKey, connectTimeoutValue := GetReservedParamValue(paramMap, ConnectTimeout)
	if err := profile.setConnectTimeout(connectTimeoutKey, connectTimeoutValue.Value); err != nil {
		return util.UseTagError(err)
	}

	systemProjectIdKey, systemProjectIdValue := GetReservedParamValue(paramMap, SystemProjectId)
	if err := profile.SetProjectId(systemProjectIdKey, systemProjectIdValue.Value); err != nil {
		return util.UseTagError(err)
	}

	if domainIdKey, domainIdValue := GetReservedParamValue(paramMap, DomainId); domainIdValue.Value != util.NullString {
		if profile.AuthMode != meta.AkSk {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_NOT_AKSK_DOMAINID_ERROR, domainIdKey, string(profile.AuthMode)))
		}
		if err := profile.SetDomainId(domainIdKey, domainIdValue.Value); err != nil {
			return util.UseTagError(err)
		}
	}

	return nil
}

func setAuthParam(paramMap meta.InputParams, profile *Profile) error {
	setAgAuthParam(paramMap, profile)
	err := SetAKSKAuthParam(paramMap, profile)
	if err != nil {
		return err
	}
	xAuthTokenKey, xAuthTokenValue := GetReservedParamValue(paramMap, XAuthToken)
	err = profile.SetEncryptToken(xAuthTokenKey, []byte(xAuthTokenValue.Value))
	if err != nil {
		return util.CliTagError(err)
	}
	return nil
}

// 向配置项中设置委托模式相关参数
func setAgAuthParam(paramMap meta.InputParams, profile *Profile) {
	_, agDomainId := GetReservedParamValue(paramMap, AgDomainId)
	_, agDomainName := GetReservedParamValue(paramMap, AgDomainName)
	_, agName := GetReservedParamValue(paramMap, AgName)
	_, sourceProfileValue := GetReservedParamValue(paramMap, SourceProfile)
	profile.setAgencyDelegating(agDomainId.Value, agDomainName.Value, agName.Value)
	profile.setSourceProfile(sourceProfileValue.Value)
}

// 向配置项中设置AKSK模式相关参数
func SetAKSKAuthParam(paramMap meta.InputParams, profile *Profile) error {
	akName, akValue := GetReservedParamValue(paramMap, AccessKey)
	skName, skValue := GetReservedParamValue(paramMap, SecretKey)
	if akName != util.NullString && skName != util.NullString {
		if err := checkOldAkSk([]byte(akValue.Value), []byte(skValue.Value), profile); err != nil {
			return util.CliTagError(err)
		}
		if err := profile.SetEncryptAkAndSk(akName, skName, []byte(akValue.Value), []byte(skValue.Value)); err != nil {
			return util.CliTagError(err)
		}
		stName, stValue := GetReservedParamValue(paramMap, SecurityToken)
		if err := profile.SetEncryptSecurityToken(stName, []byte(stValue.Value)); err != nil {
			return util.CliTagError(err)
		}
	}
	return nil
}

// 如果要修改AK/SK,需要校验之前的AK/SK参数
func checkOldAkSk(akValue, skValue []byte, profile *Profile) error {
	if len(profile.AccessKeyId) == 0 {
		return nil
	}
	ak, sk, err := profile.GetProfileEncryptAKSK()
	if err != nil {
		return err
	}
	if bytes.Equal(ak, akValue) && bytes.Equal(sk, skValue) {
		return nil
	}

	anonymizeAK := util.AnonymizePartial(ak)
	util.ClearByteMemory(ak, sk)
	util.Warnln(util.GetMessageWithOneParam(util.MSG_AKSK_OVERWRITE_TIP, anonymizeAK))
	return nil
}

// 写入配置文件到本地，并根据异常返回相应信息
func writeConfigureFileToLocal(filename string, data []byte, perm os.FileMode) error {
	err := ioutil.WriteFile(filename, data, perm)
	return handleErrorForWriteConfFile(err)
}

func handleErrorForWriteConfFile(err error) error {
	if err == nil {
		return nil
	}
	if os.IsPermission(err) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_OTHER_FILE_DIR_PERMISSION_ERROR, meta.RootPath))
	}
	if os.IsNotExist(err) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR, meta.RootPath))
	}
	if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR, meta.RootPath))
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR, err.Error()))
}

func saveConfiguration(configuration *Configuration) error {
	// 修改明文字段为密文
	ck, err := LoadCipherKey()
	if err != nil {
		return err
	}
	nonceStr := configuration.Nonce
	if nonceStr == util.NullString || nonceStr == util.Nonce {
		// 使用新的盐值加密AK、SK、Token信息
		if err := changeNonce(configuration); err != nil {
			return util.CliTagError(err)
		}
	}
	// 获取用于加密的根密钥
	nonceStr = configuration.Nonce
	rootCryptKey := util.CreateCryptKey(ck.roots, nonceStr)
	deCryptKey := configuration.Crypter
	cryptKey, err := getEncryptCryptKey([]byte(deCryptKey), []byte(rootCryptKey), []byte(nonceStr))
	if err != nil {
		util.CLIDebug("Failed to obtain message when saving configuration file.")
		return util.CliTagError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR))
	}
	configuration.Crypter = cryptKey
	configBytes, err := util.ToDefaultStyleByte(configuration)
	if err != nil {
		return util.CliTagError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_FORMAT_ERROR))
	}
	// 加密保存后，把其Crypter恢复，避免重复加密
	configuration.Crypter = deCryptKey
	err = ioutil.WriteFile(meta.ConfigPath, configBytes, 0600)
	return handleWriteErrorForSaveConf(err)
}

func handleWriteErrorForSaveConf(err error) error {
	if err == nil {
		return nil
	}
	if os.IsPermission(err) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR, meta.ConfigPath))
	}
	if os.IsNotExist(err) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR, meta.ConfigPath))
	}
	if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR, meta.ConfigPath))
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR, err.Error()))
}

// 增加或修改配置信息
func SetConfigure(conf *Conf, paramMap meta.InputParams) {
	if _, customFlagValue := GetReservedParamValue(paramMap, CustomFlag); customFlagValue.Value == util.TrueStr {
		if util.InteractiveMode {
			util.Warnln(util.GetMessage(util.MSG_INTER_COMMAND_CAN_NOT_EXECUTE_IN_INTER_MODE_ERROR))
			return
		}
		setCustomParam(conf, paramMap)
		return
	}

	if err := SetProfileContent(conf, paramMap); err != nil {
		util.Errorln(err)
	}
}

// 分为新建profile和修改profile
func SetProfileContent(conf *Conf, paramMap meta.InputParams) error {
	_, profileName := GetReservedParamValue(paramMap, ProfileField)
	if conf.ConfigureErr != nil {
		if NoConfigExistError(conf.ConfigureErr.Error()) {
			conf.Configuration, conf.ConfigureErr = CreateConfiguration()
			if conf.ConfigureErr != nil {
				return util.CliTagError(conf.ConfigureErr)
			}
		} else {
			util.CLIDebug("Failed to obtain configuration file to modify.")
			return conf.ConfigureErr
		}
	}
	confirmContinue, err := continueInCloudShell(conf, profileName.Value)
	if err != nil {
		return err
	}
	if !confirmContinue {
		util.Warnln(util.GetMessage(util.MSG_CANCELED_SET_DEFAULT_PROFILE))
		util.CliLogWarning(util.GetMessage(util.MSG_CANCELED_SET_DEFAULT_PROFILE))
		return nil
	}
	if err = ModifyAndSaveConfiguration(conf.Configuration, profileName.Value, paramMap); err != nil {
		return err
	}
	util.Infoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
	util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
	return nil
}

func continueInCloudShell(conf *Conf, profileName string) (bool, error) {
	// cloudshell场景下：①配置文件中有default配置项，命令中有profile或cli-profile且值为"default"；②配置文件中有default配置项，命令中无profile和cli-profile但是current profile是default
	hasDefaultProfileInCloudShell := util.CheckCloudShell() && conf.Configuration.getProfileIndex(DefaultProfile) != IndexInitValue
	isModifyDefaultProfile := profileName == DefaultProfile || (conf.Configuration.CurrentProfile == DefaultProfile && profileName == util.NullString)
	if !hasDefaultProfileInCloudShell || !isModifyDefaultProfile {
		return true, nil
	}
	if util.IsMutual {
		util.IsMutual = false
		return true, nil
	}
	util.WarnWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_SET_CLOUDSHELL))
	confirmContinue, err := util.ReadUserConfirm()
	if err != nil {
		err = util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER))
	}
	return confirmContinue, err
}

// 修改配置文件并保存
func ModifyAndSaveConfiguration(configuration *Configuration, profileName string, paramMap meta.InputParams) error {
	ModifyCommonConfig(configuration, paramMap)

	if len(paramMap) != 0 {
		if err := ModifyProfile(configuration, profileName, paramMap); err != nil {
			return err
		}
	}
	return saveConfiguration(configuration)
}

// 修改配置文件中的公共配置
func ModifyCommonConfig(configuration *Configuration, paramMap meta.InputParams) {
	langKey, langValue := GetReservedParamValue(paramMap, Lang)
	if langValue.Value != util.NullString {
		configuration.setLanguage(langValue.Value)
		delete(paramMap, langKey)
	}
	offlineKey, offlineValue := GetReservedParamValue(paramMap, Offline)
	if offlineValue.Value != util.NullString {
		configuration.setOffline(offlineValue.Value)
		delete(paramMap, offlineKey)
	}
	AgreePrivacyKey, AgreePrivacyValue := GetReservedParamValue(paramMap, AgreePrivacyStatement)
	if AgreePrivacyValue.Value != util.NullString {
		configuration.SetAgreePrivacy(AgreePrivacyValue.Value)
		delete(paramMap, AgreePrivacyKey)
	}
}

// 修改配置项
func ModifyProfile(configuration *Configuration, profileName string, paramMap meta.InputParams) error {
	if profileName == util.NullString {
		profileName = configuration.CurrentProfile
		if profileName == util.NullString {
			profileName = DefaultProfile
		}
	}

	profile, isExist := configuration.GetProfile(profileName)
	if !isExist {
		if err := checkNewSet(paramMap); err != nil {
			return err
		}
	}

	if err := setProfileValue(paramMap, &profile); err != nil {
		return err
	}
	configuration.modifyAndSetCurrentProfile(profile)
	return nil
}

// 新增配置项时，校验输入的Auth参数是否完整；是否符合指定的cli-mode的要求
func checkNewSet(paramMap meta.InputParams) error {
	_, modeValue := GetReservedParamValue(paramMap, Mode)
	agExist := AnyTargetParamExist(AgAuthentication, paramMap)
	akSkExist := AnyTargetParamExist(AkSkAuthentication, paramMap)
	tkExist := AnyTargetParamExist(TokenAuthentication, paramMap)
	if agExist {
		agDomainIdKey, _ := GetReservedParamValue(paramMap, AgDomainId)
		agDomainNameKey, _ := GetReservedParamValue(paramMap, AgDomainName)
		agNameKey, _ := GetReservedParamValue(paramMap, AgName)
		sourceProfileName, _ := GetReservedParamValue(paramMap, SourceProfile)
		if (agDomainIdKey == util.NullString && agDomainNameKey == util.NullString) || agNameKey == util.NullString || sourceProfileName == util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile))
		}
		autoSetMode(paramMap, meta.Agency)
	} else if modeValue.Value == string(meta.Agency) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.Agency), AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile))
	}
	if akSkExist {
		if err := AllParamForAkSkExist(paramMap); err != nil {
			return err
		}
		autoSetMode(paramMap, meta.AkSk)
	} else if modeValue.Value == string(meta.AkSk) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli))
	}
	if tkExist {
		autoSetMode(paramMap, meta.XAuthToken)
	} else if modeValue.Value == string(meta.XAuthToken) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), XAuthTokenWithCli))
	}
	if !agExist && !akSkExist && !tkExist && modeValue.Value != string(meta.EcsAgency) {
		return util.UseTagError(util.GetMessage(util.MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR))
	}
	return nil
}

func SetConfigKeyAndNonce(tempProfile *Profile) error {
	cryptStr, err := util.GenerateRandomData(util.WorkCrypterLen)
	if err != nil {
		util.CLIDebug("Failed to generate key.")
		return errors.New(util.GetMessage(util.MSG_AUTH_FAILED_PARAM_SET_ERROR))
	}
	nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
	if err != nil {
		util.CLIDebug("Failed to generate nonce.")
		return errors.New(util.GetMessage(util.MSG_AUTH_FAILED_PARAM_SET_ERROR))
	}
	tempProfile.SetConfiguration(&Configuration{Crypter: cryptStr, Nonce: nonceStr})
	return nil
}
