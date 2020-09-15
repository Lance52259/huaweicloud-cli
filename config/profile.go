package config

import (
    "encoding/json"
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "regexp"
    "strings"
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
    //  abandoned field
    OutputFormat string `json:"output"`

    config *Configuration /* all profile set */
}

func CreateProfile(profileName string) Profile {
    return Profile{
        ProfileName:  profileName,
        AuthMode:     meta.AkSk,
        OutputFormat: JsonFormat,
    }
}

func (p Profile) ShowTable() {
    fmt.Println("name           : ", p.ProfileName)
    fmt.Println("mode           : ", p.AuthMode)
    fmt.Println("accessKeyId    : ", p.AccessKeyId)
    fmt.Println("secretAccessKey: ", p.SecretAccessKey)
    fmt.Println("region         : ", p.Region)
    fmt.Println("projectId      : ", p.ProjectId)
    fmt.Println("output         : ", p.OutputFormat)
}

func (p Profile) ShowJson() {
    jsonByte, err := json.Marshal(p) // 转换成JSON返回的是byte[]
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte))
}

func (p Profile) GetEncryptToken() string {

    plainText, _ := util.AesDecrypt(util.Base64Decode(p.XAuthToken), util.GCM, p.config.Crypter)
    return string(plainText)
}

func (p *Profile) SetEncryptToken(token string) {

    cryptData, _ := util.AesEncrypt([]byte(token), util.GCM, p.config.Crypter)
    p.XAuthToken = util.Base64Encode(cryptData)
}

func (p *Profile) setExpiredTime(expiredTime string) {
    if expiredTime != NullString {
        p.ExpiresAt = expiredTime
    }
}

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

func (p *Profile) setAuthMode(authMode meta.AuthMode) error {
    if modeStr := string(authMode); modeStr != NullString {
        if !strings.EqualFold(modeStr, string(meta.AkSk)) && !strings.EqualFold(modeStr, string(meta.XAuthToken)) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_MODE_UNSUPPORT_ERROR, Language, modeStr))
        }
        p.AuthMode = authMode
    }
    return nil
}

func (p *Profile) setRegion(regionId string) error {
    if regionId != NullString {
        if regExp, err := regexp.MatchString(regionRegexp, regionId); err != nil || !regExp {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, Language, Region, regionId, SupportUrl))
        }
        p.Region = regionId
    }
    return nil
}

func (p *Profile) SetDomainId(domainId string) error {
    if domainId != NullString {

        if regExp, err := regexp.MatchString(domainIdRegexp, domainId); err != nil || !regExp {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, Language, DomainId, domainId, SupportUrl))
        }
        p.DomainId = domainId
    }
    return nil
}

func (p *Profile) setOutputFormat(output string) error {
    if output != NullString {
        if !strings.EqualFold(output, outputRegexp) {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_OUTPUT_USAGE_TIP, Language, Output, output))
        }
        p.OutputFormat = output
    }
    return nil
}

func (p *Profile) setEncryptSecurityToken(stsToken string) {
    if stsToken != NullString {
        cryptData, _ := util.AesEncrypt([]byte(stsToken), util.GCM, p.config.Crypter)
        p.SecurityToken = util.Base64Encode(cryptData)
    }
}

func (p Profile) GetEncryptSecurityToken() string {

    plainText, _ := util.AesDecrypt(util.Base64Decode(p.SecurityToken), util.GCM, p.config.Crypter)
    return string(plainText)
}

func (p Profile) GetEncryptAccessKeyId() string {
    plainText, _ := util.AesDecrypt(util.Base64Decode(p.AccessKeyId), util.GCM, p.config.Crypter)
    return string(plainText)
}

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

func (p *Profile) GetEncryptSecretAccessKey() string {

    plainText, _ := util.AesDecrypt(util.Base64Decode(p.SecretAccessKey), util.GCM, p.config.Crypter)
    return string(plainText)
}

func (p *Profile) SetConfiguration(conf *Configuration) {
    p.config = conf
}

func (p Profile) IsAKSKValid() bool {
    if len(p.AccessKeyId) == 0 || len(p.SecretAccessKey) == 0 {
        return false
    }

    return true
}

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
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_MODE_UNSUPPORT_ERROR, Language, string(p.AuthMode)))
    }

    return nil
}
