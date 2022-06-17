// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package config

import (
    "bytes"
    "fmt"
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "os"
    "testing"
)

var write = new(bytes.Buffer)

func TestMain(m *testing.M) {
    meta.RootPath = util.NullString
    meta.RootsFilePath = "cipher.json"
    meta.ConfigPath = "config.json"
    meta.RootKeyPath = "root"
    util.CliLog = logrus.New()
    exitCode := m.Run()
    os.Exit(exitCode)
}

func TestCreateConfiguration(t *testing.T) {
    configuration := Configuration{
        Language: util.LangCn,
        Offline:  util.Offline,
    }
    config, err := CreateConfiguration()
    assert.Nil(t, err)
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    configuration.Nonce = config.Nonce
    assert.Equal(t, config, configuration)
}

func TestGetConfiguration(t *testing.T) {
    config, err := GetConfiguration()
    assert.NotNil(t, err)
    assert.Equal(t, Configuration{}, config)

    err = createConfigFileForTest()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    temp := meta.Environment
    meta.Environment = "test"
    config, err = GetConfiguration()
    assert.Nil(t, err)
    assert.Equal(t, "test", config.CurrentProfile)
    meta.Environment = temp
    util.RemovePath(meta.RootsFilePath, meta.ConfigPath, meta.RootKeyPath)
}

func TestConfiguration_getProfile(t *testing.T) {
    profileName := "default"
    defaultProfile := Profile{ProfileName: profileName}
    configuration := &Configuration{CurrentProfile: profileName, Profiles: []Profile{defaultProfile}}
    defaultProfile.config = configuration
    p, isExist := configuration.GetProfile(profileName)
    assert.True(t, isExist)
    assert.Equal(t, defaultProfile, p)
    p, isExist = configuration.GetProfile("test")
    assert.False(t, isExist)
    assert.Equal(t, Profile{ProfileName: "test", SkipSecureVerify: util.TrueStr, config: configuration}, p)
}

func getProfileAndParamMapForTest(profileName string, accessKey, secretKey []byte) (Profile, meta.UserParams) {
    paramMap := meta.UserParams{
        ProfileField: &meta.UserParamValue{Value: profileName, HasParsed: true},
        AccessKey:    &meta.UserParamValue{Value: string(accessKey), HasParsed: true},
        SecretKey:    &meta.UserParamValue{Value: string(secretKey), HasParsed: true},
    }

    p := Profile{
        ProfileName:      profileName,
        AuthMode:         meta.AkSk,
        AccessKeyId:      string(accessKey),
        SecretAccessKey:  string(secretKey),
        ConnectTimeout:   5,
        ReadTimeout:      10,
        SkipSecureVerify: util.TrueStr,
    }

    return p, paramMap
}

func getConfigurationWithProfile(profileName string, p Profile) Configuration {
    return Configuration{
        Language:       util.LangCn,
        Offline:        util.Offline,
        CurrentProfile: profileName,
        Profiles: []Profile{
            p,
        },
    }
}

func TestNormalInit(t *testing.T) {
    util.SetCliLoggerFormat("configure", InitOperation)
    profileName := "default"
    p, paramMap := getProfileAndParamMapForTest(profileName, []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
    configuration := getConfigurationWithProfile(profileName, p)

    isPathExist := IsPathExist(meta.RootsFilePath, meta.ConfigPath, meta.RootKeyPath)
    if isPathExist {
        util.RemovePath(meta.RootsFilePath, meta.ConfigPath, meta.RootKeyPath)
    }
    // 初始化一个含有default profile的configuration
    NormalInit(paramMap)
    defer util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)

    config, err := GetConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    configuration.Nonce = config.Nonce
    cryptData, _ := util.AesEncrypt([]byte(p.AccessKeyId), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    p.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(p.SecretAccessKey), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    p.SecretAccessKey = util.Base64Encode(cryptData)
    p.SkipSecureVerify = util.TrueStr
    configuration.modifyProfile(p)
    assert.Equal(t, configuration, config)

    pf, isExist := config.GetProfile(profileName)
    assert.True(t, isExist)
    pf.SetConfiguration(nil)
    assert.Equal(t, p, pf)
}

func TestDelete(t *testing.T) {
    _, paramMap := getProfileAndParamMapForTest(DefaultProfile, []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
    _, err := Set(paramMap)
    assert.Nil(t, err)
    deleteMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true}}
    Delete(deleteMap)
    assert.True(t, IsPathExist(meta.ConfigPath))

    deleteMap[ProfileField].Value = DefaultProfile
    temp := IsMutual
    IsMutual = false
    err = os.Setenv("STACK", "cloudshell")
    assert.Nil(t, err)
    Delete(deleteMap)
    assert.True(t, IsPathExist(meta.ConfigPath))
    IsMutual = temp
    err = os.Unsetenv("STACK")
    assert.Nil(t, err)

    deleteMap[customKey] = &meta.UserParamValue{Value: "test", HasParsed: true}
    Delete(deleteMap)
    assert.True(t, IsPathExist(meta.ConfigPath))

    delete(deleteMap, customKey)
    Delete(deleteMap)
    assert.False(t, IsPathExist(meta.ConfigPath))

    _, err = Set(paramMap)
    assert.Nil(t, err)
    testProfile, paramMap := getProfileAndParamMapForTest("test", []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
    _, err = Set(paramMap)
    assert.Nil(t, err)
    Delete(deleteMap)
    config, err := GetConfiguration()
    assert.Nil(t, err)
    cryptData, _ := util.AesEncrypt([]byte(testProfile.AccessKeyId), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    testProfile.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(testProfile.SecretAccessKey), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    testProfile.SecretAccessKey = util.Base64Encode(cryptData)
    testProfile.ConnectTimeout = 5
    testProfile.ReadTimeout = 10
    testProfile.SkipSecureVerify = util.TrueStr
    assert.Len(t, config.Profiles, 1)
    assert.Equal(t, config.Profiles[0], testProfile)
    util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
}

func TestGetProfile(t *testing.T) {
    _, err := GetProfile("test")
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)).Error())

    err = createConfigFileForTest()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = GetProfile(DefaultProfile)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, DefaultProfile)).Error())

    profile, err := GetProfile(util.NullString)
    assert.Nil(t, err)
    assert.Equal(t, "test", profile.ProfileName)
    util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
}

func TestNoConfigExistError(t *testing.T) {
    message := fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
    assert.True(t, NoConfigExistError(message))
    assert.False(t, NoConfigExistError("test"))
}

func TestLoadCurrentProfile(t *testing.T) {
    _, err := LoadCurrentProfile()
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)).Error())

    newConfig, err := CreateConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    newConfig.CurrentProfile = "test"
    newProfile := Profile{ProfileName: "test", XAuthToken: "1", AuthMode: meta.XAuthToken}
    newConfig.Profiles = append(newConfig.Profiles, newProfile)
    err = saveConfiguration(newConfig)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
    _, err = LoadCurrentProfile()
    assert.Nil(t, err)

    newConfig.CurrentProfile = "testerr"
    err = saveConfiguration(newConfig)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = LoadCurrentProfile()
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, "testerr", util.CliShortName)).Error())
}

func TestConfiguration_GetProfileIndex(t *testing.T) {
    defaultProfile := Profile{ProfileName: DefaultProfile}
    configuration := &Configuration{CurrentProfile: DefaultProfile, Profiles: []Profile{defaultProfile}}
    defaultProfile.config = configuration
    idx := configuration.getProfileIndex(DefaultProfile)
    assert.Equal(t, 0, idx)

    idx = configuration.getProfileIndex("ztt")
    assert.Equal(t, -1, idx)
}

func TestGetInitParam(t *testing.T) {
    profile := CreateProfile("default")
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    configuration := Configuration{Crypter: key, Nonce: nonceStr}
    profile.SetConfiguration(&configuration)
    err = profile.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
    assert.Nil(t, err)
    paramMap := meta.UserParams{}
    assert.Error(t, io.EOF, getInitParam(paramMap, AccessKey))
    assert.Error(t, io.EOF, getInitParam(paramMap, SecretKey))
}

func TestList(t *testing.T) {
    listParam := meta.UserParams{}
    err := createConfigFileForTest()
    assert.Nil(t, err)
    List(listParam)
    _, err = setCustomProfileAndAddCustomParamForTest()
    assert.Nil(t, err)
    List(listParam)
    assert.True(t, true)
    util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
}

func createConfigFileForTest() error {
    newConfigure, err := CreateConfiguration()
    if err != nil {
        return err
    }
    paramMap := meta.UserParams{
        ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
        Region:       &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
        AccessKey:    &meta.UserParamValue{Value: "TestAK", HasParsed: true},
        SecretKey:    &meta.UserParamValue{Value: "TestSK", HasParsed: true},
    }
    profile := Profile{config: &newConfigure, AuthMode: meta.AkSk}
    err = setProfileValue(paramMap, &profile)
    if err != nil {
        return err
    }
    newConfigure.CurrentProfile = paramMap[ProfileField].Value
    newConfigure.modifyProfile(profile)
    return saveConfiguration(newConfigure)
}

func TestShow(t *testing.T) {
    err := createConfigFileForTest()
    assert.Nil(t, err)
    params := meta.UserParams{
        ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
    }
    Show(params)
    assert.True(t, true)
    util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
}

func TestGetJsonByte(t *testing.T) {
    profileName := "default"
    configuration := Configuration{
        CurrentProfile: profileName,
        Language:       util.LangCn,
        Profiles: []Profile{
            CreateProfile(profileName),
        },
    }
    bytesValue, err := getJsonByte(configuration)
    assert.Nil(t, err)
    assert.True(t, len(bytesValue) > 0)
}

func TestReadConfigureFile(t *testing.T) {
    var configuration Configuration
    err := readConfigureFile(meta.ConfigPath, &configuration)
    assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
    assert.Empty(t, configuration.Crypter)

    err = createConfigFileForTest()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = readConfigureFile(meta.ConfigPath, &configuration)
    assert.Nil(t, err)
    assert.Len(t, configuration.Crypter, 64)
    util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
}

func TestSourceProfileValid(t *testing.T) {
    params := meta.UserParams{ProfileFieldWithCli: &meta.UserParamValue{Value: "test", HasParsed: true}}
    _, err := SourceProfileValid(params, "test")
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")).Error())

    _, err = Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
    _, err = SourceProfileValid(params, "test")
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_ITSELF_ERROR)))

    _, err = SourceProfileValid(params, "testA")
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testA")))

    sourceProfileMap := meta.UserParams{
        ProfileFieldWithCli:    &meta.UserParamValue{Value: "testA", HasParsed: true},
        ModeWithCli:            &meta.UserParamValue{Value: string(meta.Agency), HasParsed: true},
        RegionWithCli:          &meta.UserParamValue{Value: "cn-north-1", HasParsed: true},
        AgencyDomainId:         &meta.UserParamValue{Value: "domainIdxxxxxxxxxxxxxxxxxxxxx001", HasParsed: true},
        AgencyName:             &meta.UserParamValue{Value: "testB", HasParsed: true},
        SourceProfile:          &meta.UserParamValue{Value: "testC", HasParsed: true},
        SystemProjectIdWithCli: &meta.UserParamValue{Value: "projectIdxxxxxxxxxxxxxxxxxxxx001", HasParsed: true},
    }
    _, err = Set(sourceProfileMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = SourceProfileValid(params, "testA")
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AGENCY_MODE_ERROR, "testA")))

    sourceProfileMap[ModeWithCli].Value = string(meta.AkSk)
    delete(sourceProfileMap, ProfileFieldWithCli)
    _, err = Set(sourceProfileMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = SourceProfileValid(params, "testA")
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, "testA", string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli)).Error())

    delete(sourceProfileMap, AgencyDomainId)
    delete(sourceProfileMap, AgencyName)
    delete(sourceProfileMap, SourceProfile)
    sourceProfileMap[ModeWithCli] = &meta.UserParamValue{Value: string(meta.EcsAgency), HasParsed: true}
    _, err = Set(sourceProfileMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = SourceProfileValid(params, "testA")
    assert.Nil(t, err)
}

func TestClearAllConfigure(t *testing.T) {
    err := createConfigFileForTest()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    clearAllConfigure(meta.UserParams{})
    assert.True(t, IsPathExist(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath))

    for _, path := range []string{meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath} {
        err := os.RemoveAll(path)
        assert.Nil(t, err)
        if err != nil {
            return
        }
    }
    clearAllConfigure(meta.UserParams{})
    for _, path := range []string{meta.RootsFilePath, meta.ConfigPath, meta.RootKeyPath} {
        _, err := os.Stat(path)
        assert.NotNil(t, err)
        if err != nil {
            assert.True(t, os.IsNotExist(err))
        }
    }
}

func TestClearConfigureError(t *testing.T) {
    clearConfigureError(meta.RootKeyPath)
    clearConfigureError(meta.RootsFilePath)
    clearConfigureError(meta.ConfigPath)
}

func TestAllParamForAgencyExist(t *testing.T) {
    inputParams := meta.UserParams{
        AgencyDomainId: &meta.UserParamValue{Value: "test", HasParsed: true},
    }
    err := AllParamForAgencyExist(inputParams)
    assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName))

    inputParams[SourceProfile] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = AllParamForAgencyExist(inputParams)
    assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName+util.Comma+SourceProfile))

    inputParams[AgencyName] = &meta.UserParamValue{Value: "test", HasParsed: true}
    assert.Nil(t, AllParamForAgencyExist(inputParams))
}

func TestInjectTwoMessageForExistError(t *testing.T) {
    err := InjectTwoMessageForExistError(string(util.OpenApiError)+"sss", util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test")
    assert.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test", "sss")))

    err = InjectTwoMessageForExistError(string(util.CliError)+"sss", util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test")
    assert.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test", "sss")))

    err = InjectTwoMessageForExistError(string(util.UseError)+"sss", util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test")
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test", "sss")))

    err = InjectTwoMessageForExistError("sss", util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test")
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test", "sss")))
}

func TestInteractiveInitConfig(t *testing.T) {
    temp := util.InteractiveMode
    util.InteractiveMode = true
    InteractiveInitConfig(meta.UserParams{})
    res := IsPathExist(meta.ConfigPath)
    assert.False(t, res)
    util.InteractiveMode = temp

    err := createConfigFileForTest()
    assert.Nil(t, err)
    temp = IsMutual
    IsMutual = false
    InteractiveInitConfig(meta.UserParams{})
    res = IsPathExist(meta.ConfigPath)
    assert.True(t, res)

    err = os.Setenv("STACK", "cloudshell")
    assert.Nil(t, err)
    InteractiveInitConfig(meta.UserParams{})
    res = IsPathExist(meta.ConfigPath)
    assert.True(t, res)
    err = os.Unsetenv("STACK")
    assert.Nil(t, err)

    IsMutual = true
    InteractiveInitConfig(meta.UserParams{})
    res = IsPathExist(meta.ConfigPath)
    assert.False(t, res)
    IsMutual = temp
}

func TestProcessSensitiveValue(t *testing.T) {
    profile := &Profile{ProfileName: DefaultProfile, XAuthToken: "tk", AuthMode: meta.XAuthToken}
    err := processSensitiveValue(profile)
    assert.Nil(t, err)
    assert.Equal(t, util.AnonymousString, profile.XAuthToken)

    profile.AuthMode = meta.AkSk
    profile.AccessKeyId = "testAK"
    profile.SecretAccessKey = "testSK"
    err = processSensitiveValue(profile)
    assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))

    conf, err := CreateConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    profile.config = &conf
    err = profile.SetEncryptAkAndSk(AccessKey, SecretKey, []byte(profile.AccessKeyId), []byte(profile.SecretAccessKey))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = profile.SetEncryptSecurityToken(SecurityToken, []byte("testSecurityToken"))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = processSensitiveValue(profile)
    assert.Nil(t, err)
    assert.Equal(t, util.AnonymousString, profile.SecretAccessKey)
    assert.Equal(t, util.Anonymize([]byte(profile.AccessKeyId)), profile.AccessKeyId)
}

func TestAskSkipSecureVerify(t *testing.T) {
    res, err := AskSkipSecureVerify(true)
    assert.False(t, res)
    assert.EqualError(t, err, util.GetMessage(util.MSG_INVALID_PARAMETER))

    res, err = AskSkipSecureVerify(false)
    assert.False(t, res)
    assert.EqualError(t, err, util.GetMessage(util.MSG_INVALID_PARAMETER))
}

func TestDeleteProfile(t *testing.T) {
    conf, err := CreateConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    conf.Profiles = append(conf.Profiles, CreateProfile("test01"), CreateProfile("test02"))
    conf.CurrentProfile = "test02"
    err = saveConfiguration(conf)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    deleteProfile(conf, "test02")
    assert.True(t, IsPathExist(meta.ConfigPath))
    var updateConf Configuration
    err = readConfigureFile(meta.ConfigPath, &updateConf)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "test01", updateConf.CurrentProfile)
    deleteProfile(updateConf, "test01")
    assert.False(t, IsPathExist(meta.ConfigPath))
}
