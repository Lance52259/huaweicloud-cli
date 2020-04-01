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
    Language        string        `json:"language"`
    OutputFormat    string        `json:"output"`

    config *Configuration /* all profile set */
}

func CreateProfile(profileName string) Profile {
    return Profile{
        ProfileName:  profileName,
        AuthMode:     meta.AKSK,
        Language:     "cn",
        Region:       "cn-north-1",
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
    fmt.Println("language       : ", p.Language)
    fmt.Println("output         : ", p.OutputFormat)
}

func (p Profile) ShowJson() {

    jsonByte, err := json.Marshal(p) //转换成JSON返回的是byte[]
    if nil != err {
        return
    }
    util.PrintPrettyJson(string(jsonByte))
}

func (p Profile) GetEncryptToken() string {

    plainText, _ := util.AesDecrypt(util.Base64Decode(p.XAuthToken), util.GCM, p.config.CryptKey)
    return string(plainText)
}

func (p *Profile) SetEncryptToken(token string) {

    cryptData, _ := util.AesEncrypt([]byte(token), util.GCM, p.config.CryptKey)
    p.XAuthToken = util.Base64Encode(cryptData)
}

func (p *Profile) setExpiredTime(expiredTime string) {
    p.ExpiresAt = expiredTime
}

func (p *Profile) SetProjectId(projectId string) {
    cryptData, _ := util.AesEncrypt([]byte(projectId), util.GCM, p.config.CryptKey)
    p.ProjectId = util.Base64Encode(cryptData)
}

func (p *Profile) GetProjectId() string {
    plainText, _ := util.AesDecrypt(util.Base64Decode(p.ProjectId), util.GCM, p.config.CryptKey)
    return string(plainText)
}

func (p *Profile) setAuthMode(authMode meta.AuthMode) {
    p.AuthMode = authMode
}

func (p *Profile) setRegion(regionId string) {
    p.Region = regionId
}

func (p *Profile) setOutputFormat(output string) {
    p.OutputFormat = output
}

func (p *Profile) setEncryptSecurityToken(stsToken string) {

    cryptData, _ := util.AesEncrypt([]byte(stsToken), util.GCM, p.config.CryptKey)
    p.SecurityToken = util.Base64Encode(cryptData)
}

func (p Profile) GetEncryptSecurityToken() string {

    plainText, _ := util.AesDecrypt(util.Base64Decode(p.SecurityToken), util.GCM, p.config.CryptKey)
    return string(plainText)
}

func (p Profile) GetEncryptAccessKeyId() string {

    plainText, _ := util.AesDecrypt(util.Base64Decode(p.AccessKeyId), util.GCM, p.config.CryptKey)
    return string(plainText)
}

func (p *Profile) SetEncryptAccessKeyId(AccessKeyId string) {

    cryptData, _ := util.AesEncrypt([]byte(AccessKeyId), util.GCM, p.config.CryptKey)
    p.AccessKeyId = util.Base64Encode(cryptData)
}

func (p *Profile) GetEncryptSecretAccessKey() string {

    plainText, _ := util.AesDecrypt(util.Base64Decode(p.SecretAccessKey), util.GCM, p.config.CryptKey)
    return string(plainText)
}

func (p *Profile) SetEncryptSecretAccessKey(SecretAccessKey string) {
    cryptData, _ := util.AesEncrypt([]byte(SecretAccessKey), util.GCM, p.config.CryptKey)
    p.SecretAccessKey = util.Base64Encode(cryptData)
}

func (p *Profile) SetConfiguration(conf *Configuration) {
    p.config = conf
}

func (p Profile) IsAKSKValid() bool {
    if 0 == len(p.AccessKeyId) || 0 == len(p.SecretAccessKey) {
        return false
    }

    return true
}

func (p Profile) IsValid() error {

    if 0 == len(p.AuthMode) {
        return fmt.Errorf("profile %s is invalid, run `hcloud configure show --profile=%s` check it", p.ProfileName, p.ProfileName)
    }

    switch p.AuthMode {
    case meta.AKSK:
        if !p.IsAKSKValid() {
            return fmt.Errorf("aksk can't be empty")
        }
    case meta.XAuthToken:
        if 0 == len(p.XAuthToken) {
            return fmt.Errorf("token can't be empty")
        }
    case meta.SECURITY_TOKEN:
        if !p.IsAKSKValid() {
            return fmt.Errorf("aksk can't be empty")
        }

        if 0 == len(p.SecurityToken) {
            return fmt.Errorf("securityToken can't be empty")
        }
    default:
        return fmt.Errorf("invalid auth mode")
    }

    return nil
}
