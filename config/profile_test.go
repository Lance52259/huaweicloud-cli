package config

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "testing"
    "time"
)

func TestProfile_IsValid(t *testing.T) {

    p := &Profile{
        ProfileName:     "test",
        AuthMode:        meta.AKSK,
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
        AuthMode:        meta.AKSK,
        AccessKeyId:     "",
        SecretAccessKey: "SecretAccessKey",
        Region:          "cn-north-1",
    }

    err = p.IsValid()
    assert.NotNilf(t, err, "error message %s", err)

    p = &Profile{
        ProfileName:     "test",
        AuthMode:        meta.AKSK,
        AccessKeyId:     "AccessKeyId",
        SecretAccessKey: "",
        Region:          "cn-north-1",
    }

    err = p.IsValid()
    assert.NotNilf(t, err, "error message %s", err)

    p = &Profile{
        ProfileName:     "test",
        AuthMode:        meta.AKSK,
        AccessKeyId:     "AccessKeyId",
        SecretAccessKey: "SecretAccessKey",
        Region:          "",
    }

    err = p.IsValid()
    assert.Nil(t, err)

    p.setExpiredTime("2020-12-31 23:59:59")
    p.setRegion("br-iaas-odin1")
}

func TestProfile_GetEncryptToken(t *testing.T) {
    paramMap := make(map[string]string)
    tokenValue := "1"
    profileName := "test"
    paramMap["profile"] = profileName
    paramMap["X-Auth-Token"] = tokenValue
    paramMap["mode"] = string(meta.XAuthToken)

    err := Set(paramMap)
    assert.Nil(t, err)

    p, err := GetProfile(profileName)
    assert.Nil(t, err)
    assert.Equal(t, tokenValue, p.GetEncryptToken())

    deleteConfiguration()
}

func TestProfile_GetEncryptSecurityToken(t *testing.T) {
    paramMap := map[string]string{
        "profile" : "test",
        "mode" : string(meta.XAuthToken),
        "SecurityToken" : "securityToken",
        "region" : "cn-north-1",
        "project-id" : "123",
    }
    err := Set(paramMap)
    assert.Nil(t, err)

    p, err := GetProfile(paramMap["profile"])
    assert.Nil(t, err)
    assert.Equal(t, paramMap["securityToken"], p.GetEncryptSecurityToken())

    deleteConfiguration()
}

func TestProfile_IsAKSKValid(t *testing.T) {
    p := &Profile{
        ProfileName:     "test",
        AuthMode:        meta.AKSK,
        AccessKeyId:     "AccessKeyId",
        SecretAccessKey: "SecretAccessKey",
        Region:          "cn-north-1",
    }
    assert.Equal(t,true,p.IsAKSKValid())
}
func TestProfile_GetEncryptSecretAccessKey(t *testing.T) {
    paramMap := map[string]string{
        "profile" : "test",
        "mode" : string(meta.AKSK),
        "access-key" : "accessKeyId",
        "secret-key" : "secretAccessKey",
        "region" : "cn-north-1",
        "project-id" : "123",
    }

    err := Set(paramMap)
    assert.Nil(t, err)

    p, err := GetProfile(paramMap["profile"])
    assert.Nil(t, err)
    assert.Equal(t, paramMap["secret-key"], p.GetEncryptSecretAccessKey())

    deleteConfiguration()
}

func TestProfile_GetEncryptAccessKeyId(t *testing.T) {
    paramMap := map[string]string{
        "profile" : "test",
        "mode" : string(meta.AKSK),
        "access-key" : "accessKeyId",
        "secret-key" : "secretAccessKey",
        "region" : "cn-north-1",
        "project-id" : "123",
    }

    err := Set(paramMap)
    assert.Nil(t, err)

    p, err := GetProfile(paramMap["profile"])
    assert.Nil(t, err)
    assert.Equal(t, paramMap["access-key"], p.GetEncryptAccessKeyId())

    deleteConfiguration()
}

func TestProfile_SetEncryptSecretAccessKey(t *testing.T) {
    paramMap := map[string]string{
        "profile" : "test",
        "mode" : string(meta.AKSK),
        "access-key" : "accessKeyId",
        "secret-key" : "secretAccessKey",
        "region" : "cn-north-1",
        "project-id" : "123",
    }

    err := Set(paramMap)
    assert.Nil(t, err)

    p, err := GetProfile(paramMap["profile"])
    assert.Nil(t, err)

    p.SetEncryptSecretAccessKey("secretAccessKeyNew")
    assert.Equal(t, "secretAccessKeyNew", p.GetEncryptSecretAccessKey())

    deleteConfiguration()
}

func TestProfile_SetEncryptAccessKeyId(t *testing.T) {
    paramMap := map[string]string{
        "profile" : "test",
        "mode" : string(meta.AKSK),
        "access-key" : "accessKeyId",
        "secret-key" : "secretAccessKey",
        "region" : "cn-north-1",
        "project-id" : "123",
    }

    err := Set(paramMap)
    assert.Nil(t, err)

    p, err := GetProfile(paramMap["profile"])
    assert.Nil(t, err)

    p.SetEncryptAccessKeyId("accessKeyIdNew")
    assert.Equal(t, "accessKeyIdNew", p.GetEncryptAccessKeyId())

    deleteConfiguration()
}

func TestProfile_setEncryptSecurityToken(t *testing.T) {
    paramMap := map[string]string{
        "profile" : "test",
        "mode" : string(meta.XAuthToken),
        "SecurityToken" : "securityToken",
        "region" : "cn-north-1",
        "project-id" : "123",
    }
    err := Set(paramMap)
    assert.Nil(t, err)

    p, err := GetProfile(paramMap["profile"])
    assert.Nil(t, err)

    p.setEncryptSecurityToken("securityTokenNew")
    assert.Equal(t, "securityTokenNew", p.GetEncryptSecurityToken())

    deleteConfiguration()
}

func TestProfile_SetEncryptToken(t *testing.T) {
    paramMap := map[string]string{
        "profile" : "test",
        "mode" : string(meta.XAuthToken),
        "X-Auth-Token" : "token",
    }
    err := Set(paramMap)
    assert.Nil(t, err)

    p, err := GetProfile(paramMap["profile"])
    assert.Nil(t, err)

    p.SetEncryptToken("tokenNew")
    assert.Equal(t, "tokenNew", p.GetEncryptToken())

    deleteConfiguration()
}

func TestCreateProfile(t *testing.T) {
    profile := CreateProfile("default")
    assert.Equal(t,"default", profile.ProfileName)
    assert.Equal(t,meta.AKSK, profile.AuthMode)
}

func TestSetExpiredTime(t *testing.T) {
    profile := CreateProfile("default")
    profile.setExpiredTime(time.Now().Format(time.RFC3339Nano))
    time.Sleep(time.Nanosecond)
    assert.Equal(t, true, time.Now().Format(time.RFC3339Nano) > profile.ExpiresAt)
}

func TestSetDomainId(t *testing.T) {
    profile := CreateProfile("default")
    profile.SetDomainId("test")
    assert.Equal(t, "test", profile.DomainId)
}

