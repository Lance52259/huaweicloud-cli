package config

import (
	"../util"
	"encoding/json"
	"fmt"
)


type Profile struct {
	ProfileName     string             `json:"name"`
	AuthMode        AuthMode           `json:"mode"`
	AccessKeyId     string             `json:"accessKeyId"`
	SecretAccessKey string             `json:"secretAccessKey"`
	StsToken        string             `json:"stsToken"`
	XAuthToken      string             `json:"xAuthToken"`
	ExpiresAt       string             `json:"expiresAt"`
	Region          string             `json:"region"`
	Project         string             `json:"project"`
	Language        string             `json:"language"`
	OutputFormat    string             `json:"output"`

	config          *Configuration      /* all profile set */
}

func CreateProfile (profileName string) Profile {
	return Profile {
		ProfileName:  profileName,
		AuthMode:     AKSK,
		Language:     "cn",
		Region:       "cn-north-1",
		OutputFormat: "json",
	}
}

func (profile Profile) ShowTable() {
	fmt.Println("name           : ", profile.ProfileName)
	fmt.Println("mode           : ", profile.AuthMode)
	fmt.Println("accessKeyId    : ", profile.AccessKeyId)
	fmt.Println("secretAccessKey: ", profile.SecretAccessKey)
	fmt.Println("region         : ", profile.Region)
	fmt.Println("project        : ", profile.Project)
	fmt.Println("output         : ", profile.OutputFormat)
}

func (profile Profile) ShowJson() {

	jsonByte, _ := json.Marshal(profile) //转换成JSON返回的是byte[]
	util.PrintPrettyJson(string(jsonByte))
}

func (profile Profile) GetEncryptToken() string {

	plainText, _:= util.AesDecrypt(util.Base64Decode(profile.XAuthToken), util.GCM)
	return string(plainText)
}

func (profile *Profile) setEncryptToken(token string) {

	cryptData, _:= util.AesEncrypt([]byte(token), util.GCM)
	profile.XAuthToken = util.Base64Encode(cryptData)
}

func (profile *Profile) setExpiredTime(expiredTime string) {
	profile.ExpiresAt = expiredTime
}

func (profile *Profile) setProject(projectId string) {
	profile.Project = projectId
}

func (profile *Profile) setAuthMode(authMode AuthMode) {
	profile.AuthMode = authMode
}

func (profile *Profile) setRegion(regionId string) {
	profile.Region = regionId
}

func (profile *Profile) setOutputFormat(output string) {
	profile.OutputFormat = output
}

func (profile *Profile) setEncryptStsToken(stsToken string) {

	cryptData, _:= util.AesEncrypt([]byte(stsToken), util.GCM)
	profile.StsToken = util.Base64Encode(cryptData)
}

func (profile Profile) GetEncryptStsToken() string {

	plainText, _:= util.AesDecrypt(util.Base64Decode(profile.StsToken), util.GCM)
	return string(plainText)
}

func (profile Profile) GetEncryptAccessKeyId() string {

	plainText, _:= util.AesDecrypt(util.Base64Decode(profile.AccessKeyId), util.GCM)
	return string(plainText)
}

func (profile *Profile) setEncryptAccessKeyId(AccessKeyId string) {

	cryptData, _:= util.AesEncrypt([]byte(AccessKeyId), util.GCM)
	profile.AccessKeyId = util.Base64Encode(cryptData)
}

func (profile Profile) GetEncryptSecretAccessKey() string {

	plainText, _:= util.AesDecrypt(util.Base64Decode(profile.SecretAccessKey), util.GCM)
	return string(plainText)
}

func (profile *Profile) setEncryptSecretAccessKey(SecretAccessKey string) {
	cryptData, _:= util.AesEncrypt([]byte(SecretAccessKey), util.GCM)
	profile.SecretAccessKey = util.Base64Encode(cryptData)
}