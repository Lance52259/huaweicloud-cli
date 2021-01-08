// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package config

import (
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "regexp"
    "strconv"
)

type Profile struct {
    ProfileName     string        `json:"name"`
    AuthMode        meta.AuthMode `json:"mode"`
    AccessKeyId     string        `json:"accessKeyId"`
    SecretAccessKey string        `json:"secretAccessKey"`
    SecurityToken   string        `json:"securityToken"`
    XAuthToken      string        `json:"xAuthToken"`
    ExpiresAt       string        `json:"expiresAt"`
    Region          string        `json:"region"`
    ProjectId       string        `json:"projectId"`
    DomainId        string        `json:"domainId"`
    ReadTimeout     int           `json:"readTimeout"`
    ConnectTimeout  int           `json:"connectTimeout"`
    RetryCount      int           `json:"retryCount"`
    config          *Configuration // all profile set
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
    plainText, err := util.AesDecrypt(bytes, util.GCM, p.config.Crypter, p.config.Nonce)
    if err != nil {
        return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }
    return string(plainText), nil
}

// 设置profile的token
func (p *Profile) SetEncryptToken(token string) error {
    if token != util.NullString {
        cryptData, err := util.AesEncrypt([]byte(token), util.GCM, p.config.Crypter, p.config.Nonce)
        if err != nil {
            util.CLIDebug("Failed to set encrypt token.")
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, XAuthToken+util.RefSeparator+XAuthTokenWithCli))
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

// 设置profile的readTimeout值
func (p *Profile) setReadTimeout(readTimeout string) error {
    if readTimeout == util.NullString {
        if p.ReadTimeout == 0 {
            p.ReadTimeout = DefaultReadTimeout
        }
        return nil
    }
    timeout, err := strconv.Atoi(readTimeout)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, fmt.Sprintf(" %s <%s> ", ReadTimeout, ReadTimeoutWithCli)))
    }
    p.ReadTimeout = timeout
    return nil
}

// 设置profile的connectTimeout值
func (p *Profile) setConnectTimeout(connectTimeout string) error {
    if connectTimeout == util.NullString {
        if p.ConnectTimeout == 0 {
            p.ConnectTimeout = DefaultConnectTimeout
        }
        return nil
    }
    timeout, err := strconv.Atoi(connectTimeout)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, fmt.Sprintf(" %s <%s> ", ConnectTimeout, ConnectTimeoutWithCli)))
    }
    p.ConnectTimeout = timeout
    return nil
}

// 设置profile的retryCount值
func (p *Profile) SetRetryCount(retryCount int) {
    p.RetryCount = retryCount
}

// 设置profile的project-id
func (p *Profile) SetProjectId(projectId string) error {
    if projectId != util.NullString {
        if regExp, err := regexp.MatchString(projectIdRegexp, projectId); err != nil || !regExp {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, SystemProjectId, projectId, SupportAuthUrl))
        }
        p.ProjectId = projectId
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
    plainText, err := util.AesDecrypt(bytes, util.GCM, p.config.Crypter, p.config.Nonce)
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
func (p *Profile) setAuthMode(authMode meta.AuthMode) error {
    if string(authMode) != util.NullString {
        if authMode != meta.AkSk && authMode != meta.XAuthToken {
            return util.UseError.FomatError(util.GetMessageWithThreeParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, Mode, string(authMode), modeOptions))
        }
        p.AuthMode = authMode
    }
    return nil
}

// 设置profile的domain-id
func (p *Profile) SetDomainId(domainId string) error {
    if domainId != util.NullString {

        if regExp, err := regexp.MatchString(domainIdRegexp, domainId); err != nil || !regExp {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, DomainId+util.RefSeparator+DomainIdWithCli, domainId, SupportAuthUrl))
        }
        p.DomainId = domainId
    }
    return nil
}

// 设置profile的security-token
func (p *Profile) setEncryptSecurityToken(stsToken string) error {
    if stsToken != util.NullString {
        cryptData, err := util.AesEncrypt([]byte(stsToken), util.GCM, p.config.Crypter, p.config.Nonce)
        if err != nil {
            util.CLIDebug("Failed to set encrypt security token.")
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, SecurityToken+util.RefSeparator+SecurityTokenWithCli))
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
    plainText, err := util.AesDecrypt(bytes, util.GCM, p.config.Crypter, p.config.Nonce)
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
    plainText, err := util.AesDecrypt(bytes, util.GCM, p.config.Crypter, p.config.Nonce)
    if err != nil {
        return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }
    return string(plainText), nil
}

// 设置profile的AKSK,校验并加密AK和SK
func (p *Profile) SetEncryptAkAndSk(AccessKeyId, SecretAccessKey string) error {
    if AccessKeyId != util.NullString {
        cryptAk, err := util.AesEncrypt([]byte(AccessKeyId), util.GCM, p.config.Crypter, p.config.Nonce)
        if err != nil {
            util.CLIDebug("Failed to set encrypt AK.")
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, AccessKey+util.RefSeparator+AccessKeyWithCli))
        }
        p.AccessKeyId = util.Base64Encode(cryptAk)
    }
    if SecretAccessKey != util.NullString {
        cryptSk, err := util.AesEncrypt([]byte(SecretAccessKey), util.GCM, p.config.Crypter, p.config.Nonce)
        if err != nil {
            util.CLIDebug("Failed to set encrypt SK.")
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, SecretKey+util.RefSeparator+SecretKeyWithCli))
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
    plainText, err := util.AesDecrypt(bytes, util.GCM, p.config.Crypter, p.config.Nonce)
    if err != nil {
        return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }
    return string(plainText), nil
}

// 添加配置信息
func (p *Profile) SetConfiguration(conf *Configuration) {
    p.config = conf
}

// 校验AK和SK是否为空
func (p Profile) IsAKSKValid() bool {
    if len(p.AccessKeyId) == 0 || len(p.SecretAccessKey) == 0 {
        return false
    }

    return true
}

// 校验各模式下的参数
func (p Profile) IsValid() error {
    if len(p.AuthMode) == 0 {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, p.ProfileName, p.ProfileName))
    }

    switch p.AuthMode {
    case meta.AkSk:
        if !p.IsAKSKValid() {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, string(meta.AkSk), AccessKey+util.Comma+SecretKey))
        }
    case meta.XAuthToken:
        if len(p.XAuthToken) == 0 {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, string(meta.XAuthToken), XAuthToken))
        }
    case meta.SecurityToken:
        if !p.IsAKSKValid() {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, string(meta.SecurityToken), AccessKey+util.Comma+SecretKey))
        }

        if len(p.SecurityToken) == 0 {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, string(meta.SecurityToken), SecurityToken))
        }
    default:
        return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, Mode, string(p.AuthMode), modeOptions))
    }

    return nil
}

func (p Profile) GetProfileEncryptAKSK() (accessKeyId, secretAccessKey string, err error) {
    accessKeyId, err = p.GetEncryptAccessKeyId()
    if err != nil {
        err = util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKey, err.Error()))
        return
    }
    secretAccessKey, err = p.GetEncryptSecretAccessKey()
    if err != nil {
        err = util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKey, err.Error()))
        return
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
        err = util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityToken, err.Error()))
        return
    }
    return
}
