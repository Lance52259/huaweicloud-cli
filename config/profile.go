// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package config

import (
	"errors"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"regexp"
	"strconv"
)

type Profile struct {
	ProfileName      string        `json:"name"`
	AuthMode         meta.AuthMode `json:"mode"`
	AccessKeyId      string        `json:"accessKeyId"`
	SecretAccessKey  string        `json:"secretAccessKey"`
	SecurityToken    string        `json:"securityToken"`
	XAuthToken       string        `json:"xAuthToken,omitempty"`
	ExpiresAt        string        `json:"expiresAt,omitempty"`
	Region           string        `json:"region"`
	ProjectId        string        `json:"projectId"`
	DomainId         string        `json:"domainId"`
	SkipSecureVerify string        `json:"skipSecureVerify"`
	ReadTimeout      int           `json:"readTimeout"`
	ConnectTimeout   int           `json:"connectTimeout"`
	RetryCount       int           `json:"retryCount"`
	AgencyDomainId   string        `json:"agencyDomainId,omitempty"`
	AgencyDomainName string        `json:"agencyDomainName,omitempty"`
	AgencyName       string        `json:"agencyName,omitempty"`
	SourceProfile    string        `json:"sourceProfile,omitempty"`
	CustomParam      Customs       `json:"customParam,omitempty"`
	config           *configuration // all profile set
}

// 获取解密后token
func (p Profile) GetEncryptToken() ([]byte, error) {
	if p.XAuthToken == util.NullString {
		return nil, nil
	}
	bytes, err := base64Decode(p.XAuthToken)
	if err != nil {
		return nil, err
	}
	return util.GetDeaEncryptor(p.config.LocalDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
}

// 设置profile的token
func (p *Profile) SetEncryptToken(name string, xAuthTokenValue []byte) error {
	if len(xAuthTokenValue) != 0 {
		cryptData, err := util.GetDeaEncryptor(p.config.LocalDea).Encrypt(xAuthTokenValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.CLIDebug("Failed to encrypt token.")
			util.CliLogError("Failed to encrypt token. Cause: " + err.Error())
			return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, name))
		}
		p.XAuthToken = base64Encode(cryptData)
	}
	return nil
}

func (p *Profile) setExpiredTime(expiredTime string) {
	if expiredTime != util.NullString {
		p.ExpiresAt = expiredTime
	}
}

func (p *Profile) setRegion(regionValue string) {
	if regionValue != util.NullString {
		p.Region = regionValue
	}
}

// 设置profile的agencyDomainId
func (p *Profile) setAgencyDelegating(agDomainId, agDomainName, agName string) {
	if agDomainId != util.NullString {
		p.AgencyDomainId = agDomainId
	}
	if agDomainName != util.NullString {
		p.AgencyDomainName = agDomainName
	}
	if agName != util.NullString {
		p.AgencyName = agName
	}
}

// 设置profile的sourceProfile
func (p *Profile) setSourceProfile(sourceProfileName string) {
	if sourceProfileName != util.NullString {
		p.SourceProfile = sourceProfileName
	}
}

// 设置profile的readTimeout值
func (p *Profile) setReadTimeout(readTimeoutKey, readTimeoutValue string) error {
	if readTimeoutValue == util.NullString {
		if p.ReadTimeout == 0 {
			p.ReadTimeout = DefaultReadTimeout
		}
		return nil
	}
	timeout, err := strconv.Atoi(readTimeoutValue)
	if err != nil {
		return errors.New(util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, readTimeoutKey))
	}
	p.ReadTimeout = timeout
	return nil
}

// 设置profile的connectTimeout值
func (p *Profile) setConnectTimeout(connectTimeoutKey, connectTimeoutValue string) error {
	if connectTimeoutValue == util.NullString {
		if p.ConnectTimeout == 0 {
			p.ConnectTimeout = DefaultConnectTimeout
		}
		return nil
	}
	timeout, err := strconv.Atoi(connectTimeoutValue)
	if err != nil {
		return errors.New(util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, connectTimeoutKey))
	}
	p.ConnectTimeout = timeout
	return nil
}

// 设置profile的retryCount值
func (p *Profile) SetRetryCount(retryCountParamKey string, retryCountParamValue *meta.InputParam) error {
	if retryCountParamValue.Value != util.NullString {
		retryCountInt, err := CheckRetryCount(retryCountParamKey, retryCountParamValue)
		if err != nil {
			return err
		}
		p.RetryCount = retryCountInt
	}
	return nil
}

// 设置profile的skipSecureVerify值
func (p *Profile) SetSkpSecureVerify(ssvKey string, ssvValue string) error {
	if ssvValue == util.NullString {
		return nil
	}
	if !util.IsElemInSlice(ssvValue, BoolValueList) {
		return errors.New(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ssvKey, util.BracketJoined(BoolValueList)))
	}
	if ssvValue == util.TrueStr {
		skpFlag, err := AskSkpSecureVerify(true)
		if err != nil {
			return err
		}
		if skpFlag {
			util.CliLogError(util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_LOG_FOR_CONFIG, p.ProfileName))
			p.SkipSecureVerify = util.TrueStr
		} else {
			if p.SkipSecureVerify == util.TrueStr {
				util.CliLogError(util.GetMessageWithOneParam(util.MSG_CLOSE_SKIP_SECURE_VERIFY_LOG_FOR_CONFIG, p.ProfileName))
			}
			p.SkipSecureVerify = util.FalseStr
		}
		return nil
	}
	if p.SkipSecureVerify == util.TrueStr {
		util.CliLogError(util.GetMessageWithOneParam(util.MSG_CLOSE_SKIP_SECURE_VERIFY_LOG_FOR_CONFIG, p.ProfileName))
	}
	p.SkipSecureVerify = util.FalseStr

	return nil
}

// 设置profile的project-id
func (p *Profile) SetProjectId(projectIdKey, projectIdValue string) error {
	if projectIdValue != util.NullString {
		if regExp, err := regexp.MatchString(projectIdRegexp, projectIdValue); err != nil || !regExp {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, projectIdKey, util.GetSupportUrl(util.AuthSupport)))
		}
		p.ProjectId = projectIdValue
	}
	return nil
}

// 工具升级时，将原始配置文件中的projectId解密后重新存储
func (p Profile) GetProjectId() (string, error) {
	if p.ProjectId == util.NullString {
		return util.NullString, nil
	}
	bytes, err := base64Decode(p.ProjectId)
	if err != nil {
		return util.NullString, err
	}
	text, err := util.GetDeaEncryptor(p.config.LocalDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
	if err != nil {
		return util.NullString, err
	}
	return string(text), nil
}

// 设置profile的名称
func (p *Profile) setProfileName(profileNameValue string) {
	if profileNameValue != util.NullString {
		p.ProfileName = profileNameValue
	}
}

// 设置profile的模式
func (p *Profile) SetAuthMode(certModeKey, certModeValue string) error {
	if certModeValue != util.NullString {
		if !util.IsElemInSlice(certModeValue, ModeList) {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, certModeKey, util.BracketJoined(GetCliModeList())))
		}
		p.AuthMode = meta.AuthMode(certModeValue)
	}
	return nil
}

// 设置profile的domain-id
func (p *Profile) SetDomainId(domainIdName, domainIdValue string) error {
	if domainIdValue != util.NullString {
		if regExp, err := regexp.MatchString(domainIdRegexp, domainIdValue); err != nil || !regExp {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, domainIdName, util.GetSupportUrl(util.AuthSupport)))
		}
		p.DomainId = domainIdValue
	}
	return nil
}

// 设置profile的临时Token
func (p *Profile) SetEncryptSecurityToken(stName string, stValue []byte) error {
	if len(stValue) == 0 {
		p.SecurityToken = util.NullString
	} else {
		cryptData, err := util.GetDeaEncryptor(p.config.LocalDea).Encrypt(stValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.CLIDebug("Failed to encrypt security token.")
			util.CliLogError("Failed to encrypt security token. Cause: " + err.Error())
			return errors.New(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, stName))
		}
		p.SecurityToken = base64Encode(cryptData)
	}
	return nil
}

// 获取解密后的临时Token
func (p Profile) GetEncryptSecurityToken() ([]byte, error) {
	if p.SecurityToken == util.NullString {
		return nil, nil
	}
	bytes, err := base64Decode(p.SecurityToken)
	if err != nil {
		return nil, err
	}
	return util.GetDeaEncryptor(p.config.LocalDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
}

// 设置加密的custom参数值
func (p *Profile) SetEncryptCustomValue(paramName string, customValue []byte) (string, error) {
	if len(customValue) == 0 {
		return util.NullString, nil
	}
	cryptData, err := util.GetDeaEncryptor(p.config.LocalDea).Encrypt(customValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
	if err != nil {
		util.CLIDebug("Failed to encrypt the custom parameter.")
		util.CliLogError("Failed to encrypt custom parameter. Cause: " + err.Error())
		return util.NullString, errors.New(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, paramName))
	}
	return base64Encode(cryptData), nil
}

// 获取解密后的custom参数值
func (p Profile) GetEncryptCustomValue(customValue string) ([]byte, error) {
	if customValue == util.NullString {
		return nil, nil
	}
	bytes, err := base64Decode(customValue)
	if err != nil {
		return nil, err
	}
	return util.GetDeaEncryptor(p.config.LocalDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
}

// 获取解密后的AK
func (p Profile) GetEncryptAccessKeyId() ([]byte, error) {
	if p.AccessKeyId == util.NullString {
		return nil, nil
	}
	bytes, err := base64Decode(p.AccessKeyId)
	if err != nil {
		return nil, err
	}
	return util.GetDeaEncryptor(p.config.LocalDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
}

// 设置profile的AKSK,校验并加密AK和SK
func (p *Profile) SetEncryptAkAndSk(akName, skName string, akValue, skValue []byte) error {
	if len(akValue) != 0 {
		cryptAk, err := util.GetDeaEncryptor(p.config.LocalDea).Encrypt(akValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.CLIDebug("Failed to encrypt AK.")
			util.CliLogError("Failed to encrypt AK. Cause: " + err.Error())
			return errors.New(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, akName))
		}
		p.AccessKeyId = base64Encode(cryptAk)
	}
	if len(skValue) != 0 {
		cryptSk, err := util.GetDeaEncryptor(p.config.LocalDea).Encrypt(skValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.CLIDebug("Failed to encrypt SK.")
			util.CliLogError("Failed to encrypt SK. Cause: " + err.Error())
			return errors.New(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, skName))
		}
		p.SecretAccessKey = base64Encode(cryptSk)
	}
	return nil
}

// 获取解密后的SK
func (p *Profile) GetEncryptSecretAccessKey() ([]byte, error) {
	if p.SecretAccessKey == util.NullString {
		return nil, nil
	}
	bytes, err := base64Decode(p.SecretAccessKey)
	if err != nil {
		return nil, err
	}
	text, err := util.GetDeaEncryptor(p.config.LocalDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
	if err != nil {
		return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName)))
	}
	return text, nil
}

// 添加配置信息
func (p *Profile) SetConfiguration(config *configuration) {
	p.config = config
}

// 校验配置项的AK和SK是否为空
func (p Profile) IsAKSKValid() bool {
	return p.AccessKeyId != util.NullString && p.SecretAccessKey != util.NullString
}

// 校验配置项的cli-agency-domain-id/cli-agency-domain-name, cli-agency-name, cli-source-profile是否为空
func (p Profile) IsAgValid() bool {
	return (p.AgencyDomainId != util.NullString || p.AgencyDomainName != util.NullString) && p.AgencyName != util.NullString && p.SourceProfile != util.NullString
}

// 校验各模式下的参数
func (p Profile) IsValid() error {
	if len(p.AuthMode) == 0 {
		return errors.New(util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, p.ProfileName, util.CliShortName, p.ProfileName))
	}
	switch p.AuthMode {
	case meta.Agency:
		if !p.IsAgValid() {
			return errors.New(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.Agency), AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile))
		}
	case meta.AkSk:
		if !p.IsAKSKValid() {
			return errors.New(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli))
		}
	case meta.XAuthToken:
		if p.XAuthToken == util.NullString {
			return errors.New(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.XAuthToken), XAuthTokenWithCli))
		}
	case meta.EcsAgency:
		return nil
	default:
		return errors.New(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeWithCli, util.BracketJoined(GetCliModeList())))
	}
	return nil
}

func (p Profile) GetProfileEncryptAKSK() (ak, sk []byte, err error) {
	ak, err = p.GetEncryptAccessKeyId()
	if err != nil {
		err = errors.New(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKeyWithCli, err.Error()))
		return
	}
	sk, err = p.GetEncryptSecretAccessKey()
	if err != nil {
		err = errors.New(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKeyWithCli, err.Error()))
	}
	return
}

func (p Profile) GetProfileEncryptAKSKSecToken() (ak, sk, st []byte, err error) {
	ak, sk, err = p.GetProfileEncryptAKSK()
	if err != nil {
		return
	}
	st, err = p.GetEncryptSecurityToken()
	if err != nil {
		err = errors.New(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityTokenWithCli, err.Error()))
	}
	return
}

// 对于无配置使用方式，命令执行过程中根据localDea值构建临时Configuration
func (p *Profile) SetKeyAndNonceByDea(localDea util.Dea) error {
	cryptStr, nonceStr, err := util.CreateKeyAndNonceByDea(localDea)
	if err != nil {
		util.CLIDebug("Failed to generate key and nonce when creating template configuration.")
		return util.CliTagError(err)
	}
	p.SetConfiguration(&configuration{LocalDea: localDea, Crypter: cryptStr, Nonce: nonceStr})
	return nil
}