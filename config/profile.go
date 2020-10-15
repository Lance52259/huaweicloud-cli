// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package config

import (
    "encoding/json"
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
    config          *Configuration /* all profile set */
}

// 创建profile对象
func CreateProfile(profileName string) Profile {
    return Profile{
        ProfileName: profileName,
    }
}

// json形式输出配置信息
func (p Profile) ShowJson() {
    jsonByte, err := json.Marshal(p) // 转换成JSON返回的是byte[]
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte))
}

// 获取解密后token
func (p Profile) GetEncryptToken() string {
    plainText, _ := util.AesDecrypt(util.Base64Decode(p.XAuthToken), util.GCM, p.config.Crypter)
    return string(plainText)
}

// 设置profile的token
func (p *Profile) SetEncryptToken(token string) {
    cryptData, _ := util.AesEncrypt([]byte(token), util.GCM, p.config.Crypter)
    p.XAuthToken = util.Base64Encode(cryptData)
}

func (p *Profile) setExpiredTime(expiredTime string) {
    if expiredTime != NullString {
        p.ExpiresAt = expiredTime
    }
}

// 设置profile的readTimeout值
func (p *Profile) setReadTimeout(readTimeout string) error {
    if readTimeout == NullString && p.ReadTimeout != 0 {
        return nil
    }
    if readTimeout == NullString {
        p.ReadTimeout = DefaultReadTimeout
        return nil
    }
    timeout, err := strconv.Atoi(readTimeout)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, Language, fmt.Sprintf(" %s <%s> ", ReadTimeout, ReadTimeoutWithCli)))
    }
    if timeout > MaxReadTimeout {
        p.ReadTimeout = MaxReadTimeout
    } else {
        p.ReadTimeout = timeout
    }
    return nil
}

// 设置profile的connectTimeout值
func (p *Profile) setConnectTimeout(connectTimeout string) error {
    if connectTimeout == NullString && p.ConnectTimeout != 0 {
        return nil
    }
    if connectTimeout == NullString {
        p.ConnectTimeout = DefaultConnectTimeout
        return nil
    }
    timeout, err := strconv.Atoi(connectTimeout)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, Language, fmt.Sprintf(" %s <%s> ", ConnectTimeout, ConnectTimeoutWithCli)))
    }
    if timeout > MaxConnectTimeout {
        p.ConnectTimeout = MaxConnectTimeout
    } else {
        p.ConnectTimeout = timeout
    }
    return nil
}

// 设置profile的project-id
func (p *Profile) SetProjectId(projectId string) error {
    if projectId != NullString {
        if regExp, err := regexp.MatchString(projectIdRegexp, projectId); err != nil || !regExp {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, Language, SystemProjectId, projectId, SupportUrl))
        }
        p.ProjectId = projectId
    }
    return nil
}

// 工具升级时，将原始配置文件中的projectId解密后重新存储
func (p Profile) GetProjectId() string {
    plainText, _ := util.AesDecrypt(util.Base64Decode(p.ProjectId), util.GCM, p.config.Crypter)
    return string(plainText)
}

// 设置profile的名称
func (p *Profile) setProfileName(profileName string) {
    if profileName != NullString {
        p.ProfileName = profileName
    }
}

// 设置profile的模式
func (p *Profile) setAuthMode(authMode meta.AuthMode) error {
    if string(authMode) != NullString {
        if authMode != meta.AkSk && authMode != meta.XAuthToken {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_MODE_UNSUPPORT_ERROR, Language, Mode, string(authMode)))
        }
        p.AuthMode = authMode
    }
    return nil
}

// 设置profile的domain-id
func (p *Profile) SetDomainId(domainId string) error {
    if domainId != NullString {

        if regExp, err := regexp.MatchString(domainIdRegexp, domainId); err != nil || !regExp {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, Language, DomainId, domainId, SupportUrl))
        }
        p.DomainId = domainId
    }
    return nil
}

// 设置profile的security-token
func (p *Profile) setEncryptSecurityToken(stsToken string) {
    if stsToken != NullString {
        cryptData, _ := util.AesEncrypt([]byte(stsToken), util.GCM, p.config.Crypter)
        p.SecurityToken = util.Base64Encode(cryptData)
    }
}

// 获取解密后的临时token
func (p Profile) GetEncryptSecurityToken() string {
    plainText, _ := util.AesDecrypt(util.Base64Decode(p.SecurityToken), util.GCM, p.config.Crypter)
    return string(plainText)
}

// 加密AK
func (p Profile) GetEncryptAccessKeyId() string {
    plainText, _ := util.AesDecrypt(util.Base64Decode(p.AccessKeyId), util.GCM, p.config.Crypter)
    return string(plainText)
}

// 设置profile的AKSK,校验并加密AK和SK
func (p *Profile) SetEncryptAkAndSk(AccessKeyId, SecretAccessKey string) error {
    if regExp, err := regexp.MatchString(AccessKeyRegexp, AccessKeyId); err != nil || !regExp {
        return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, Language, AccessKey, AccessKeyId, SupportUrl))
    }
    if regExp, err := regexp.MatchString(secretKeyRegexp, SecretAccessKey); err != nil || !regExp {
        return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, Language, SecretKey, SecretAccessKey, SupportUrl))
    }
    cryptAk, _ := util.AesEncrypt([]byte(AccessKeyId), util.GCM, p.config.Crypter)
    p.AccessKeyId = util.Base64Encode(cryptAk)
    cryptSk, _ := util.AesEncrypt([]byte(SecretAccessKey), util.GCM, p.config.Crypter)
    p.SecretAccessKey = util.Base64Encode(cryptSk)
    return nil
}

// 获取解密后的临时token
func (p *Profile) GetEncryptSecretAccessKey() string {
    plainText, _ := util.AesDecrypt(util.Base64Decode(p.SecretAccessKey), util.GCM, p.config.Crypter)
    return string(plainText)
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
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, Language, p.ProfileName, p.ProfileName))
    }

    switch p.AuthMode {
    case meta.AkSk:
        if !p.IsAKSKValid() {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, Language, AccessKey+Comma+SecretKey))
        }
    case meta.XAuthToken:
        if len(p.XAuthToken) == 0 {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, Language, string(meta.XAuthToken)))
        }
    case meta.SecurityToken:
        if !p.IsAKSKValid() {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, Language, AccessKey+Comma+SecretKey))
        }

        if len(p.SecurityToken) == 0 {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, Language, SecurityToken))
        }
    default:
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_MODE_UNSUPPORT_ERROR, Language, Mode, string(p.AuthMode)))
    }

    return nil
}
