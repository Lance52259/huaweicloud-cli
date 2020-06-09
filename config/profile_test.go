package config

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "testing"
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
