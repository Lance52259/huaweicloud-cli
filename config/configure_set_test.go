// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "path/filepath"
    "testing"
)

func TestSetLanguageAndMetaMode(t *testing.T) {
    util.RemovePath(meta.ConfigPath)
    conf, err := CreateConfiguration()
    assert.Nil(t, err)
    err = saveConfiguration(conf)
    assert.Nil(t, err)
    SetLanguageAndMetaMode()
    assert.Equal(t, util.LangCn, util.Language)
    assert.Equal(t, util.TrueStr, util.Offline)
    util.RemovePath(meta.ConfigPath)
    meta.Environment = meta.InternationalEnvironment
    SetLanguageAndMetaMode()
    assert.Equal(t, util.LangCn, util.Language)
    assert.Equal(t, util.TrueStr, util.Offline)
    util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
    meta.Environment = meta.BetaEnvironment
}

func TestIsInternational(t *testing.T) {
    flag := IsInternational()
    assert.False(t, flag)

    meta.Environment = meta.InternationalEnvironment
    flag = IsInternational()
    assert.True(t, flag)

    meta.Environment = meta.G42GammaEnvironment
    flag = IsInternational()
    assert.True(t, flag)

    meta.Environment = meta.BetaEnvironment
}

func TestAutoSetMode(t *testing.T) {
    paramMap := meta.UserParams{}
    autoSetMode(paramMap, meta.Agency)
    assert.Len(t, paramMap, 1)
    assert.Equal(t, string(meta.Agency), paramMap[ModeWithCli].Value)

    autoSetMode(paramMap, meta.AkSk)
    assert.Len(t, paramMap, 1)
    assert.Equal(t, string(meta.Agency), paramMap[ModeWithCli].Value)
}

func TestSetAuthParam(t *testing.T) {
    userParam := meta.UserParams{
        AgencyDomainId:    &meta.UserParamValue{Value: "test", HasParsed: true},
        AgencyDomainName:  &meta.UserParamValue{Value: "test", HasParsed: true},
        AgencyName:        &meta.UserParamValue{Value: "test", HasParsed: true},
        SourceProfile:     &meta.UserParamValue{Value: "test", HasParsed: true},
        XAuthTokenWithCli: &meta.UserParamValue{Value: "test", HasParsed: true},
    }
    userProfile := &Profile{}
    err := SetConfigKeyAndNonce(userProfile)
    if err != nil {
        return
    }
    err = setAuthParam(userParam, userProfile)
    assert.Nil(t, err)
}

func TestSetAgencyAuthParam(t *testing.T) {
    userParam := meta.UserParams{
        AgencyDomainId:   &meta.UserParamValue{Value: "test", HasParsed: true},
        AgencyDomainName: &meta.UserParamValue{Value: "test", HasParsed: true},
        AgencyName:       &meta.UserParamValue{Value: "test", HasParsed: true},
        SourceProfile:    &meta.UserParamValue{Value: "test", HasParsed: true},
    }
    agencyProfile := &Profile{}
    setAgencyAuthParam(userParam, agencyProfile)
    for _, value := range []string{agencyProfile.AgencyDomainId, agencyProfile.AgencyDomainName, agencyProfile.AgencyName, agencyProfile.SourceProfile} {
        assert.Equal(t, "test", value)
    }
}

func TestSetAKSKAuthParam(t *testing.T) {
    userParam := meta.UserParams{
        AccessKeyWithCli:     &meta.UserParamValue{Value: "test", HasParsed: true},
        SecretKeyWithCli:     &meta.UserParamValue{Value: "test", HasParsed: true},
        SecurityTokenWithCli: &meta.UserParamValue{Value: "test", HasParsed: true},
    }
    akSkProfile := &Profile{}
    err := SetConfigKeyAndNonce(akSkProfile)
    if err != nil {
        return
    }
    err = SetAKSKAuthParam(userParam, akSkProfile)
    assert.Nil(t, err)
    accessKeyId, err := akSkProfile.GetEncryptAccessKeyId()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "test", string(accessKeyId))
    delete(userParam, AccessKeyWithCli)
    delete(userParam, SecretKeyWithCli)
    userParam[SecurityTokenWithCli] = &meta.UserParamValue{Value: "test1", HasParsed: true}
    err = SetAKSKAuthParam(userParam, akSkProfile)
    assert.Nil(t, err)
    security, err := akSkProfile.GetEncryptSecurityToken()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "test", string(security))
}

func TestWriteConfigureFileToLocal(t *testing.T) {
    err := writeConfigureFileToLocal(filepath.Join(meta.RootPath, "test.txt"), []byte("testBytes"), 0600)
    assert.Nil(t, err)
    util.RemovePath(filepath.Join(meta.RootPath, "test.txt"))
}

func TestSetConfigure(t *testing.T) {
    profileName := "testdnc6b2pQvjomf"
    configuration, err := GetConfiguration()
    paramMap := meta.UserParams{
        ProfileField:    &meta.UserParamValue{Value: profileName, HasParsed: true},
        Mode:            &meta.UserParamValue{Value: "AKSK", HasParsed: true},
        AccessKey:       &meta.UserParamValue{Value: "TestAK", HasParsed: true},
        SecretKey:       &meta.UserParamValue{Value: "TestSK", HasParsed: true},
        Region:          &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
        SystemProjectId: &meta.UserParamValue{Value: "projectIdxxxxxxxxxxxxxxxxxxxx001", HasParsed: true},
    }
    var currentProfile string
    if err == nil {
        currentProfile = configuration.CurrentProfile
        configuration.deleteProfile(profileName)
        profile, isProfileExist := configuration.GetProfile(profileName)
        assert.Equal(t, profileName, profile.ProfileName)
        assert.False(t, isProfileExist)
    }
    SetConfigure(paramMap)
    configuration, err = GetConfiguration()
    assert.Nil(t, err)
    profile, isProfileExist := configuration.GetProfile(profileName)
    assert.Equal(t, profileName, profile.ProfileName)
    assert.True(t, isProfileExist)
    configuration.deleteProfile(profileName)
    configuration.CurrentProfile = currentProfile
    err = saveConfiguration(configuration)
    assert.Nil(t, err)
}

func TestSet(t *testing.T) {
    util.RemovePath(meta.ConfigPath)
    if util.CheckCloudShell() {
        IsMutual = true
    }
    defaultProfile, paramMap := getProfileAndParamMapForTest("default", []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
    configuration := getConfigurationWithProfile("default", defaultProfile)

    // 创建一个含有default profile的configuration
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    config, err := GetConfiguration()
    assert.Nil(t, err)
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    configuration.Nonce = config.Nonce
    cryptData, _ := util.AesEncrypt([]byte(defaultProfile.AccessKeyId), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    defaultProfile.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(defaultProfile.SecretAccessKey), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    defaultProfile.SecretAccessKey = util.Base64Encode(cryptData)
    defaultProfile.SkipSecureVerify = util.TrueStr
    configuration.modifyProfile(defaultProfile)
    assert.Equal(t, configuration, config)

    // 新增一个test profile
    testProfile, paramMap := getProfileAndParamMapForTest("test", []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
    configuration.Profiles = append(configuration.Profiles, testProfile)
    configuration.CurrentProfile = "test"
    isSetErr, err = Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    config, err = GetConfiguration()
    assert.Nil(t, err)
    cryptData, _ = util.AesEncrypt([]byte(testProfile.AccessKeyId), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    testProfile.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(testProfile.SecretAccessKey), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    testProfile.SecretAccessKey = util.Base64Encode(cryptData)
    configuration.modifyProfile(testProfile)
    assert.Equal(t, configuration, config)
    util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
}

func TestProcessUserConfirmation(t *testing.T) {
    standardParamMap := meta.UserParams{
        ProfileField: &meta.UserParamValue{Value: "test1", HasParsed: true},
        AccessKey:    &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true},
        SecretKey:    &meta.UserParamValue{Value: "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01", HasParsed: true},
    }
    configuration, err := CreateConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    isSetErr, err := processUserConfirmation(configuration, "aoding", standardParamMap)
    assert.NotNil(t, err)
    assert.False(t, isSetErr)
}

func TestCheckNewSet(t *testing.T) {
    paramMap := meta.UserParams{}
    err := checkNewSet(paramMap)
    assert.NotNil(t, err)
    assert.EqualError(t, err, util.GetMessage(util.MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR))

    paramMap[AgencyDomainId] = &meta.UserParamValue{Value: "domainIdxxxxxxxxxxxxxxxxxxxxx001", HasParsed: true}
    err = checkNewSet(paramMap)
    assert.NotNil(t, err)
    assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName+util.Comma+SourceProfile))

    paramMap[AgencyName] = &meta.UserParamValue{Value: "test", HasParsed: true}
    paramMap[SourceProfile] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = checkNewSet(paramMap)
    assert.Nil(t, err)
    assert.Equal(t, string(meta.Agency), paramMap[ModeWithCli].Value)

    delete(paramMap, ModeWithCli)
    delete(paramMap, AgencyDomainId)
    delete(paramMap, AgencyName)
    delete(paramMap, SourceProfile)
    paramMap[AccessKeyWithCli] = &meta.UserParamValue{Value: "TestAK", HasParsed: true}
    err = checkNewSet(paramMap)
    assert.NotNil(t, err)
    assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AccessKeyWithCli+util.Comma+SecretKeyWithCli))

    paramMap[SecretKeyWithCli] = &meta.UserParamValue{Value: "TestSK", HasParsed: true}
    err = checkNewSet(paramMap)
    assert.Nil(t, err)
    assert.Equal(t, string(meta.AkSk), paramMap[ModeWithCli].Value)

    delete(paramMap, ModeWithCli)
    delete(paramMap, AccessKeyWithCli)
    delete(paramMap, SecretKeyWithCli)
    paramMap[XAuthTokenWithCli] = &meta.UserParamValue{Value: "TestToken", HasParsed: true}
    err = checkNewSet(paramMap)
    assert.Nil(t, err)
    assert.Equal(t, string(meta.XAuthToken), paramMap[ModeWithCli].Value)

    delete(paramMap, ModeWithCli)
    delete(paramMap, XAuthTokenWithCli)
    paramMap[ModeWithCli] = &meta.UserParamValue{Value: string(meta.XAuthToken), HasParsed: true}
    paramMap[AccessKeyWithCli] = &meta.UserParamValue{Value: "TestAK", HasParsed: true}
    paramMap[SecretKeyWithCli] = &meta.UserParamValue{Value: "TestSK", HasParsed: true}
    err = checkNewSet(paramMap)
    assert.NotNil(t, err)
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), XAuthTokenWithCli))

    paramMap = meta.UserParams{ModeWithCli: &meta.UserParamValue{Value: string(meta.EcsAgency), HasParsed: true}}
    err = checkNewSet(paramMap)
    assert.Nil(t, err)
    assert.Equal(t, string(meta.EcsAgency), paramMap[ModeWithCli].Value)
}

func TestSetConfigKeyAndNonce(t *testing.T) {
    akSkProfile := &Profile{}
    err := SetConfigKeyAndNonce(akSkProfile)
    if err != nil {
        return
    }
    err = akSkProfile.SetEncryptAkAndSk(AccessKeyWithCli, SecretKeyWithCli, []byte("test"), []byte("test"))
    assert.Nil(t, err)
    if err != nil {
        return
    }
}

func TestCheckOldAksk(t *testing.T) {
    conf, err := CreateConfiguration()
    assert.Nil(t, err)
    profile := CreateProfile("default")
    profile.config = &conf
    err = profile.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDNUM01"), []byte("TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"))
    assert.Nil(t, err)

    err = checkOldAkSk([]byte("TESTACCESSKEYIDNUM01"), []byte("TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"), &profile)
    assert.Nil(t, err)

    err = checkOldAkSk([]byte("TESTACCESSKEYIDNUM01"), []byte("TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"), &profile)
    assert.Nil(t, err)
}
