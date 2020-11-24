// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package config

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "os"
    "testing"
    "time"
)

func TestProfile_IsValid(t *testing.T) {

    p := &Profile{
        ProfileName:     "test",
        AuthMode:        meta.AkSk,
        AccessKeyId:     "AccessKeyId",
        SecretAccessKey: "SecretAccessKey",
        Region:          "cn-north-1",
    }

    err := p.IsValid()
    assert.Equal(t, err, nil)

    p = &Profile{
        ProfileName: "test",
        AuthMode:    meta.XAuthToken,
        XAuthToken:  "XAuthToken",
        Region:      "cn-north-1",
    }

    err = p.IsValid()
    assert.Equal(t, err, nil)

    p = &Profile{
        ProfileName: "test",
        AuthMode:    meta.XAuthToken,
        XAuthToken:  "",
        Region:      "cn-north-1",
    }

    err = p.IsValid()
    assert.NotNilf(t, err, "error message %s", err)

    p = &Profile{
        ProfileName:     "test",
        AuthMode:        meta.AkSk,
        AccessKeyId:     "",
        SecretAccessKey: "SecretAccessKey",
        Region:          "cn-north-1",
    }

    err = p.IsValid()
    assert.NotNilf(t, err, "error message %s", err)

    p = &Profile{
        ProfileName:     "test",
        AuthMode:        meta.AkSk,
        AccessKeyId:     "AccessKeyId",
        SecretAccessKey: "",
        Region:          "cn-north-1",
    }

    err = p.IsValid()
    assert.NotNilf(t, err, "error message %s", err)

    p = &Profile{
        ProfileName:     "test",
        AuthMode:        meta.AkSk,
        AccessKeyId:     "AccessKeyId",
        SecretAccessKey: "SecretAccessKey",
        Region:          "",
    }

    err = p.IsValid()
    assert.Nil(t, err)
}

func TestProfile_GetEncryptToken(t *testing.T) {
    meta.SetDefaultPath()
    paramMap := make(map[string]string)
    tokenValue := "1"
    profileName := "test"
    paramMap[ProfileField] = profileName
    paramMap[XAuthToken] = tokenValue
    paramMap[Mode] = string(meta.XAuthToken)

    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(profileName, ProfileField)
    assert.Nil(t, err)
    token, err := p.GetEncryptToken()
    assert.Nil(t, err)
    assert.Equal(t, tokenValue, token)

    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func TestProfile_GetEncryptSecurityToken(t *testing.T) {
    meta.SetDefaultPath()
    paramMap := map[string]string{
        ProfileField:    "test",
        Mode:            string(meta.XAuthToken),
        SecurityToken:   "securityToken",
        XAuthToken:      "XAuthToken",
        Region:          "cn-north-1",
        SystemProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
    }
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField], ProfileField)
    assert.Nil(t, err)
    securityToken, err := p.GetEncryptSecurityToken()
    assert.Nil(t, err)
    assert.Equal(t, paramMap[SecurityToken], securityToken)

    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func TestProfile_IsAKSKValid(t *testing.T) {
    p := &Profile{
        ProfileName:     "test",
        AuthMode:        meta.AkSk,
        AccessKeyId:     "AccessKeyId",
        SecretAccessKey: "SecretAccessKey",
        Region:          "cn-north-1",
    }
    assert.Equal(t, true, p.IsAKSKValid())
}
func TestProfile_GetEncryptSecretAccessKey(t *testing.T) {
    meta.SetDefaultPath()
    paramMap := map[string]string{
        ProfileField:    "test",
        Mode:            string(meta.AkSk),
        AccessKey:       "TESTACCESSKEYIDNUM01",
        SecretKey:       "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        Region:          "cn-north-1",
        SystemProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
    }

    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField], ProfileField)
    assert.Nil(t, err)
    secretAccessKey, err := p.GetEncryptSecretAccessKey()
    assert.Nil(t, err)
    assert.Equal(t, paramMap[SecretKey], secretAccessKey)

    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func TestProfile_GetEncryptAccessKeyId(t *testing.T) {
    meta.SetDefaultPath()
    paramMap := map[string]string{
        ProfileField:    "test",
        Mode:            string(meta.AkSk),
        AccessKey:       "TESTACCESSKEYIDNUM01",
        SecretKey:       "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        Region:          "cn-north-1",
        SystemProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
    }

    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField], ProfileField)
    assert.Nil(t, err)
    accessKeyId, err := p.GetEncryptAccessKeyId()
    assert.Nil(t, err)
    assert.Equal(t, paramMap[AccessKey], accessKeyId)

    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func TestProfile_SetEncryptSecretAccessKey(t *testing.T) {
    meta.SetDefaultPath()
    paramMap := map[string]string{
        ProfileField:    "test",
        Mode:            string(meta.AkSk),
        AccessKey:       "TESTACCESSKEYIDNUM01",
        SecretKey:       "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        Region:          "cn-north-1",
        SystemProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
    }

    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField], ProfileField)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = p.SetEncryptAkAndSk("TESTACCESSKEYIDXXX01", "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX02")
    assert.Nil(t, err)
    secretAccessKey, err := p.GetEncryptSecretAccessKey()
    assert.Nil(t, err)
    assert.Equal(t, "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX02", secretAccessKey)

    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func TestProfile_SetEncryptAccessKeyId(t *testing.T) {
    meta.SetDefaultPath()
    paramMap := map[string]string{
        ProfileField:    "test",
        Mode:            string(meta.AkSk),
        AccessKey:       "TESTACCESSKEYIDNUM01",
        SecretKey:       "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        Region:          "cn-north-1",
        SystemProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
    }

    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField], ProfileField)
    assert.Nil(t, err)
    err = p.SetEncryptAkAndSk("TESTACCESSKEYIDXXX02", "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
    assert.Nil(t, err)
    accessKeyId, err := p.GetEncryptAccessKeyId()
    assert.Nil(t, err)
    assert.Equal(t, "TESTACCESSKEYIDXXX02", accessKeyId)

    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func TestProfile_setEncryptSecurityToken(t *testing.T) {
    meta.SetDefaultPath()
    paramMap := map[string]string{
        ProfileField:    "test",
        Mode:            string(meta.XAuthToken),
        SecurityToken:   "securityToken",
        Region:          "cn-north-1",
        XAuthToken:      "XAuthToken",
        SystemProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
    }
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField], ProfileField)
    assert.Nil(t, err)
    securityToken, err := p.GetEncryptSecurityToken()
    assert.Nil(t, err)
    assert.Equal(t, "securityToken", securityToken)
    p.setEncryptSecurityToken("securityTokenNew")
    securityToken, err = p.GetEncryptSecurityToken()
    assert.Nil(t, err)
    assert.Equal(t, "securityTokenNew", securityToken)
    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func TestProfile_SetEncryptToken(t *testing.T) {
    paramMap := map[string]string{
        ProfileField: "test",
        Mode:         string(meta.XAuthToken),
        XAuthToken:   "token",
    }
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField], ProfileField)
    assert.Nil(t, err)

    p.SetEncryptToken("tokenNew")
    token, err := p.GetEncryptToken()
    assert.Nil(t, err)
    assert.Equal(t, "tokenNew", token)

    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func TestCreateProfile(t *testing.T) {
    profile := CreateProfile("default")
    assert.Equal(t, "default", profile.ProfileName)
}

func TestSetExpiredTime(t *testing.T) {
    profile := CreateProfile("default")
    profile.setExpiredTime(time.Now().Format(time.RFC3339Nano))
    time.Sleep(time.Nanosecond)
    assert.Equal(t, true, time.Now().Format(time.RFC3339Nano) > profile.ExpiresAt)
}

func TestSetDomainId(t *testing.T) {
    profile := CreateProfile("default")
    err := profile.SetDomainId("domainIdxxxxxxxxxxxxxxxxxxxxx001")
    assert.Nil(t, err)
    assert.Equal(t, "domainIdxxxxxxxxxxxxxxxxxxxxx001", profile.DomainId)
    err = profile.SetDomainId("123")
    assert.NotNil(t, err)
}
