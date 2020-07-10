package config

import (
    "encoding/json"
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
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
    OutputFormat    string        `json:"output"`


    config *Configuration /* all profile set */
}

func CreateProfile(profileName string) Profile {
    return Profile{
        ProfileName:  profileName,
        AuthMode:     meta.AKSK,
        OutputFormat: "json",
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
    p.ExpiresAt = expiredTime
}

func (p *Profile) SetProjectId(projectId string) {
    p.ProjectId = projectId
}

// 工具升级时，将原始配置文件中的projectId解密后重新存储
func (p Profile) GetProjectId() string {
    plainText, _ := util.AesDecrypt(util.Base64Decode(p.ProjectId), util.GCM, p.config.Crypter)
    return string(plainText)
}

func (p *Profile) setAuthMode(authMode meta.AuthMode) {
    p.AuthMode = authMode
}

func (p *Profile) setRegion(regionId string) {
    p.Region = regionId
}

func (p *Profile) SetDomainId(domainId string) {
    p.DomainId = domainId
}

func (p *Profile) setOutputFormat(output string) {
    p.OutputFormat = output
}

func (p *Profile) setEncryptSecurityToken(stsToken string) {

    cryptData, _ := util.AesEncrypt([]byte(stsToken), util.GCM, p.config.Crypter)
    p.SecurityToken = util.Base64Encode(cryptData)
}

func (p Profile) GetEncryptSecurityToken() string {

    plainText, _ := util.AesDecrypt(util.Base64Decode(p.SecurityToken), util.GCM, p.config.Crypter)
    return string(plainText)
}

func (p Profile) GetEncryptAccessKeyId() string {
    plainText, _ := util.AesDecrypt(util.Base64Decode(p.AccessKeyId), util.GCM, p.config.Crypter)
    return string(plainText)
}

func (p *Profile) SetEncryptAccessKeyId(AccessKeyId string) {

    cryptData, _ := util.AesEncrypt([]byte(AccessKeyId), util.GCM, p.config.Crypter)
    p.AccessKeyId = util.Base64Encode(cryptData)
}

func (p *Profile) GetEncryptSecretAccessKey() string {

    plainText, _ := util.AesDecrypt(util.Base64Decode(p.SecretAccessKey), util.GCM, p.config.Crypter)
    return string(plainText)
}

func (p *Profile) SetEncryptSecretAccessKey(SecretAccessKey string) {
    cryptData, _ := util.AesEncrypt([]byte(SecretAccessKey), util.GCM, p.config.Crypter)
    p.SecretAccessKey = util.Base64Encode(cryptData)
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
        return fmt.Errorf(util.GetMessage2(util.MSG_CONFIG_PROFILE_INVALID_ERROR, Language, p.ProfileName, p.ProfileName))
    }

    switch p.AuthMode {
    case meta.AKSK:
        if !p.IsAKSKValid() {
            return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_PARAM_EMPTY_ERROR, Language, ACCESS_KEY+Comma+SECRET_KEY))
        }
    case meta.XAuthToken:
        if len(p.XAuthToken) == 0 {
            return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_PARAM_EMPTY_ERROR, Language, string(meta.XAuthToken)))
        }
    case meta.SECURITY_TOKEN:
        if !p.IsAKSKValid() {
            return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_PARAM_EMPTY_ERROR, Language, ACCESS_KEY+Comma+SECRET_KEY))
        }

        if len(p.SecurityToken) == 0 {
            return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_PARAM_EMPTY_ERROR, Language, SECURITY_TOKEN))
        }
    default:
        return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_MODE_UNSUPPORT_ERROR, Language, string(p.AuthMode)))
    }

    return nil
}
