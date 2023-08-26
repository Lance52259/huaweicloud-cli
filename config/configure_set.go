// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"bytes"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io/ioutil"
	"sync/atomic"
)

func (c *configuration) setLanguage(language string) {
	c.Language = language
}

func (c *configuration) setOffline(offline string) {
	c.Offline = offline
}

func (c *configuration) setCurrentProfile(curProfile string) {
	c.CurrentProfile = curProfile
}

// 设置AgreePrivacy的值，并在值发生改变时记录日志
func (c *configuration) setAgreePrivacy(agreePrivacy string) {
	if agreePrivacy == util.TrueStr && c.AgreePrivacy != util.TrueStr {
		util.CliLogError(util.GetMessage(util.MSG_AGREE_PRIVACY_STATEMENT_TIPS))
	} else if agreePrivacy == util.FalseStr && c.AgreePrivacy == util.TrueStr {
		util.CliLogError(util.GetMessage(util.MSG_AGREE_PRIVACY_STATEMENT_CANCELED_TIPS))
	}
	c.AgreePrivacy = agreePrivacy
}

// 设置WarnMode的值
func (c *configuration) setWarning(warning string) {
	c.Warning = warning
}

// 设置local dea(Data Encryption Algorithm)的值
func (c *configuration) setLocalDea(localDea util.Dea) {
	atomic.StoreUint32((*uint32)(&c.LocalDea), uint32(localDea))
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

func setProfileValue(paramMap meta.InputParams, profile *Profile) (bool, error) {
	var ssoParamChangeFlag bool
	var err error
	_, profileName := GetReservedParamValue(paramMap, ProfileField)
	profile.setProfileName(profileName.Value)
	modeKey, modeValue := GetReservedParamValue(paramMap, Mode)
	if err = profile.SetAuthMode(modeKey, modeValue.Value); err != nil {
		return ssoParamChangeFlag, err
	}
	if ssoParamChangeFlag, err = setAuthParam(paramMap, profile); err != nil {
		return ssoParamChangeFlag, err
	}
	_, regionValue := GetReservedParamValue(paramMap, Region)
	profile.setRegion(regionValue.Value)

	retryCountParamKey, retryCountParamValue := GetReservedParamValue(paramMap, RetryCount)
	if err = profile.SetRetryCount(retryCountParamKey, retryCountParamValue); err != nil {
		return ssoParamChangeFlag, util.UseTagError(err)
	}

	ssvParamKey, ssvParamValue := GetReservedParamValue(paramMap, SkipSecureVerify)
	if err = profile.SetSkpSecureVerify(ssvParamKey, ssvParamValue.Value, true); err != nil {
		return ssoParamChangeFlag, util.UseTagError(err)
	}

	_, expiresAtParamValue := GetReservedParamValue(paramMap, expiresAt)
	profile.setExpiredTime(expiresAtParamValue.Value)

	readTimeoutKey, readTimeoutValue := GetReservedParamValue(paramMap, ReadTimeout)
	if err = profile.setReadTimeout(readTimeoutKey, readTimeoutValue.Value); err != nil {
		return ssoParamChangeFlag, util.UseTagError(err)
	}
	connectTimeoutKey, connectTimeoutValue := GetReservedParamValue(paramMap, ConnectTimeout)
	if err = profile.setConnectTimeout(connectTimeoutKey, connectTimeoutValue.Value); err != nil {
		return ssoParamChangeFlag, util.UseTagError(err)
	}

	systemProjectIdKey, systemProjectIdValue := GetReservedParamValue(paramMap, SystemProjectId)
	if err = profile.SetProjectId(systemProjectIdKey, systemProjectIdValue.Value); err != nil {
		return ssoParamChangeFlag, util.UseTagError(err)
	}

	if domainIdKey, domainIdValue := GetReservedParamValue(paramMap, DomainId); domainIdValue.Value != util.NullString {
		if profile.AuthMode != meta.AkSk {
			return ssoParamChangeFlag, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_NOT_AKSK_DOMAINID_ERROR, domainIdKey, string(profile.AuthMode)))
		}
		if err = profile.SetDomainId(domainIdKey, domainIdValue.Value); err != nil {
			return ssoParamChangeFlag, util.UseTagError(err)
		}
	}

	return ssoParamChangeFlag, nil
}

func setAuthParam(paramMap meta.InputParams, profile *Profile) (bool, error) {
	setAgAuthParam(paramMap, profile)
	ssoParamChangeFlag := setSsoAuthParam(paramMap, profile)
	err := SetAKSKAuthParam(paramMap, profile)
	if err != nil {
		return ssoParamChangeFlag, err
	}
	xAuthTokenKey, xAuthTokenValue := GetReservedParamValue(paramMap, XAuthToken)
	err = profile.SetEncryptToken(xAuthTokenKey, []byte(xAuthTokenValue.Value))
	if err != nil {
		return ssoParamChangeFlag, util.CliTagError(err)
	}
	return ssoParamChangeFlag, nil
}

// 向配置项中设置SSO模式相关参数,并返回是否修改了SSO模式相关参数的内容
func setSsoAuthParam(paramMap meta.InputParams, profile *Profile) bool {
	_, ssoStartUrl := GetReservedParamValue(paramMap, SsoStartUrl)
	_, ssoRegion := GetReservedParamValue(paramMap, SsoRegion)
	ssoParamChangeFlag := isSsoParamChange(profile, paramMap)
	profile.setSsoParams(ssoStartUrl.Value, ssoRegion.Value)
	// 修改SSO模式的相关参数信息后需删除临时AKSK信息重新登录获取
	if ssoParamChangeFlag {
		profile.AccessKeyId = util.NullString
		profile.SecretAccessKey = util.NullString
		profile.SecurityToken = util.NullString
		profile.ExpiresAt = util.NullString
	}
	return ssoParamChangeFlag
}

// 判断是否修改了SSO模式相关的参数信息
func isSsoParamChange(profile *Profile, paramMap meta.InputParams) bool {
	if !AnyTargetParamExist(SsoAuthentication, paramMap) {
		return false
	}
	if profile.SsoParam == nil {
		return true
	}
	suName, suValue := GetReservedParamValue(paramMap, SsoStartUrl)
	if suName != util.NullString && suValue.Value != profile.SsoParam.StartUrl {
		return true
	}
	srName, srValue := GetReservedParamValue(paramMap, SsoRegion)
	if srName != util.NullString && srValue.Value != profile.SsoParam.SsoRegion {
		return true
	}
	return false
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
	util.Warnln(util.GetMessageWithOneParam(util.MSG_AKSK_OVERWRITE_TIPS, anonymizeAK))
	return nil
}

func saveConfiguration(c *configuration) error {
	// 修改明文字段为密文
	ck, err := LoadCipherKey()
	if err != nil {
		return err
	}

	if c.Nonce == util.NullString || c.Nonce == util.Nonce {
		// 使用新的盐值加密AK、SK、Token信息
		if err = c.changeNonce(); err != nil {
			return err
		}
	}
	// 获取用于加密的根密钥
	rootCryptKey := util.CreateCryptKey(c.LocalDea, ck.roots, c.Nonce)
	deCryptKey := c.Crypter
	cryptKey, err := c.getEncryptCryptKey([]byte(rootCryptKey))
	if err != nil {
		util.CLIDebug("Failed to obtain message when saving configuration file.")
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, err.Error()))
	}
	c.Crypter = cryptKey
	if !util.IsElemInSlice(util.Station, util.SupportGMStation) {
		c.LocalDea = util.UnknownDea
	}
	configBytes, err := util.ToDefaultStyleByte(c)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessage(util.MSG_FILE_FORMAT_RETRY_ERROR)))
	}
	// 加密保存后，把其Crypter恢复为明文，避免解密失败
	c.Crypter = deCryptKey
	err = ioutil.WriteFile(meta.ConfigPath, configBytes, 0600)
	if err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_WRITE_FILE_ERROR, meta.ConfigPath, util.HandleOpenFileOrWriteFileByNoStatError(err))))
	}
	return nil
}

func createConfigureByParam(paramMap meta.InputParams) (*configuration, error) {
	if !util.IsElemInSlice(util.Station, util.SupportGMStation) {
		return createConfigurationByDea(util.IntlDea)
	}
	dea, err := getInputLocalDea(paramMap)
	if err != nil {
		return nil, err
	}
	return createConfigurationByDea(dea)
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
	util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_SET_CLOUDSHELL))
	confirmContinue, err := util.ReadUserConfirm()
	if err != nil {
		err = util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER))
	}
	return confirmContinue, err
}

func (c *configuration) setDeaByInputParam(paramMap meta.InputParams) error {
	deaKey, deaValue := GetReservedParamValue(paramMap, LocalDea)
	if deaKey == util.NullString {
		return nil
	}
	if !util.IsElemInSlice(util.Station, util.SupportGMStation) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, LocalDea))
	}
	if err := c.changeDea(deaValue.Value); err != nil {
		return err
	}
	delete(paramMap, deaKey)
	return nil
}

// 修改配置文件并保存
func ModifyAndSaveConfiguration(c *configuration, profileName string, paramMap meta.InputParams) (bool, error) {
	var ssoParamChangeFlag bool
	err := c.modifyCommonConfig(paramMap)
	if err != nil {
		return ssoParamChangeFlag, err
	}
	if len(paramMap) != 0 {
		if ssoParamChangeFlag, err = ModifyProfile(c, profileName, paramMap); err != nil {
			return ssoParamChangeFlag, err
		}
	}
	return ssoParamChangeFlag, saveConfiguration(c)
}

func (c *configuration) setLangByInputParam(paramMap meta.InputParams) {
	langKey, langValue := GetReservedParamValue(paramMap, Lang)
	if langValue.Value != util.NullString {
		c.setLanguage(langValue.Value)
		delete(paramMap, langKey)
	}
}

func (c *configuration) setOfflineByInputParam(paramMap meta.InputParams) {
	offlineKey, offlineValue := GetReservedParamValue(paramMap, Offline)
	if offlineValue.Value != util.NullString {
		c.setOffline(offlineValue.Value)
		delete(paramMap, offlineKey)
	}
}

func (c *configuration) setAgreeByInputParam(paramMap meta.InputParams) {
	agreePrivacyKey, agreePrivacyValue := GetReservedParamValue(paramMap, AgreePrivacyStatement)
	if agreePrivacyValue.Value != util.NullString {
		c.setAgreePrivacy(agreePrivacyValue.Value)
		delete(paramMap, agreePrivacyKey)
	}
}

func (c *configuration) setWarningByInputParam(paramMap meta.InputParams) {
	warningKey, warningValue := GetReservedParamValue(paramMap, Warning)
	if warningValue.Value != util.NullString {
		c.setWarning(warningValue.Value)
		delete(paramMap, warningKey)
	}
}

// 修改配置项
func ModifyProfile(configuration *configuration, profileName string, paramMap meta.InputParams) (bool, error) {
	if profileName == util.NullString {
		profileName = configuration.CurrentProfile
		if profileName == util.NullString {
			profileName = DefaultProfile
		}
	}
	var ssoParamChangeFlag bool
	var err error
	profile, isExist := configuration.GetProfile(profileName)
	if !isExist {
		if err = checkNewSet(paramMap); err != nil {
			return ssoParamChangeFlag, err
		}
	}
	if ssoParamChangeFlag, err = setProfileValue(paramMap, &profile); err != nil {
		return ssoParamChangeFlag, err
	}
	configuration.modifyAndSetCurrentProfile(profile)
	return ssoParamChangeFlag, nil
}

// 新增配置项时，校验输入的Auth参数是否完整；是否符合指定的cli-mode的要求
func checkNewSet(paramMap meta.InputParams) error {
	_, modeValue := GetReservedParamValue(paramMap, Mode)
	agExist := AnyTargetParamExist(AgAuthentication, paramMap)
	akSkExist := AnyTargetParamExist(AkSkAuthentication, paramMap)
	tkExist := AnyTargetParamExist(TokenAuthentication, paramMap)
	ssoExist := AnyTargetParamExist(SsoAuthentication, paramMap)
	if agExist {
		if err := AllParamForAgExist(paramMap); err != nil {
			return err
		}
		autoSetMode(paramMap, meta.Agency)
	} else if modeValue.Value == string(meta.Agency) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.Agency), AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile))
	}
	if ssoExist {
		if err := AllParamForSsoExist(paramMap); err != nil {
			return err
		}
		autoSetMode(paramMap, meta.Sso)
	} else if modeValue.Value == string(meta.Sso) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.Sso), SsoStartUrl+util.Comma+SsoRegion))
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
	if !agExist && !akSkExist && !tkExist && !ssoExist && modeValue.Value != string(meta.EcsAgency) {
		modeList := GetShowModeList()
		var ecsAgencyIndex int
		for i := 0; i < len(modeList); i++ {
			if modeList[i] == string(meta.EcsAgency) {
				ecsAgencyIndex = i
				break
			}
		}
		modeList = append(modeList[:ecsAgencyIndex], modeList[ecsAgencyIndex+1:]...)
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR, util.BracketJoined(modeList)))
	}
	return nil
}
