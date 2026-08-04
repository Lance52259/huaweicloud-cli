// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2021-2024. All rights reserved.
package config

import (
	"os"
	"sync/atomic"

	"hwcloudcli/common"
	"hwcloudcli/util"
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

// 设置AuthEncrypt的值
func (c *configuration) setAuthEncrypt(authEncrypt string) {
	c.AuthEncrypt = authEncrypt
}

// 新增配置项时，若原参数中未指定cli-mode，则根据入参判断mode值
func autoSetMode(paramMap common.InputParams, certMode common.AuthMode) {
	modeKey, modeValue := GetReservedParamValue(paramMap, ModeOldParam)
	if modeKey == util.NullString {
		modeValue.Value = string(certMode)
		modeValue.HasParsed = true
		paramMap[ModeParam] = modeValue
	}
}

func setProfileValue(paramMap common.InputParams, p *Profile) error {
	var err error
	_, profileName := GetReservedParamValue(paramMap, ProfileOldParam)
	p.setProfileName(profileName.Value)
	modeKey, modeValue := GetReservedParamValue(paramMap, ModeOldParam)
	if err = p.SetAuthMode(modeKey, modeValue.Value); err != nil {
		return err
	}
	if err = setAuthParam(paramMap, p); err != nil {
		return err
	}
	_, regionValue := GetReservedParamValue(paramMap, RegionOldParam)
	p.setRegion(regionValue.Value)

	retryCountParamKey, retryCountParamValue := GetReservedParamValue(paramMap, RetryCountOldParam)
	if err = p.SetRetryCount(retryCountParamKey, retryCountParamValue); err != nil {
		return util.UseTagError(err)
	}

	ssvParamKey, ssvParamValue := GetReservedParamValue(paramMap, SkipSecureVerify)
	if err = p.SetSkpSecureVerify(ssvParamKey, ssvParamValue.Value, true); err != nil {
		return err
	}

	_, expiresAtParamValue := GetReservedParamValue(paramMap, expiresAt)
	p.setExpiredTime(expiresAtParamValue.Value)

	readTimeoutKey, readTimeoutValue := GetReservedParamValue(paramMap, ReadTimeoutOldParam)
	if err = p.setReadTimeout(readTimeoutKey, readTimeoutValue.Value); err != nil {
		return util.UseTagError(err)
	}
	connectTimeoutKey, connectTimeoutValue := GetReservedParamValue(paramMap, ConnectTimeoutOldParam)
	if err = p.setConnectTimeout(connectTimeoutKey, connectTimeoutValue.Value); err != nil {
		return util.UseTagError(err)
	}

	systemProjectIdKey, systemProjectIdValue := GetReservedParamValue(paramMap, ProjectIdOldParam)
	if err = p.SetProjectId(systemProjectIdKey, systemProjectIdValue.Value); err != nil {
		return util.UseTagError(err)
	}

	if domainIdKey, domainIdValue := GetReservedParamValue(paramMap, DomainIdOldParam); domainIdValue.Value != util.NullString {
		if p.AuthMode != common.AkSk {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_NOT_AKSK_DOMAINID_ERROR, domainIdKey, string(p.AuthMode)))
		}
		if err = p.SetDomainId(domainIdKey, domainIdValue.Value); err != nil {
			return util.UseTagError(err)
		}
	}
	return nil
}

func setAuthParam(paramMap common.InputParams, p *Profile) error {
	setAgAuthParam(paramMap, p)
	setSsoAuthParam(paramMap, p)

	if err := SetAKSKAuthParam(paramMap, p); err != nil {
		return err
	}
	xAuthTokenKey, xAuthTokenValue := GetReservedParamValue(paramMap, XAuthTokenOldParam)
	return p.SetToken(xAuthTokenKey, []byte(xAuthTokenValue.Value))
}

// 向配置项中设置SSO模式相关参数,并清空错误的认证信息
func setSsoAuthParam(paramMap common.InputParams, p *Profile) {
	_, ssoStartUrl := GetReservedParamValue(paramMap, SsoStartUrl)
	_, ssoRegion := GetReservedParamValue(paramMap, SsoRegion)
	_, ssoAccountName := GetReservedParamValue(paramMap, SsoAccountName)
	_, ssoPermissionSetName := GetReservedParamValue(paramMap, SsoPermissionSetName)
	ssoLoginFlag, accountNameFlag, permissionSetNameFlag := isSsoParamChange(p, paramMap)
	p.setSsoParams(ssoStartUrl.Value, ssoRegion.Value, ssoAccountName.Value, ssoPermissionSetName.Value)
	// 修改SSO模式的登录相关参数信息后需删除SSO认证信息重新登录获取
	if p.SsoAuth == nil {
		return
	}
	if ssoLoginFlag {
		p.ResetSsoAllAuth()
		return
	}
	if accountNameFlag {
		p.resetSsoAccountAndAgency()
		return
	}
	if permissionSetNameFlag {
		p.SsoAuth.AgencyUrn = util.NullString
		p.SsoAuth.StsToken = nil
	}
}

// 判断是否修改了SSO模式相关的参数信息
func isSsoParamChange(p *Profile, paramMap common.InputParams) (loginParam, accountName, permissionSetName bool) {
	if !AnyTargetParamExist(SsoAuthentication, paramMap) {
		return
	}
	ssuName, ssuValue := GetReservedParamValue(paramMap, SsoStartUrl)
	srName, srValue := GetReservedParamValue(paramMap, SsoRegion)
	sanName, sanValue := GetReservedParamValue(paramMap, SsoAccountName)
	psnName, psnValue := GetReservedParamValue(paramMap, SsoPermissionSetName)
	if ssuName != util.NullString || srName != util.NullString {
		if p.SsoParam == nil {
			loginParam = true
		} else {
			if ssuName != util.NullString && ssuValue.Value != p.SsoParam.StartUrl {
				loginParam = true
			} else if srName != util.NullString && srValue.Value != p.SsoParam.SsoRegion {
				loginParam = true
			}
		}
	}
	if sanName != util.NullString {
		if p.SsoParam == nil || sanValue.Value != p.SsoParam.AccountName {
			accountName = true
		}
	}
	if psnName != util.NullString {
		if p.SsoParam == nil || psnValue.Value != p.SsoParam.PermissionSetName {
			permissionSetName = true
		}
	}
	return
}

// 向配置项中设置委托模式相关参数
func setAgAuthParam(paramMap common.InputParams, p *Profile) {
	_, agDomainId := GetReservedParamValue(paramMap, AgDomainId)
	_, agDomainName := GetReservedParamValue(paramMap, AgDomainName)
	_, agName := GetReservedParamValue(paramMap, AgName)
	_, sourceProfileValue := GetReservedParamValue(paramMap, SourceProfile)
	p.setAgencyDelegating(agDomainId.Value, agDomainName.Value, agName.Value)
	p.setSourceProfile(sourceProfileValue.Value)
}

// SetAKSKAuthParam 向配置项中设置AKSK模式相关参数
func SetAKSKAuthParam(paramMap common.InputParams, p *Profile) error {
	akName, akValue := GetReservedParamValue(paramMap, AccessKeyOldParam)
	skName, skValue := GetReservedParamValue(paramMap, SecretKeyOldParam)
	var err error
	if akName != util.NullString && skName != util.NullString {
		if err = p.checkOldAkSk([]byte(akValue.Value), []byte(skValue.Value)); err != nil {
			return err
		}
		if err = p.SetAkAndSk(akName, skName, []byte(akValue.Value), []byte(skValue.Value)); err != nil {
			return err
		}
		stName, stValue := GetReservedParamValue(paramMap, SecurityTokenOldParam)
		if err = p.SetSecToken(stName, []byte(stValue.Value)); err != nil {
			return err
		}
	}
	return nil
}

func saveConfiguration(c *configuration) error {
	if c.isV2Active() {
		return saveV2Configuration(c)
	}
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
	err = os.WriteFile(common.ConfigPath, configBytes, 0600)
	if err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_WRITE_FILE_ERROR, common.ConfigPath, util.HandleOpenFileOrWriteFileByNoStatError(err))))
	}
	return nil
}

func saveV2Configuration(c *configuration) error {
	cfg, extCfg := ConfigurationToV2(c)
	extSaver := NewSaverV2Ext(common.ConfigExtPath)
	if err := extSaver.Save(extCfg); err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, err.Error()))
	}
	saver := NewSaverV2(common.ConfigPath)
	if err := saver.Save(cfg); err != nil {
		_ = os.Remove(common.ConfigExtPath)
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, err.Error()))
	}
	return nil
}

func createConfigureByParam(paramMap common.InputParams) (*configuration, error) {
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
	hasDefaultProfileInCloudShell := util.CheckCloudShell() && conf.Configuration.getProfileIndex(DefaultStr) != IndexInitValue
	isModifyDefaultProfile := profileName == DefaultStr || (conf.Configuration.CurrentProfile == DefaultStr && profileName == util.NullString)
	if !hasDefaultProfileInCloudShell || !isModifyDefaultProfile {
		return true, nil
	}
	if util.IsMutual {
		util.IsMutual = false
		return true, nil
	}
	util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_SET_CLOUDSHELL))
	return util.ReadUserConfirm()
}

func (c *configuration) setDeaByInputParam(paramMap common.InputParams) error {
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

// ModifyAndSaveConfiguration 修改配置文件并保存
func ModifyAndSaveConfiguration(c *configuration, profileName string, paramMap common.InputParams) error {
	err := c.modifyCommonConfig(paramMap)
	if err != nil {
		return err
	}
	if len(paramMap) != 0 {
		if err = ModifyProfile(c, profileName, paramMap); err != nil {
			return err
		}
	}
	return saveConfiguration(c)
}

func (c *configuration) setLangByInputParam(paramMap common.InputParams) {
	langKey, langValue := GetReservedParamValue(paramMap, LangOldParam)
	if langValue.Value != util.NullString {
		c.setLanguage(langValue.Value)
		delete(paramMap, langKey)
	}
}

func (c *configuration) setOfflineByInputParam(paramMap common.InputParams) {
	offlineKey, offlineValue := GetReservedParamValue(paramMap, OfflineParam)
	if offlineValue.Value != util.NullString {
		c.setOffline(offlineValue.Value)
		delete(paramMap, offlineKey)
	}
}

func (c *configuration) setAgreeByInputParam(paramMap common.InputParams) {
	agreePrivacyKey, agreePrivacyValue := GetReservedParamValue(paramMap, AgreePrivacyStatement)
	if agreePrivacyValue.Value != util.NullString {
		c.setAgreePrivacy(agreePrivacyValue.Value)
		delete(paramMap, agreePrivacyKey)
	}
}

func (c *configuration) setWarningByInputParam(paramMap common.InputParams) {
	warningKey, warningValue := GetReservedParamValue(paramMap, WarningParam)
	if warningValue.Value != util.NullString {
		c.setWarning(warningValue.Value)
		delete(paramMap, warningKey)
	}
}

func (c *configuration) setAuthEncryptByInputParam(paramMap common.InputParams) error {
	authEncryptKey, authEncryptValue := GetReservedParamValue(paramMap, AuthEncrypt)
	if authEncryptValue.Value != util.NullString {
		if err := c.changeAuthEncrypt(authEncryptValue.Value); err != nil {
			return err
		}
		delete(paramMap, authEncryptKey)
	}
	return nil
}

// ModifyProfile 修改配置项
func ModifyProfile(configuration *configuration, profileName string, paramMap common.InputParams) error {
	if profileName == util.NullString {
		profileName = configuration.CurrentProfile
		if profileName == util.NullString {
			profileName = DefaultStr
		}
	}
	var err error
	profile, isExist := configuration.GetProfile(profileName)
	if !isExist {
		if err = checkNewSet(paramMap); err != nil {
			return err
		}
	}
	if err = setProfileValue(paramMap, &profile); err != nil {
		return err
	}
	configuration.modifyAndSetCurrentProfile(profile)
	return nil
}
