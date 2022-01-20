// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package config

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "path/filepath"
    "testing"
    "time"
)

var paramMap = meta.UserParams{
    ProfileField:    &meta.UserParamValue{Value: "test", HasParsed: true},
    Mode:            &meta.UserParamValue{Value: string(meta.AkSk), HasParsed: true},
    AccessKey:       &meta.UserParamValue{Value: "TESTACCESSKEYIDNUM01", HasParsed: true},
    SecretKey:       &meta.UserParamValue{Value: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", HasParsed: true},
    Region:          &meta.UserParamValue{Value: "cn-north-1", HasParsed: true},
    SystemProjectId: &meta.UserParamValue{Value: "projectIdxxxxxxxxxxxxxxxxxxxx001", HasParsed: true},
}

func TestProfile_IsValid(t *testing.T) {
    p := &Profile{AuthMode: meta.AkSk, AccessKeyId: "AccessKeyId", SecretAccessKey: "SecretAccessKey"}
    err := p.IsValid()
    assert.Nil(t, err)

    p = &Profile{AuthMode: meta.AkSk, AccessKeyId: "AccessKeyId"}
    err = p.IsValid()
    assert.NotNil(t, err)

    p = &Profile{AuthMode: meta.AkSk, SecretAccessKey: "SecretAccessKey"}
    err = p.IsValid()
    assert.NotNil(t, err)

    p = &Profile{AuthMode: meta.XAuthToken, XAuthToken: "XAuthToken"}
    err = p.IsValid()
    assert.Nil(t, err)

    p = &Profile{AuthMode: meta.XAuthToken}
    err = p.IsValid()
    assert.NotNil(t, err)

    p = &Profile{AuthMode: meta.ObsAkSk}
    err = p.IsValid()
    assert.NotNil(t, err)
}

func TestProfile_GetEncryptToken(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    profileName := "test"
    paramMap := meta.UserParams{
        ProfileField: &meta.UserParamValue{Value: profileName, HasParsed: true},
        XAuthToken:   &meta.UserParamValue{Value: "1", HasParsed: true},
        Mode:         &meta.UserParamValue{Value: string(meta.XAuthToken), HasParsed: true},
    }
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(profileName)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    token, err := p.GetEncryptToken()
    assert.Nil(t, err)
    assert.Equal(t, "1", string(token))

    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
}

func TestProfile_GetEncryptSecurityToken(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    paramMap := meta.UserParams{
        ProfileFieldWithCli:    &meta.UserParamValue{Value: "test", HasParsed: true},
        ModeWithCli:            &meta.UserParamValue{Value: string(meta.XAuthToken), HasParsed: true},
        SecurityTokenWithCli:   &meta.UserParamValue{Value: "securityToken", HasParsed: true},
        XAuthTokenWithCli:      &meta.UserParamValue{Value: "XAuthToken", HasParsed: true},
        RegionWithCli:          &meta.UserParamValue{Value: "cn-north-1", HasParsed: true},
        SystemProjectIdWithCli: &meta.UserParamValue{Value: "projectIdxxxxxxxxxxxxxxxxxxxx001", HasParsed: true},
    }
    isSetErr, err := Set(paramMap)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AccessKeyWithCli+util.Comma+SecretKeyWithCli+util.Comma+SecurityTokenWithCli)))
    assert.True(t, isSetErr)

    paramMap[AccessKeyWithCli] = &meta.UserParamValue{Value: "TESTACCESSKEYIDNUM01", HasParsed: true}
    paramMap[SecretKeyWithCli] = &meta.UserParamValue{Value: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", HasParsed: true}
    isSetErr, err = Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileFieldWithCli].Value)
    assert.Nil(t, err)
    securityToken, err := p.GetEncryptSecurityToken()
    assert.Nil(t, err)
    assert.Equal(t, paramMap[SecurityTokenWithCli].Value, string(securityToken))

    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
}

func TestProfile_IsAKSKValid(t *testing.T) {
    p := &Profile{
        ProfileName:     "test",
        AuthMode:        meta.AkSk,
        AccessKeyId:     "AccessKeyId",
        SecretAccessKey: "SecretAccessKey",
        Region:          "cn-north-1",
    }
    assert.True(t, p.IsAKSKValid())
}
func TestProfile_GetEncryptSecretAccessKey(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField].Value)
    assert.Nil(t, err)
    secretAccessKey, err := p.GetEncryptSecretAccessKey()
    assert.Nil(t, err)
    assert.Equal(t, paramMap[SecretKey].Value, string(secretAccessKey))

    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
}

func TestProfile_GetEncryptAccessKeyId(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField].Value)
    assert.Nil(t, err)
    accessKeyId, err := p.GetEncryptAccessKeyId()
    assert.Nil(t, err)
    assert.Equal(t, paramMap[AccessKey].Value, string(accessKeyId))

    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
}

func TestProfile_SetEncryptSecretAccessKey(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField].Value)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = p.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX02"))
    assert.Nil(t, err)
    secretAccessKey, err := p.GetEncryptSecretAccessKey()
    assert.Nil(t, err)
    assert.Equal(t, "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX02", string(secretAccessKey))

    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
}

func TestProfile_SetEncryptAccessKeyId(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField].Value)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = p.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDXXX02"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    accessKeyId, err := p.GetEncryptAccessKeyId()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "TESTACCESSKEYIDXXX02", string(accessKeyId))

    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
}

func TestProfile_setEncryptSecurityToken(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    paramMap := meta.UserParams{
        ProfileField:    &meta.UserParamValue{Value: "test", HasParsed: true},
        Mode:            &meta.UserParamValue{Value: string(meta.AkSk), HasParsed: true},
        SecurityToken:   &meta.UserParamValue{Value: "securityToken", HasParsed: true},
        Region:          &meta.UserParamValue{Value: "cn-north-1", HasParsed: true},
        AccessKey:       &meta.UserParamValue{Value: "TESTACCESSKEYIDNUM01", HasParsed: true},
        SecretKey:       &meta.UserParamValue{Value: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", HasParsed: true},
        SystemProjectId: &meta.UserParamValue{Value: "projectIdxxxxxxxxxxxxxxxxxxxx001", HasParsed: true},
    }
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, isSetErr)

    tempProfile, err := GetProfile(paramMap[ProfileField].Value)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    securityToken, err := tempProfile.GetEncryptSecurityToken()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "securityToken", string(securityToken))
    err = tempProfile.SetEncryptSecurityToken(SecurityToken, []byte("securityTokenNew"))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    securityToken, err = tempProfile.GetEncryptSecurityToken()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "securityTokenNew", string(securityToken))
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
}

func TestProfile_SetEncryptToken(t *testing.T) {
    paramMap := meta.UserParams{
        ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
        Mode:         &meta.UserParamValue{Value: string(meta.XAuthToken), HasParsed: true},
        XAuthToken:   &meta.UserParamValue{Value: "token", HasParsed: true},
    }
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField].Value)
    assert.Nil(t, err)

    err = p.SetEncryptToken(XAuthToken, []byte("tokenNew"))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    token, err := p.GetEncryptToken()
    assert.Nil(t, err)
    assert.Equal(t, "tokenNew", string(token))

    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
}

func TestCreateProfile(t *testing.T) {
    profile := CreateProfile("default")
    assert.Equal(t, "default", profile.ProfileName)
}

func TestSetExpiredTime(t *testing.T) {
    profile := CreateProfile("default")
    profile.setExpiredTime(time.Now().Format(time.RFC3339Nano))
    time.Sleep(time.Nanosecond)
    assert.True(t, time.Now().Format(time.RFC3339Nano) > profile.ExpiresAt)
}

func TestSetDomainId(t *testing.T) {
    profile := CreateProfile("default")
    err := profile.SetDomainId(DomainId, "domainIdxxxxxxxxxxxxxxxxxxxxx001")
    assert.Nil(t, err)
    assert.Equal(t, "domainIdxxxxxxxxxxxxxxxxxxxxx001", profile.DomainId)
    err = profile.SetDomainId(DomainId, "123")
    assert.NotNil(t, err)
}
