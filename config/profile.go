// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package config

import (
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "regexp"
    "strconv"
    "strings"
)

type Profile struct {
    ProfileName      string        `json:"name"`
    AuthMode         meta.AuthMode `json:"mode"`
    AccessKeyId      string        `json:"accessKeyId"`
    SecretAccessKey  string        `json:"secretAccessKey"`
    SecurityToken    string        `json:"securityToken"`
    XAuthToken       string        `json:"xAuthToken"`
    ExpiresAt        string        `json:"expiresAt"`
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
    config           *Configuration // all profile set
}

// 创建profile对象
func CreateProfile(profileName string) Profile {
    return Profile{
        ProfileName: profileName,
    }
}

// 获取解密后token
func (p Profile) GetEncryptToken() (string, error) {
    if p.XAuthToken == util.NullString {
        return util.NullString, nil
    }
    bytes, err := util.Base64Decode(p.XAuthToken)
    if err != nil {
        return util.NullString, err
    }
    plainText, err := util.AesDecrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce), util.GCM)
    if err != nil {
        return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }
    return string(plainText), nil
}

// 设置profile的token
func (p *Profile) SetEncryptToken(name string, xAuthTokenValue []byte) error {
    if len(xAuthTokenValue) != 0 {
        cryptData, err := util.AesEncrypt(xAuthTokenValue, []byte(p.config.Crypter), []byte(p.config.Nonce), util.GCM)
        if err != nil {
            util.CLIDebug("Failed to encrypt token.")
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, name))
        }
        p.XAuthToken = util.Base64Encode(cryptData)
    }
    return nil
}

func (p *Profile) setExpiredTime(expiredTime string) {
    if expiredTime != util.NullString {
        p.ExpiresAt = expiredTime
    }
}

func (p *Profile) setRegion(region string) {
    if region != util.NullString {
        p.Region = region
    }
}

// 设置profile的agencyDomainId
func (p *Profile) setAgencyDelegating(agencyDomainId, agencyDomainName, agencyName string) {
    if agencyDomainId != util.NullString {
        p.AgencyDomainId = agencyDomainId
    }
    if agencyDomainName != util.NullString {
        p.AgencyDomainName = agencyDomainName
    }
    if agencyName != util.NullString {
        p.AgencyName = agencyName
    }
}

// 设置profile的sourceProfile
func (p *Profile) setSourceProfile(sourceProfileName string) {
    if sourceProfileName != util.NullString {
        p.SourceProfile = sourceProfileName
    }
}

// 设置profile的readTimeout值
func (p *Profile) setReadTimeout(readTimeoutName, readTimeoutValue string) error {
    if readTimeoutValue == util.NullString {
        if p.ReadTimeout == 0 {
            p.ReadTimeout = DefaultReadTimeout
        }
        return nil
    }
    timeout, err := strconv.Atoi(readTimeoutValue)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, readTimeoutName))
    }
    p.ReadTimeout = timeout
    return nil
}

// 设置profile的connectTimeout值
func (p *Profile) setConnectTimeout(connectTimeoutName, connectTimeoutValue string) error {
    if connectTimeoutValue == util.NullString {
        if p.ConnectTimeout == 0 {
            p.ConnectTimeout = DefaultConnectTimeout
        }
        return nil
    }
    timeout, err := strconv.Atoi(connectTimeoutValue)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, connectTimeoutName))
    }
    p.ConnectTimeout = timeout
    return nil
}

// 设置profile的retryCount值
func (p *Profile) SetRetryCount(retryCountParamName string, retryCountParamValue *meta.UserParamValue) error {
    if retryCountParamValue.Value != util.NullString {
        retryCountInt, err := CheckRetryCount(retryCountParamName, retryCountParamValue)
        if err != nil {
            return err
        }
        p.RetryCount = retryCountInt
    }
    return nil
}

// 设置profile的skipSecureVerify值
func (p *Profile) SetSkipSecureVerify(skipSecureVerifyName string, skipSecureVerifyValue string) error {
    if skipSecureVerifyValue == util.NullString {
        return nil
    }
    if !util.IsElemInSlice(skipSecureVerifyValue, BoolValueList) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, skipSecureVerifyName, BracketSliceToString(BoolValueList)))
    }
    if skipSecureVerifyValue == TrueStr {
        skipFlag, err := AskSkipSecureVerify(true)
        if err != nil {
            return err
        }
        if skipFlag {
            util.CliLogError(util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_LOG_FOR_CONFIG, p.ProfileName))
            p.SkipSecureVerify = TrueStr
        } else {
            if p.SkipSecureVerify == TrueStr {
                util.CliLogError(util.GetMessageWithOneParam(util.MSG_CLOSE_SKIP_SECURE_VERIFY_LOG_FOR_CONFIG, p.ProfileName))
            }
            p.SkipSecureVerify = FalseStr
        }
        return nil
    }
    if p.SkipSecureVerify == TrueStr {
        util.CliLogError(util.GetMessageWithOneParam(util.MSG_CLOSE_SKIP_SECURE_VERIFY_LOG_FOR_CONFIG, p.ProfileName))
    }
    p.SkipSecureVerify = FalseStr

    return nil
}

// 设置profile的project-id
func (p *Profile) SetProjectId(projectIdName, projectIdValue string) error {
    if projectIdValue != util.NullString {
        if regExp, err := regexp.MatchString(projectIdRegexp, projectIdValue); err != nil || !regExp {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, projectIdName, SupportAuthUrl))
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
    bytes, err := util.Base64Decode(p.ProjectId)
    if err != nil {
        return util.NullString, err
    }
    plainText, err := util.AesDecrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce), util.GCM)
    if err != nil {
        return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }
    return string(plainText), nil
}

// 设置profile的名称
func (p *Profile) setProfileName(profileName string) {
    if profileName != util.NullString {
        p.ProfileName = profileName
    }
}

// 设置profile的模式
func (p *Profile) SetAuthMode(authModeName, authModeValue string) error {
    if authModeValue != util.NullString {
        if !util.IsElemInSlice(authModeValue, ModeList) {
            return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, authModeName, util.LeftBracket+strings.Join(ModeList, util.VerticalLine)+util.RightBracket))
        }
        p.AuthMode = meta.AuthMode(authModeValue)
    }
    return nil
}

// 设置profile的domain-id
func (p *Profile) SetDomainId(domainIdName, domainIdValue string) error {
    if domainIdValue != util.NullString {
        if regExp, err := regexp.MatchString(domainIdRegexp, domainIdValue); err != nil || !regExp {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, domainIdName, SupportAuthUrl))
        }
        p.DomainId = domainIdValue
    }
    return nil
}

// 设置profile的security-token
func (p *Profile) SetEncryptSecurityToken(name string, securityTokenValue []byte) error {
    if len(securityTokenValue) == 0 {
        p.SecurityToken = util.NullString
    } else {
        cryptData, err := util.AesEncrypt(securityTokenValue, []byte(p.config.Crypter), []byte(p.config.Nonce), util.GCM)
        if err != nil {
            util.CLIDebug("Failed to encrypt security token.")
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, name))
        }
        p.SecurityToken = util.Base64Encode(cryptData)
    }
    return nil
}

// 获取解密后的临时token
func (p Profile) GetEncryptSecurityToken() (string, error) {
    if p.SecurityToken == util.NullString {
        return util.NullString, nil
    }
    bytes, err := util.Base64Decode(p.SecurityToken)
    if err != nil {
        return util.NullString, err
    }
    plainText, err := util.AesDecrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce), util.GCM)
    if err != nil {
        return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }
    return string(plainText), nil
}

// 设置加密的custom参数值
func (p *Profile) SetEncryptCustomValue(paramName, customValue string) (string, error) {
    if customValue != util.NullString {
        cryptData, err := util.AesEncrypt([]byte(customValue), []byte(p.config.Crypter), []byte(p.config.Nonce), util.GCM)
        if err != nil {
            util.CLIDebug("Failed to encrypt the custom parameter.")
            return util.NullString, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, paramName))
        }
        return util.Base64Encode(cryptData), nil
    }
    return util.NullString, nil
}

// 获取解密后的custom参数值
func (p Profile) GetEncryptCustomValue(customValue string) (string, error) {
    if customValue == util.NullString {
        return util.NullString, nil
    }
    bytes, err := util.Base64Decode(customValue)
    if err != nil {
        return util.NullString, err
    }
    plainText, err := util.AesDecrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce), util.GCM)
    if err != nil {
        return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }
    return string(plainText), nil
}

// 获取解密后的AK
func (p Profile) GetEncryptAccessKeyId() (string, error) {
    if p.AccessKeyId == util.NullString {
        return util.NullString, nil
    }
    bytes, err := util.Base64Decode(p.AccessKeyId)
    if err != nil {
        return util.NullString, err
    }
    plainText, err := util.AesDecrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce), util.GCM)
    if err != nil {
        return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }
    return string(plainText), nil
}

// 设置profile的AKSK,校验并加密AK和SK
func (p *Profile) SetEncryptAkAndSk(akName, skName string, accessParamValue, secretParamValue []byte) error {
    if len(accessParamValue) != 0 {
        cryptAk, err := util.AesEncrypt(accessParamValue, []byte(p.config.Crypter), []byte(p.config.Nonce), util.GCM)
        if err != nil {
            util.CLIDebug("Failed to encrypt AK.")
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, akName))
        }
        p.AccessKeyId = util.Base64Encode(cryptAk)
    }
    if len(secretParamValue) != 0 {
        cryptSk, err := util.AesEncrypt(secretParamValue, []byte(p.config.Crypter), []byte(p.config.Nonce), util.GCM)
        if err != nil {
            util.CLIDebug("Failed to encrypt SK.")
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, skName))
        }
        p.SecretAccessKey = util.Base64Encode(cryptSk)
    }
    return nil
}

// 获取解密后的SK
func (p *Profile) GetEncryptSecretAccessKey() (string, error) {
    if p.SecretAccessKey == util.NullString {
        return util.NullString, nil
    }
    bytes, err := util.Base64Decode(p.SecretAccessKey)
    if err != nil {
        return util.NullString, err
    }
    plainText, err := util.AesDecrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce), util.GCM)
    if err != nil {
        return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }
    return string(plainText), nil
}

// 添加配置信息
func (p *Profile) SetConfiguration(conf *Configuration) {
    p.config = conf
}

// 校验配置项的AK和SK是否为空
func (p Profile) IsAKSKValid() bool {
    return p.AccessKeyId != util.NullString && p.SecretAccessKey != util.NullString
}

// 校验配置项的cli-agency-domain-id/cli-agency-domain-name, cli-agency-name, cli-source-profile是否为空
func (p Profile) IsAgencyValid() bool {
    return (p.AgencyDomainId != util.NullString || p.AgencyDomainName != util.NullString) && p.AgencyName != util.NullString && p.SourceProfile != util.NullString
}

// 校验各模式下的参数
func (p Profile) IsValid() error {
    if len(p.AuthMode) == 0 {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, p.ProfileName, p.ProfileName))
    }
    switch p.AuthMode {
    case meta.Agency:
        if !p.IsAgencyValid() {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.Agency), AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName+util.Comma+SourceProfile))
        }
    case meta.AkSk:
        if !p.IsAKSKValid() {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli))
        }
    case meta.XAuthToken:
        if p.XAuthToken == util.NullString {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.XAuthToken), XAuthTokenWithCli))
        }
    case meta.EcsAgency:
        return nil
    default:
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeWithCli, BracketSliceToString(ModeList)))
    }

    return nil
}

func (p Profile) GetProfileEncryptAKSK() (accessKeyId, secretAccessKey string, err error) {
    accessKeyId, err = p.GetEncryptAccessKeyId()
    if err != nil {
        err = fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKey, err.Error()))
        return
    }
    secretAccessKey, err = p.GetEncryptSecretAccessKey()
    if err != nil {
        err = fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKey, err.Error()))
    }
    return
}

func (p Profile) GetProfileEncryptAKSKSecToken() (accessKeyId, secretAccessKey, securityToken string, err error) {
    accessKeyId, secretAccessKey, err = p.GetProfileEncryptAKSK()
    if err != nil {
        return
    }
    securityToken, err = p.GetEncryptSecurityToken()
    if err != nil {
        err = fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityToken, err.Error()))
    }
    return
}
