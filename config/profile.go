// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2024. All rights reserved.
package config

import (
	"errors"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"regexp"
	"strconv"
	"time"
)

type Profile struct {
	ProfileName      string          `json:"name"`
	AuthMode         common.AuthMode `json:"mode"`
	AccessKeyId      string          `json:"accessKeyId"`
	SecretAccessKey  string          `json:"secretAccessKey"`
	SecurityToken    string          `json:"securityToken"`
	XAuthToken       string          `json:"xAuthToken,omitempty"`
	ExpiresAt        string          `json:"expiresAt,omitempty"`
	Region           string          `json:"region"`
	ProjectId        string          `json:"projectId"`
	DomainId         string          `json:"domainId"`
	SkipSecureVerify string          `json:"skipSecureVerify"`
	ReadTimeout      int             `json:"readTimeout"`
	ConnectTimeout   int             `json:"connectTimeout"`
	RetryCount       int             `json:"retryCount"`
	AgencyDomainId   string          `json:"agencyDomainId,omitempty"`
	AgencyDomainName string          `json:"agencyDomainName,omitempty"`
	AgencyName       string          `json:"agencyName,omitempty"`
	SourceProfile    string          `json:"sourceProfile,omitempty"`
	CustomParam      Customs         `json:"customParam,omitempty"`
	SsoParam         *SsoParam       `json:"ssoParam,omitempty"`
	SsoAuth          *SsoAuth        `json:"ssoAuth,omitempty"`
	AuthType         string          `json:"authType,omitempty"` // 指定签名方式
	config           *configuration  // all profile set
}

type SsoParam struct {
	StartUrl          string `json:"startUrl,omitempty"`
	SsoRegion         string `json:"ssoRegion,omitempty"`
	AccountName       string `json:"accountName,omitempty"`
	PermissionSetName string `json:"permissionSetName,omitempty"`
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

// 设置profile的SsoParam,包括startUrl、region、accountName、permissionSetName
func (p *Profile) setSsoParams(startUrl, region, accountName, permissionSetName string) {
	if startUrl == util.NullString && region == util.NullString && accountName == util.NullString && permissionSetName == util.NullString {
		return
	}
	if p.SsoParam == nil {
		p.SsoParam = &SsoParam{
			StartUrl:          startUrl,
			SsoRegion:         region,
			AccountName:       accountName,
			PermissionSetName: permissionSetName,
		}
		return
	}
	if startUrl != util.NullString {
		p.SsoParam.StartUrl = startUrl
	}
	if region != util.NullString {
		p.SsoParam.SsoRegion = region
	}
	if accountName != util.NullString {
		p.SsoParam.AccountName = accountName
	}
	if permissionSetName != util.NullString {
		p.SsoParam.PermissionSetName = permissionSetName
	}
}

// 设置profile的agencyName、AgencyDomainId、AgencyDomainName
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

// SetRetryCount 设置profile的retryCount值
func (p *Profile) SetRetryCount(retryCountParamKey string, retryCountParamValue *common.InputParam) error {
	if retryCountParamValue.Value != util.NullString {
		retryCountInt, err := CheckRetryCount(retryCountParamKey, retryCountParamValue)
		if err != nil {
			return err
		}
		p.RetryCount = retryCountInt
	}
	return nil
}

// SetSkpSecureVerify 设置profile的skipSecureVerify值
func (p *Profile) SetSkpSecureVerify(ssvKey string, ssvValue string, needAsk bool) error {
	if ssvValue == util.NullString {
		return nil
	}
	if !util.IsElemInSlice(ssvValue, BoolValueList) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ssvKey, util.BracketJoined(BoolValueList)))
	}
	if ssvValue == util.TrueStr {
		skpFlag := true
		var err error
		if needAsk {
			skpFlag, err = AskSkpSecureVerify(true)
			if err != nil {
				return err
			}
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

// SetProjectId 设置profile的project-id
func (p *Profile) SetProjectId(projectIdKey, projectIdValue string) error {
	if projectIdValue != util.NullString {
		if regExp, err := regexp.MatchString(projectIdRegexp, projectIdValue); err != nil || !regExp {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, projectIdKey, util.GetSupportUrl(util.AuthSupport)))
		}
		p.ProjectId = projectIdValue
	}
	return nil
}

// GetProjectId 工具升级时，将原始配置文件中的projectId解密后重新存储
func (p *Profile) GetProjectId() (string, error) {
	if p.ProjectId == util.NullString {
		return util.NullString, nil
	}
	text, err := p.decryptData(p.ProjectId)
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

// SetAuthMode 设置profile的模式
func (p *Profile) SetAuthMode(certModeKey, certModeValue string) error {
	if certModeValue != util.NullString {
		if !util.IsElemInSlice(certModeValue, GetCheckModeList()) {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, certModeKey, util.BracketJoined(GetShowModeList())))
		}
		p.AuthMode = common.AuthMode(certModeValue)
	}
	return nil
}

// SetDomainId 设置profile的domain-id
func (p *Profile) SetDomainId(domainIdName, domainIdValue string) error {
	if domainIdValue != util.NullString {
		if regExp, err := regexp.MatchString(domainIdRegexp, domainIdValue); err != nil || !regExp {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, domainIdName, util.GetSupportUrl(util.AuthSupport)))
		}
		p.DomainId = domainIdValue
	}
	return nil
}

// SetEncryptCustomValue 设置加密的custom参数值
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

// GetEncryptCustomValue 获取解密后的custom参数值
func (p *Profile) GetEncryptCustomValue(customValue string) ([]byte, error) {
	if customValue == util.NullString {
		return nil, nil
	}
	return p.decryptData(customValue)
}

// SetKeyAndNonceByDea 对于无配置使用方式，命令执行过程中根据localDea值构建临时Configuration
func (p *Profile) SetKeyAndNonceByDea(localDea util.Dea, authEncrypt string) error {
	cryptStr, nonceStr, err := util.CreateKeyAndNonceByDea(localDea)
	if err != nil {
		util.CLIDebug("Failed to generate key and nonce when creating template configuration.")
		return util.CliTagError(err)
	}
	p.SetConfiguration(&configuration{LocalDea: localDea, Crypter: cryptStr, Nonce: nonceStr, AuthEncrypt: authEncrypt})
	return nil
}

// SetConfiguration 添加配置信息
func (p *Profile) SetConfiguration(config *configuration) {
	p.config = config
}

// 校验配置项的AK和SK是否为空
func (p *Profile) isAKSKValid() bool {
	return p.AccessKeyId != util.NullString && p.SecretAccessKey != util.NullString
}

// 校验配置项的cli-agency-domain-id/cli-agency-domain-name, cli-agency-name, cli-source-profile是否为空
func (p *Profile) isAgValid() error {
	var profileMode string
	if p.AuthMode == common.Agency {
		profileMode = string(common.Agency)
	} else if p.AuthMode == common.AssumeRole {
		profileMode = string(common.AssumeRole)
	}
	if (p.AgencyDomainId == util.NullString && p.AgencyDomainName == util.NullString) || p.AgencyName == util.NullString {
		if p.SourceProfile == util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
				util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
					profileMode, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
			util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
				profileMode, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName)))
	}
	if p.SourceProfile == util.NullString {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
			util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
				profileMode, SourceProfile)))
	}
	return nil
}

// 校验SsoParam对象以及其StartUrl，SsoRegion参数是否为空
func (p *Profile) isSsoValid() bool {
	return p.SsoParam != nil && p.SsoParam.StartUrl != util.NullString && p.SsoParam.SsoRegion != util.NullString
}

// IsValid 校验各模式下的参数
func (p *Profile) IsValid() error {
	if len(p.AuthMode) == 0 {
		return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, p.ProfileName, util.CliShortName, p.ProfileName))
	}
	switch p.AuthMode {
	case common.Agency, common.AssumeRole:
		return p.isAgValid()
	case common.AkSk:
		if !p.isAKSKValid() {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
				p.ProfileName, string(common.AkSk), AccessKeyParam+util.Comma+SecretKeyParam))
		}
	case common.XAuthToken:
		if p.XAuthToken == util.NullString {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
				p.ProfileName, string(common.XAuthToken), XAuthTokenParam))
		}
	case common.EcsAgency:
		return nil
	case common.Sso:
		if !p.isSsoValid() {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
				p.ProfileName, string(common.Sso), SsoStartUrl+util.Comma+SsoRegion))
		}
	default:
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeParam, util.BracketJoined(GetShowModeList())))
	}
	return nil
}

// configure show和list时，对非custom参数匿名化展示
func (p *Profile) purifyAuthValue() error {
	p.CustomParam = nil
	if p.AccessKeyId != util.NullString {
		ak, err := p.getAK()
		if err != nil {
			return err
		}
		p.AccessKeyId = util.AnonymizePartial(ak)
		util.ClearByteMemory(ak)
	}
	if p.SecretAccessKey != util.NullString {
		p.SecretAccessKey = util.AnonymizeAll()
	}
	if p.XAuthToken != util.NullString {
		p.XAuthToken = util.AnonymizeAll()
	}
	if p.SecurityToken != util.NullString {
		p.SecurityToken = util.AnonymizeAll()
	}
	if p.SsoAuth == nil {
		return nil
	}
	// AccessTokenResult 所有字段均为空值时不展示
	if p.SsoAuth.AccessTokenResult == nil || (p.SsoAuth.AccessTokenResult.AccessToken == util.NullString && p.SsoAuth.AccessTokenResult.ExpiresAt == util.NullString) {
		p.SsoAuth = nil
		return nil
	}
	p.SsoAuth.ClientIdAndSecret = nil
	p.SsoAuth.StsToken = nil
	if p.SsoAuth.AccessTokenResult.AccessToken != util.NullString {
		p.SsoAuth.AccessTokenResult.AccessToken = util.AnonymizeAll()
	}
	if p.SsoAuth.AccessTokenResult.ExpiresAt != util.NullString {
		eaInt, err := strconv.ParseInt(p.SsoAuth.AccessTokenResult.ExpiresAt, 10, 64)
		if err != nil {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
				util.GetMessageWithTwoParam(util.MSG_ACCESS_TOKEN_EXPIRES_AT_WRONG_ERROR, util.CliShortName, p.ProfileName)))
		}
		p.SsoAuth.AccessTokenResult.ExpiresAt = time.Unix(eaInt, 0).Format("2006-01-02 15:04:05")
	}
	return nil
}
