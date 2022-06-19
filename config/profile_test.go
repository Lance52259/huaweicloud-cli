// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package config

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "strconv"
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
    p := &Profile{ProfileName: "test", AccessKeyId: "AccessKeyId", SecretAccessKey: "SecretAccessKey"}
    err := p.IsValid()
    assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, p.ProfileName, util.CliShortName, p.ProfileName))

    p.AuthMode = meta.AkSk
    err = p.IsValid()
    assert.Nil(t, err)

    p = &Profile{AuthMode: meta.AkSk, AccessKeyId: "AccessKeyId"}
    err = p.IsValid()
    assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli))

    p = &Profile{AuthMode: meta.AkSk, SecretAccessKey: "SecretAccessKey"}
    err = p.IsValid()
    assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli))

    p = &Profile{AuthMode: meta.XAuthToken, XAuthToken: "XAuthToken"}
    err = p.IsValid()
    assert.Nil(t, err)

    p = &Profile{AuthMode: meta.XAuthToken}
    err = p.IsValid()
    assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.XAuthToken), XAuthTokenWithCli))

    p = &Profile{AuthMode: meta.ObsAkSk}
    err = p.IsValid()
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeWithCli, BracketSliceToString(ModeList)))

    p = &Profile{AuthMode: meta.Agency}
    err = p.IsValid()
    assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.Agency), AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName+util.Comma+SourceProfile))

    p = &Profile{AuthMode: meta.Agency, AgencyDomainName: "test", AgencyName: "test01", SourceProfile: "test"}
    err = p.IsValid()
    assert.Nil(t, err)

    p = &Profile{AuthMode: meta.EcsAgency}
    err = p.IsValid()
    assert.Nil(t, err)

    p = &Profile{AccessKeyId: "AccessKeyId", SecretAccessKey: "SecretAccessKey"}
    err = p.IsValid()
    assert.NotNil(t, err)
}

func TestProfile_GetEncryptToken(t *testing.T) {
    profileName := "test"
    paramMap := meta.UserParams{
        ProfileField: &meta.UserParamValue{Value: profileName, HasParsed: true},
        XAuthToken:   &meta.UserParamValue{Value: "1", HasParsed: true},
        Mode:         &meta.UserParamValue{Value: string(meta.XAuthToken), HasParsed: true},
    }
    isSetErr, err := Set(paramMap)
    defer util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)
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
}

func TestProfile_GetEncryptSecurityToken(t *testing.T) {
    paramMap := meta.UserParams{
        ProfileFieldWithCli:    &meta.UserParamValue{Value: "test", HasParsed: true},
        ModeWithCli:            &meta.UserParamValue{Value: string(meta.XAuthToken), HasParsed: true},
        SecurityTokenWithCli:   &meta.UserParamValue{Value: "securityToken", HasParsed: true},
        XAuthTokenWithCli:      &meta.UserParamValue{Value: "XAuthToken", HasParsed: true},
        RegionWithCli:          &meta.UserParamValue{Value: "cn-north-1", HasParsed: true},
        SystemProjectIdWithCli: &meta.UserParamValue{Value: "projectIdxxxxxxxxxxxxxxxxxxxx001", HasParsed: true},
    }
    isSetErr, err := Set(paramMap)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AccessKeyWithCli+util.Comma+SecretKeyWithCli+util.Comma+SecurityTokenWithCli)))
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
    util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)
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
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)
    assert.False(t, isSetErr)

    p, err := GetProfile(paramMap[ProfileField].Value)
    assert.Nil(t, err)
    secretAccessKey, err := p.GetEncryptSecretAccessKey()
    assert.Nil(t, err)
    assert.Equal(t, paramMap[SecretKey].Value, string(secretAccessKey))
    util.RemovePath(meta.ConfigPath)
    p.SecretAccessKey = util.NullString
    secretAccessKey, err = p.GetEncryptSecretAccessKey()
    assert.Nil(t, err)
    assert.Nil(t, secretAccessKey)

    p.SecretAccessKey = "plainText"
    _, err = p.GetEncryptSecretAccessKey()
    util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))
}

func TestProfile_GetEncryptAccessKeyId(t *testing.T) {
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, isSetErr)
    defer util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)

    p, err := GetProfile(paramMap[ProfileField].Value)
    assert.Nil(t, err)
    accessKeyId, err := p.GetEncryptAccessKeyId()
    assert.Nil(t, err)
    assert.Equal(t, paramMap[AccessKey].Value, string(accessKeyId))
    util.RemovePath(meta.ConfigPath)
    p.AccessKeyId = util.NullString
    accessKeyId, err = p.GetEncryptAccessKeyId()
    assert.Nil(t, err)
    assert.Nil(t, accessKeyId)
}

func TestProfile_SetEncryptSecretAccessKey(t *testing.T) {
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, isSetErr)
    defer util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)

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
}

func TestProfile_SetEncryptAccessKeyId(t *testing.T) {
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)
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
    assert.Equal(t, "TESTACCESSKEYIDXXX02", string(accessKeyId))
}

func TestProfile_setEncryptSecurityToken(t *testing.T) {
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
    defer util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)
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
    assert.Equal(t, "securityTokenNew", string(securityToken))
}

func TestProfile_SetEncryptToken(t *testing.T) {
    paramMap := meta.UserParams{
        ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
        Mode:         &meta.UserParamValue{Value: string(meta.XAuthToken), HasParsed: true},
        XAuthToken:   &meta.UserParamValue{Value: "token", HasParsed: true},
    }
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)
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
    util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, DomainId, SupportAuthUrl))
}

func TestSetReadTimeout(t *testing.T) {
    profile := CreateProfile("default")
    err := profile.setReadTimeout(ReadTimeout, util.NullString)
    assert.Nil(t, err)
    assert.Equal(t, DefaultReadTimeout, profile.ReadTimeout)

    err = profile.setReadTimeout(ReadTimeout, "test")
    util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ReadTimeout))

    err = profile.setReadTimeout(ReadTimeout, "13")
    assert.Nil(t, err)
    assert.Equal(t, 13, profile.ReadTimeout)
}

func TestSetConnectTimeout(t *testing.T) {
    profile := CreateProfile("default")
    err := profile.setConnectTimeout(ConnectTimeout, util.NullString)
    assert.Nil(t, err)
    assert.Equal(t, DefaultConnectTimeout, profile.ConnectTimeout)

    err = profile.setConnectTimeout(ConnectTimeout, "test")
    util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ConnectTimeout))

    err = profile.setConnectTimeout(ConnectTimeout, "13")
    assert.Nil(t, err)
    assert.Equal(t, 13, profile.ConnectTimeout)
}

func TestSetSkipSecureVerify(t *testing.T) {
    profile := CreateProfile("default")
    err := profile.SetSkipSecureVerify(SecretKeyWithCli, util.NullString)
    assert.Nil(t, err)

    err = profile.SetSkipSecureVerify(SecretKeyWithCli, "test")
    util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, SecretKeyWithCli, BracketSliceToString(BoolValueList)))

    err = profile.SetSkipSecureVerify(SecretKeyWithCli, util.TrueStr)
    util.EqualError(t, err, util.GetMessage(util.MSG_INVALID_PARAMETER))

    profile.SkipSecureVerify = util.TrueStr
    err = profile.SetSkipSecureVerify(SecretKeyWithCli, util.FalseStr)
    assert.Nil(t, err)
    assert.Equal(t, util.FalseStr, profile.SkipSecureVerify)
}

func TestGetProfileEncryptAKSKSecToken(t *testing.T) {
    paramMap[SecurityToken] = &meta.UserParamValue{Value: "testtesttesttesttest", HasParsed: true}
    _, err := Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)
    profile, err := GetProfile("test")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    ak, sk, stk, err := profile.GetProfileEncryptAKSKSecToken()
    assert.Nil(t, err)
    assert.Equal(t, "TESTACCESSKEYIDNUM01", string(ak))
    assert.Equal(t, "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", string(sk))
    assert.Equal(t, "testtesttesttesttest", string(stk))

    tempErr := util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR, util.CliShortName)
    profile.SecurityToken = "test"
    _, _, _, err = profile.GetProfileEncryptAKSKSecToken()
    util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityToken, tempErr))

    profile.SecretAccessKey = "test"
    _, _, _, err = profile.GetProfileEncryptAKSKSecToken()
    util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKey, tempErr))

    profile.AccessKeyId = "test"
    _, _, _, err = profile.GetProfileEncryptAKSKSecToken()
    util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKey, tempErr))
}

func TestSetRetryCount(t *testing.T) {
    profile := CreateProfile("default")
    retryCountParamValue := &meta.UserParamValue{Value: util.NullString}
    err := profile.SetRetryCount(RetryCountWithCli, retryCountParamValue)
    assert.Nil(t, err)
    assert.Equal(t, MinRetryCount, profile.RetryCount)

    retryCountParamValue.Value = util.TrueStr
    err = profile.SetRetryCount(RetryCount, retryCountParamValue)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, fmt.Sprintf("Min.: %d; max.: %d", MinRetryCount, MaxRetryCount))))

    retryCountParamValue.Value = strconv.Itoa(MinRetryCount - 1)
    err = profile.SetRetryCount(RetryCount, retryCountParamValue)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, fmt.Sprintf("Min.: %d; max.: %d", MinRetryCount, MaxRetryCount))))

    retryCountParamValue.Value = strconv.Itoa(MaxRetryCount + 1)
    err = profile.SetRetryCount(RetryCount, retryCountParamValue)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, fmt.Sprintf("Min.: %d; max.: %d", MinRetryCount, MaxRetryCount))))

    retryCountParamValue.Value = strconv.Itoa(MaxRetryCount)
    err = profile.SetRetryCount(RetryCount, retryCountParamValue)
    assert.Nil(t, err)
    assert.Equal(t, MaxRetryCount, profile.RetryCount)
    assert.Equal(t, MaxRetryCount, retryCountParamValue.IntValue)
}

func TestSetProjectId(t *testing.T) {
    profile := CreateProfile("default")
    err := profile.SetProjectId(SystemProjectId, util.NullString)
    assert.Nil(t, err)
    assert.Equal(t, util.NullString, profile.ProjectId)

    err = profile.SetProjectId(SystemProjectId, paramMap[SystemProjectId].Value[2:])
    util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, SystemProjectId, SupportAuthUrl))

    err = profile.SetProjectId(SystemProjectId, paramMap[SystemProjectId].Value)
    assert.Nil(t, err)
    assert.Equal(t, paramMap[SystemProjectId].Value, profile.ProjectId)
}

func TestGetProjectId(t *testing.T) {
    profile := CreateProfile("default")
    res, err := profile.GetProjectId()
    assert.Nil(t, err)
    assert.Equal(t, util.NullString, res)

    configuration, err := CreateConfiguration()
    assert.Nil(t, err)
    profile.config = &configuration
    cryptData, err := util.AesEncrypt([]byte(paramMap[SystemProjectId].Value), []byte(configuration.Crypter), []byte(configuration.Nonce), util.GCM)
    assert.Nil(t, err)
    profile.ProjectId = util.Base64Encode(cryptData)
    res, err = profile.GetProjectId()
    assert.Nil(t, err)
    assert.Equal(t, paramMap[SystemProjectId].Value, res)

    profile.ProjectId = "test"
    res, err = profile.GetProjectId()
    assert.Equal(t, util.NullString, res)
    util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR, util.CliShortName))
}

func TestGetEncryptCustomValue(t *testing.T) {
    profile := CreateProfile(DefaultProfile)
    res, err := profile.GetEncryptCustomValue(util.NullString)
    assert.Nil(t, err)
    assert.Nil(t, res)

    configuration, err := CreateConfiguration()
    assert.Nil(t, err)
    profile.config = &configuration
    eEncrypt, err := profile.SetEncryptCustomValue("tk", "test")
    assert.Nil(t, err)
    res, err = profile.GetEncryptCustomValue(eEncrypt)
    assert.Nil(t, err)
    assert.Equal(t, "test", string(res))

    res, err = profile.GetEncryptCustomValue("plainText")
    util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))
}
