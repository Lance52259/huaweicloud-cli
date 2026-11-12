// Package config
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"bytes"
	"errors"
	"regexp"
	"strconv"
	"time"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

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
			CliSsoRegion:      region,
			AccountName:       accountName,
			PermissionSetName: permissionSetName,
		}
		return
	}
	if startUrl != util.NullString {
		p.SsoParam.StartUrl = startUrl
	}
	if region != util.NullString {
		p.SsoParam.CliSsoRegion = region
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
		p.CliSourceProfile = sourceProfileName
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
			p.CliSkipSecureVerify = util.TrueStr
		} else {
			if p.CliSkipSecureVerify == util.TrueStr {
				util.CliLogError(util.GetMessageWithOneParam(util.MSG_CLOSE_SKIP_SECURE_VERIFY_LOG_FOR_CONFIG, p.ProfileName))
			}
			p.CliSkipSecureVerify = util.FalseStr
		}
		return nil
	}
	if p.CliSkipSecureVerify == util.TrueStr {
		util.CliLogError(util.GetMessageWithOneParam(util.MSG_CLOSE_SKIP_SECURE_VERIFY_LOG_FOR_CONFIG, p.ProfileName))
	}
	p.CliSkipSecureVerify = util.FalseStr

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

// GetProjectId 返回明文 projectId
func (p *Profile) GetProjectId() (string, error) {
	return p.ProjectId, nil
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

// SetCustomValue 设置明文的 custom 参数值
func (p *Profile) SetCustomValue(customValue []byte) (string, error) {
	if len(customValue) == 0 {
		return util.NullString, nil
	}
	return string(customValue), nil
}

// GetCustomValue 获取明文 custom 参数值
func (p *Profile) GetCustomValue(customValue string) ([]byte, error) {
	if customValue == util.NullString {
		return nil, nil
	}
	return []byte(customValue), nil
}

// SetConfiguration 添加配置信息
func (p *Profile) SetConfiguration(config *configuration) {
	p.config = config
}

// 校验配置项的AK和SK是否为空
func (p *Profile) isAKSKValid() bool {
	return len(p.AccessKeyId) > 0 && len(p.SecretAccessKey) > 0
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
		if p.CliSourceProfile == util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
				util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
					profileMode, CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName+util.Comma+CliSourceProfile)))
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
			util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
				profileMode, CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName)))
	}
	if p.CliSourceProfile == util.NullString {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
			util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
				profileMode, CliSourceProfile)))
	}
	return nil
}

// 校验SsoParam对象以及其StartUrl，SsoRegion参数是否为空
func (p *Profile) isSsoValid() bool {
	return p.SsoParam != nil && p.SsoParam.StartUrl != util.NullString && p.SsoParam.CliSsoRegion != util.NullString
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
				p.ProfileName, string(common.AkSk), CliAccessKey+util.Comma+CliSecretKey))
		}
	case common.XAuthToken:
		if len(p.XAuthToken) == 0 {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
				p.ProfileName, string(common.XAuthToken), CliXAuthToken))
		}
	case common.EcsAgency:
		return nil
	case common.Sso:
		if !p.isSsoValid() {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
				p.ProfileName, string(common.Sso), CliSsoStartUrl+util.Comma+CliSsoRegion))
		}
	default:
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, CliMode, util.BracketJoined(GetShowModeList())))
	}
	return nil
}

// configure show和list时，对非custom参数匿名化展示
func (p *Profile) purifyAuthValue() error {
	p.CliCustom = nil
	if len(p.AccessKeyId) > 0 {
		p.AccessKeyId = util.AnonymizePartial([]byte(p.AccessKeyId))
	}
	if len(p.SecretAccessKey) > 0 {
		p.SecretAccessKey = util.AnonymizeAll()
	}
	if len(p.XAuthToken) > 0 {
		p.XAuthToken = util.AnonymizeAll()
	}
	if len(p.SecurityToken) > 0 {
		p.SecurityToken = util.AnonymizeAll()
	}
	if p.SsoAuth == nil {
		return nil
	}
	if p.SsoAuth.AccessTokenResult == nil || (len(p.SsoAuth.AccessTokenResult.AccessToken) == 0 && p.SsoAuth.AccessTokenResult.ExpiresAt == util.NullString) {
		p.SsoAuth = nil
		return nil
	}
	p.SsoAuth.ClientIdAndSecret = nil
	p.SsoAuth.StsToken = nil
	if len(p.SsoAuth.AccessTokenResult.AccessToken) > 0 {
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

// GetToken 获取明文 token
func (p *Profile) GetToken() ([]byte, error) {
	if len(p.XAuthToken) == 0 {
		return nil, nil
	}
	return []byte(p.XAuthToken), nil
}

// SetToken 设置 profile 的 token（明文存储）
func (p *Profile) SetToken(xAuthTokenValue []byte) error {
	if len(xAuthTokenValue) == 0 {
		return nil
	}
	p.XAuthToken = string(xAuthTokenValue)
	return nil
}

// SetAkAndSk 设置profile的AK、SK（明文存储）
func (p *Profile) SetAkAndSk(akValue, skValue []byte) error {
	if err := p.setAK(akValue); err != nil {
		return err
	}
	return p.setSK(skValue)
}

// 设置profile的AK（明文存储）
func (p *Profile) setAK(akValue []byte) error {
	if len(akValue) == 0 {
		return nil
	}
	p.AccessKeyId = string(akValue)
	return nil
}

// 设置profile的SK（明文存储）
func (p *Profile) setSK(skValue []byte) error {
	if len(skValue) == 0 {
		return nil
	}
	p.SecretAccessKey = string(skValue)
	return nil
}

// SetSecToken 设置profile的临时Token（明文存储）。
// 约定: 传入空值表示清除已有临时Token（区别于 SetToken/setAK/setSK 的空值忽略策略, 便于使失效票据失效）。
func (p *Profile) SetSecToken(stValue []byte) error {
	if len(stValue) == 0 {
		p.SecurityToken = ""
		return nil
	}
	p.SecurityToken = string(stValue)
	return nil
}

// GetAKSKSecToken 获取明文的AKSK相关参数
func (p *Profile) GetAKSKSecToken() (ak, sk, st []byte, err error) {
	ak = p.getAK()
	sk = p.getSK()
	st = p.getSecToken()
	return
}

// 获取明文AK
func (p *Profile) getAK() []byte {
	if len(p.AccessKeyId) == 0 {
		return nil
	}
	return []byte(p.AccessKeyId)
}

// 获取明文SK
func (p *Profile) getSK() []byte {
	if len(p.SecretAccessKey) == 0 {
		return nil
	}
	return []byte(p.SecretAccessKey)
}

// 获取明文临时Token
func (p *Profile) getSecToken() []byte {
	if len(p.SecurityToken) == 0 {
		return nil
	}
	return []byte(p.SecurityToken)
}

// 如果要修改AK/SK,需要校验之前的AK/SK参数
func (p *Profile) checkOldAkSk(akValue, skValue []byte) error {
	if len(p.AccessKeyId) == 0 {
		return nil
	}
	ak, sk, _, err := p.GetAKSKSecToken()
	if err != nil {
		return err
	}
	if bytes.Equal(ak, akValue) && bytes.Equal(sk, skValue) {
		return nil
	}

	anonymizeAK := util.AnonymizePartial(ak)
	util.Warnln(util.GetMessageWithOneParam(util.MSG_AKSK_OVERWRITE_TIPS, anonymizeAK))
	return nil
}

// SetAccessTokenResult 设置 AccessTokenResult 的值（明文存储）
func (p *Profile) SetAccessTokenResult(accessTokenResult *AccessTokenResult) error {
	if accessTokenResult == nil || (accessTokenResult.AccessToken == "" && accessTokenResult.ExpiresAt == util.NullString) {
		return nil
	}
	atVal := accessTokenResult.AccessToken
	if p.SsoAuth == nil {
		p.SsoAuth = &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: atVal, ExpiresAt: accessTokenResult.ExpiresAt}}
	} else {
		p.SsoAuth.AccessTokenResult = &AccessTokenResult{AccessToken: atVal, ExpiresAt: accessTokenResult.ExpiresAt}
	}
	return nil
}

// GetAccessToken 获取明文 AccessToken
func (p *Profile) GetAccessToken() ([]byte, error) {
	if p.SsoAuth == nil || p.SsoAuth.AccessTokenResult == nil || p.SsoAuth.AccessTokenResult.AccessToken == "" {
		return nil, nil
	}
	return []byte(p.SsoAuth.AccessTokenResult.AccessToken), nil
}

// SetStsToken 设置 profile SsoAuth 的临时 StsToken（明文存储）
func (p *Profile) SetStsToken(akValue, skValue, stValue []byte, expiresAt string) error {
	var akVal, skVal, stVal string
	if len(akValue) != 0 {
		akVal = string(akValue)
	}
	if len(skValue) != 0 {
		skVal = string(skValue)
	}
	if len(stValue) != 0 {
		stVal = string(stValue)
	}
	if akVal != "" || skVal != "" || stVal != "" || expiresAt != util.NullString {
		if p.SsoAuth == nil {
			p.SsoAuth = &SsoAuth{StsToken: &StsToken{AccessKeyId: akVal, SecretAccessKey: skVal, SecurityToken: stVal, ExpiresAt: expiresAt}}
		} else {
			p.SsoAuth.StsToken = &StsToken{AccessKeyId: akVal, SecretAccessKey: skVal, SecurityToken: stVal, ExpiresAt: expiresAt}
		}
	}
	return nil
}

// GetStsToken 获取 profile SsoAuth 明文的临时 AKSK
func (p *Profile) GetStsToken() (ak, sk, st []byte, err error) {
	if p.SsoAuth == nil || p.SsoAuth.StsToken == nil {
		return
	}
	if p.SsoAuth.StsToken.AccessKeyId != "" {
		ak = []byte(p.SsoAuth.StsToken.AccessKeyId)
	}
	if p.SsoAuth.StsToken.SecretAccessKey != "" {
		sk = []byte(p.SsoAuth.StsToken.SecretAccessKey)
	}
	if p.SsoAuth.StsToken.SecurityToken != "" {
		st = []byte(p.SsoAuth.StsToken.SecurityToken)
	}
	return
}

func (p *Profile) ResetSsoAllAuth() {
	if p.SsoAuth == nil {
		return
	}
	if !IsClientIdAndSecretValid(p.SsoAuth.ClientIdAndSecret) {
		p.SsoAuth = nil
		return
	}
	p.SsoAuth.AccessTokenResult = nil
	p.SsoAuth.AccountId = util.NullString
	p.SsoAuth.AgencyUrn = util.NullString
	p.SsoAuth.StsToken = nil
}

func (p *Profile) resetSsoAccountAndAgency() {
	if p.SsoAuth == nil {
		return
	}
	p.SsoAuth.AccountId = util.NullString
	p.SsoAuth.AgencyUrn = util.NullString
	p.SsoAuth.StsToken = nil
}

// IsClientIdAndSecretValid 判断ClientIdAndSecret是否可用
func IsClientIdAndSecretValid(cas *ClientIdAndSecret) bool {
	if cas == nil || cas.ClientId == "" || cas.ClientSecret == "" {
		return false
	}
	expireAtTime, err := strconv.ParseInt(cas.ExpiresAt, 10, 64)
	// 避免SSO登录过程中ClientIdAndSecret过期，过期时间在300秒内的，调用接口更新ClientIdAndSecret
	return err == nil && expireAtTime > time.Now().Unix()+300
}
