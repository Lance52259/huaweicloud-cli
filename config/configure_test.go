// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package config

import (
    "fmt"
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "os"
    "strings"
    "testing"
)

func TestCreateConfiguration(t *testing.T) {
    configuration := Configuration{
        Language: LangCn,
    }
    config, err := CreateConfiguration()
    assert.Nil(t, err)
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    configuration.Nonce = config.Nonce
    assert.Equal(t, config, configuration)
}

func TestGetConfiguration(t *testing.T) {
    deleteConfiguration()
    config, err := GetConfiguration()
    assert.NotNil(t, err)
    assert.Equal(t, Configuration{}, config)
}

func TestConfiguration_getProfile(t *testing.T) {
    profileName := "default"
    defaultProfile := Profile{
        ProfileName: profileName,
    }

    configuration := &Configuration{
        CurrentProfile: profileName,
        Profiles: []Profile{
            defaultProfile,
        },
    }

    defaultProfile.config = configuration
    p, isExist := configuration.GetProfile(profileName)
    assert.True(t, isExist)
    assert.Equal(t, defaultProfile, p)

    p, isExist = configuration.GetProfile("test")
    assert.False(t, isExist)
    assert.Equal(t, Profile{ProfileName: "test", config: configuration}, p)
}

func getProfileAndParamMap(profileName string, accessKey string, secretKey string) (Profile, map[string]string) {
    paramMap := make(map[string]string)
    paramMap[ProfileField] = profileName
    paramMap[AccessKey] = accessKey
    paramMap[SecretKey] = secretKey

    p := Profile{
        ProfileName:     profileName,
        AuthMode:        meta.AkSk,
        AccessKeyId:     accessKey,
        SecretAccessKey: secretKey,
    }

    return p, paramMap
}

func getProfileWithParam(profileName string, accessKey string, secretKey string) (Profile, map[string]string) {
    defaultProfile, paramMap := getProfileAndParamMap(profileName, accessKey, secretKey)

    return defaultProfile, paramMap
}

func getConfigurationWithProfile(profileName string, p Profile) Configuration {
    return Configuration{
        Language:       LangCn,
        CurrentProfile: profileName,
        Profiles: []Profile{
            p,
        },
    }
}

func TestNormalInit(t *testing.T) {
    meta.SetDefaultPath()
    profileName := "default"
    accessKey := "TESTACCESSKEYIDXXX01"
    secretKey := "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"
    p, paramMap := getProfileWithParam(profileName, accessKey, secretKey)
    p.ConnectTimeout = 5
    p.ReadTimeout = 10
    configuration := getConfigurationWithProfile(profileName, p)
    cipherPath := meta.GetRootPath() + cipherFile
    configPath := meta.GetRootPath() + configFile
    rootPath := meta.GetRootPath() + cipherRoot

    isPathExist := IsPathExist(cipherPath, configPath, rootPath)
    if isPathExist {
        util.RemovePath(cipherPath, configPath, rootPath)
    }
    // 初始化一个含有default profile的configuration
    NormalInit(paramMap)

    config, err := GetConfiguration()
    assert.Nil(t, err)
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    configuration.Nonce = config.Nonce
    cryptData, _ := util.AesEncrypt([]byte(p.AccessKeyId), util.GCM, config.Crypter, config.Nonce)
    p.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(p.SecretAccessKey), util.GCM, config.Crypter, config.Nonce)
    p.SecretAccessKey = util.Base64Encode(cryptData)
    configuration.modifyProfile(p)
    assert.Equal(t, configuration, config)

    pf, isExist := config.GetProfile(profileName)
    assert.True(t, isExist)
    pf.SetConfiguration(nil)
    assert.Equal(t, p, pf)

    _ = os.Remove(configPath)
}

func TestSet(t *testing.T) {
    meta.SetDefaultPath()
    if CheckCloudShell() {
        IsMutual = true
    }
    profileName := "default"
    accessKey := "TESTACCESSKEYIDXXX01"
    secretKey := "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"
    p, paramMap := getProfileWithParam(profileName, accessKey, secretKey)
    p.ConnectTimeout = 5
    p.ReadTimeout = 10
    configuration := getConfigurationWithProfile(profileName, p)

    // 创建一个含有default profile的configuration
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    config, err := GetConfiguration()
    assert.Nil(t, err)
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    configuration.Nonce = config.Nonce
    cryptData, _ := util.AesEncrypt([]byte(p.AccessKeyId), util.GCM, config.Crypter, config.Nonce)
    p.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(p.SecretAccessKey), util.GCM, config.Crypter, config.Nonce)
    p.SecretAccessKey = util.Base64Encode(cryptData)
    configuration.modifyProfile(p)
    assert.Equal(t, configuration, config)

    // 新增一个test profile
    profileName = "test"
    testProfile, paramMap := getProfileAndParamMap(profileName, accessKey, secretKey)
    configuration = Configuration{
        CurrentProfile: "test",
        Language:       LangCn,
        Profiles: []Profile{
            p,
            testProfile,
        },
    }
    isSetErr, err = Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    config, err = GetConfiguration()
    assert.Nil(t, err)
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    configuration.Nonce = config.Nonce
    cryptData, _ = util.AesEncrypt([]byte(testProfile.AccessKeyId), util.GCM, config.Crypter, config.Nonce)
    testProfile.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(testProfile.SecretAccessKey), util.GCM, config.Crypter, config.Nonce)
    testProfile.SecretAccessKey = util.Base64Encode(cryptData)
    testProfile.ConnectTimeout = 5
    testProfile.ReadTimeout = 10
    configuration.modifyProfile(testProfile)
    assert.Equal(t, configuration, config)

    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func TestDelete(t *testing.T) {
    meta.SetDefaultPath()
    profileName := "default"
    accessKey := "TESTACCESSKEYIDXXX01"
    secretKey := "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"
    defaultProfile, paramMap := getProfileAndParamMap(profileName, accessKey, secretKey)
    defaultProfile.Region = "cn-north-1"

    // 创建只有一个default profile的configuration，然后删除default profile,再判断configuration是否删除
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    deleteMap := make(map[string]string)
    deleteMap[ProfileField] = profileName
    Delete(deleteMap)
    config, err := GetConfiguration()
    assert.NotNilf(t, err, "error message %s", err)
    assert.Equal(t, config, Configuration{})

    // 创建一个包含default profile的configuration, 然后新增一个test profile, 删除default profile，判断configuration是否存在test profile,并且CurrentProfile修改为test
    isSetErr, err = Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    testProfile, paramMap := getProfileAndParamMap("test", accessKey, secretKey)
    isSetErr, err = Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    Delete(deleteMap)
    config, err = GetConfiguration()
    assert.Equal(t, err, nil)
    configuration := Configuration{
        CurrentProfile: "test",
        Language:       LangCn,
        Profiles: []Profile{
            testProfile,
        },
    }
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    configuration.Nonce = config.Nonce
    cryptData, _ := util.AesEncrypt([]byte(testProfile.AccessKeyId), util.GCM, config.Crypter, config.Nonce)
    testProfile.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(testProfile.SecretAccessKey), util.GCM, config.Crypter, config.Nonce)
    testProfile.SecretAccessKey = util.Base64Encode(cryptData)
    testProfile.ConnectTimeout = 5
    testProfile.ReadTimeout = 10
    configuration.modifyProfile(testProfile)

    assert.Equal(t, config, configuration)

    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func TestConfigureInitHelp(t *testing.T) {
    configureInitHelp()
    assert.True(t, true)
}

func TestConfigureSetHelp(t *testing.T) {
    configureSetHelp()
    assert.True(t, true)
}

func TestConfigureListHelp(t *testing.T) {
    configureListHelp()
    assert.True(t, true)
}

func TestConfigureShowHelp(t *testing.T) {
    configureShowHelp()
    assert.True(t, true)
}

func TestConfigureDeleteHelp(t *testing.T) {
    configureDeleteHelp()
    assert.True(t, true)
}

func TestPrintVersion(t *testing.T) {
    inputCommandStr := []string{"hcloud", " version"}
    ShowVersion(inputCommandStr)
    assert.True(t, true)
}

func TestCheckTimeoutParams(t *testing.T) {
    result := checkTimeoutParams(ReadTimeout, "5", ReadTimeout)
    assert.Nil(t, result)
    result = checkTimeoutParams(ReadTimeout, "80", ReadTimeout)
    assert.NotNil(t, result)
    result = checkTimeoutParams(ReadTimeout, "0", ReadTimeout)
    assert.NotNil(t, result)
    result = checkTimeoutParams(ReadTimeout, "abc", ReadTimeout)
    assert.NotNil(t, result)
    result = checkTimeoutParams(ConnectTimeout, "5", ConnectTimeout)
    assert.Nil(t, result)
    result = checkTimeoutParams(ConnectTimeout, "50", ConnectTimeout)
    assert.NotNil(t, result)
    result = checkTimeoutParams(ConnectTimeout, "0", ConnectTimeout)
    assert.NotNil(t, result)
    result = checkTimeoutParams(ConnectTimeout, "abc", ConnectTimeout)
    assert.NotNil(t, result)
}

func TestCheckRetryCount(t *testing.T) {
    value, result := CheckRetryCount(RetryCountWithCli, "1")
    assert.Equal(t, 1, value)
    assert.Nil(t, result)
    value, result = CheckRetryCount(RetryCountWithCli, "6")
    assert.Equal(t, 6, value)
    assert.NotNil(t, result)
    value, result = CheckRetryCount(RetryCount, "-1")
    assert.Equal(t, -1, value)
    assert.NotNil(t, result)
    value, result = CheckRetryCount(RetryCountWithCli, "aa")
    assert.Equal(t, 0, value)
    assert.NotNil(t, result)
}

func TestCheckCloudShell(t *testing.T) {
    isCloudShell := CheckCloudShell()
    cloudShell := os.Getenv(cloudShellKey)
    if cloudShell == cloudShellValue {
        assert.True(t, isCloudShell)
    } else {
        assert.False(t, isCloudShell)
    }

}

func TestGetCurrentProfile(t *testing.T) {
    p := GetCurrentProfile()
    assert.NotNil(t, p)
    assert.True(t, true)
}

func TestCheckOldAksk(t *testing.T) {
    conf, err := CreateConfiguration()
    assert.Nil(t, err)
    profile := CreateProfile("default")
    profile.config = &conf
    err = profile.SetEncryptAkAndSk("TESTACCESSKEYIDNUM01", "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01")
    assert.Nil(t, err)
    paramMap := map[string]string{
        AccessKey: "TESTACCESSKEYIDNUM01",
        SecretKey: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
    }
    err = checkOldAkSk(paramMap, &profile)
    assert.Nil(t, err)
    paramMap = map[string]string{
        AccessKey: "TESTACCESSKEYIDNUM02",
        SecretKey: "TESTsecretKEYIDNUM02TESTsecretKEYIDNUM02",
    }
    err = checkOldAkSk(paramMap, &profile)
    assert.Nil(t, err)
}

func TestCheckConfigureParam(t *testing.T) {
    paramMap := make(map[string]string)
    operation := "init"
    err := CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)

    operation = "set"
    paramMap[Region] = "xxx"
    err = CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)
    delete(paramMap, Region)

    operation = "show"
    paramMap[ProfileField] = "test"
    err = CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)

    operation = "delete"
    err = CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)

    operation = "list"
    paramMap[OutputRows] = "profiles"
    delete(paramMap, ProfileField)
    err = CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)
}

func TestGetProfile(t *testing.T) {
    _, err := GetProfile("test", ProfileField)
    assert.NotNil(t, err)
}

func TestLoadCurrentProfile(t *testing.T) {
    newConfig, err := CreateConfiguration()
    assert.Nil(t, err)
    newConfig.CurrentProfile = "test"
    newProfile := Profile{ProfileName: "test", XAuthToken: "1", AuthMode: meta.XAuthToken}
    newConfig.Profiles = append(newConfig.Profiles, newProfile)
    err = saveConfiguration(newConfig)
    assert.Nil(t, err)
    _, err = LoadCurrentProfile()
    assert.Nil(t, err)
    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func TestSetCurrentProfile(t *testing.T) {
    inputProfile := Profile{ProfileName: "test", XAuthToken: "1", AuthMode: meta.XAuthToken}
    SetCurrentProfile(inputProfile)

    outputProfile := GetCurrentProfile()

    assert.Equal(t, inputProfile, outputProfile)
}

func TestConfigureHelp(t *testing.T) {
    ConfigureHelp()
    assert.True(t, true)
}

func TestConfigureOperationHelp(t *testing.T) {
    ConfigureOperationHelp(InitOperation)
    ConfigureOperationHelp(SetOperation)
    ConfigureOperationHelp(ShowOperation)
    ConfigureOperationHelp(ListOperation)
    ConfigureOperationHelp(DeleteOperation)
    assert.True(t, true)
}

func TestSetConfigure(t *testing.T) {
    meta.SetDefaultPath()
    profileName := "testdnc6b2pQvjomf"
    configuration, err := GetConfiguration()
    paramMap := make(map[string]string)
    paramMap[ProfileField] = profileName
    paramMap[Mode] = "AKSK"
    paramMap[AccessKey] = "H9NNFDXXXXXX3SG65MXW"
    paramMap[SecretKey] = "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"
    paramMap[Region] = "cn-north-7"
    paramMap[SystemProjectId] = "4ff018cxxxxxxf5fbaed94936df31948"
    var currentProfile string
    if err == nil {
        currentProfile = configuration.CurrentProfile
        configuration.deleteProfile(profileName)
        profile, isProfileExist := configuration.GetProfile(profileName)
        assert.Equal(t, util.NullString, profile.ProfileName)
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

func TestConfiguration_GetProfileIndex(t *testing.T) {
    profileName := "default"

    defaultProfile := Profile{
        ProfileName: profileName,
    }

    configuration := &Configuration{
        CurrentProfile: profileName,
        Profiles: []Profile{
            defaultProfile,
        },
    }

    defaultProfile.config = configuration
    idx := configuration.getProfileIndex(profileName)
    assert.Equal(t, 0, idx)

    profileName = "ztt"
    idx = configuration.getProfileIndex(profileName)
    assert.Equal(t, -1, idx)
}

func TestGetInitParam(t *testing.T) {
    profile := CreateProfile("default")
    key, err := util.GenerateCryptKey()
    assert.Nil(t, err)
    nonceStr, err := util.GenerateCryptKey()
    assert.Nil(t, err)
    configuration := Configuration{Crypter: key, Nonce: nonceStr}
    profile.SetConfiguration(&configuration)
    err = profile.SetEncryptAkAndSk("TESTACCESSKEYIDXXX01", "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
    assert.Nil(t, err)
    paramMap := make(map[string]string)
    assert.Error(t, io.EOF, getInitParam(paramMap, AccessKey))
}

func TestIsPathExist(t *testing.T) {
    path := meta.GetRootPath() + cipherRoot
    assert.True(t, IsPathExist(path))
}

func TestIsAkSkEmpty(t *testing.T) {
    ak := "TESTACCESSKEYIDXXX01"
    sk := "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"
    result := IsAkSkEmpty(ak, util.NullString)
    assert.True(t, result)
    result = IsAkSkEmpty(util.NullString, sk)
    assert.True(t, result)
    result = IsAkSkEmpty(ak, sk)
    assert.False(t, result)
}

func TestIsKeyEmpty(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap[ProfileField] = "test"
    paramMap[Mode] = "AKSK"
    result := IsKeyEmpty(paramMap, Mode)
    assert.False(t, result)
    result = IsKeyEmpty(paramMap, OutputRows)
    assert.True(t, result)

}

func TestGetMode(t *testing.T) {
    var isAkSkEmpty bool
    result := getMode(isAkSkEmpty)
    assert.Equal(t, "AKSK", result)
    isAkSkEmpty = true
    result = getMode(isAkSkEmpty)
    assert.Equal(t, "token", result)
}

func TestCheckNewSet(t *testing.T) {
    paramMap := make(map[string]string)
    err := checkNewSet(paramMap)
    assert.NotNil(t, err)
    paramMap[AccessKey] = "H9NNFDXXXXXX3SG65MXW"
    err = checkNewSet(paramMap)
    assert.NotNil(t, err)
    paramMap[SecretKey] = "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"
    err = checkNewSet(paramMap)
    assert.Nil(t, err)
    assert.Equal(t, "AKSK", paramMap[Mode])
    delete(paramMap, Mode)
    delete(paramMap, AccessKey)
    delete(paramMap, SecretKey)
    paramMap[XAuthToken] = "H9NNFDXXXXXX3SG65MXW"
    err = checkNewSet(paramMap)
    assert.Nil(t, err)
    assert.Equal(t, "token", paramMap[Mode])
    paramMap[AccessKey] = "H9NNFDXXXXXX3SG65MXW"
    paramMap[SecretKey] = "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"
    delete(paramMap, Mode)
    err = checkNewSet(paramMap)
    assert.Nil(t, err)
    assert.Equal(t, "AKSK", paramMap[Mode])
    paramMap[Mode] = "token"
    err = checkNewSet(paramMap)
    assert.Nil(t, err)
    assert.Equal(t, "token", paramMap[Mode])
}

func TestIsInputKeyEmpty(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap[ProfileField] = "test"
    paramMap[Region] = "cn-north-7"
    paramMap[SystemProjectId] = "4ff018cxxxxxxf5fbaed94936df31948"
    flag := isInputKeyEmpty(paramMap, []string{AccessKey, SecretKey})
    assert.True(t, flag)
    paramMap[AccessKey] = "H9NNFDXXXXXX3SG65MXW"
    paramMap[SecretKey] = "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"
    flag = isInputKeyEmpty(paramMap, []string{AccessKey, SecretKey})
    assert.False(t, flag)
}

func TestSetLanguage(t *testing.T) {
    conf, err := CreateConfiguration()
    assert.Nil(t, err)
    err = saveConfiguration(conf)
    assert.Nil(t, err)
    SetLanguage()
    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
    assert.True(t, true)
}

func TestInteractiveInitConfig(t *testing.T) {
    meta.SetDefaultPath()
    params := map[string]string{
        AccessKey: "TESTACCESSKEYIDXXX01",
        SecretKey: "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01",
    }
    InteractiveInitConfig(params)
    assert.True(t, true)
}

func TestList(t *testing.T) {
    meta.SetDefaultPath()
    newConfigure, err := CreateConfiguration()
    assert.Nil(t, err)
    paramMap := make(map[string]string)
    paramMap[ProfileField] = "test"
    paramMap[Region] = "cn-north-7"
    paramMap[AccessKey] = "H9NNFDXXXXXX3SG65MXW"
    paramMap[SecretKey] = "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"
    profile := Profile{config: &newConfigure, AuthMode: meta.AkSk}
    err = setProfileValue(paramMap, &profile)
    assert.Nil(t, err)
    newConfigure.modifyProfile(profile)
    listParam := make(map[string]string)
    err = saveConfiguration(newConfigure)
    assert.Nil(t, err)
    List(listParam)
    assert.True(t, true)
}

func TestShow(t *testing.T) {
    meta.SetDefaultPath()
    params := map[string]string{
        "profile": "test",
    }
    Show(params)
    deleteConfiguration()
    assert.True(t, true)
}

func TestGetJsonByte(t *testing.T) {
    profileName := "default"
    configuration := Configuration{
        CurrentProfile: profileName,
        Language:       LangCn,
        Profiles: []Profile{
            CreateProfile(profileName),
        },
    }
    bytes, err := getJsonByte(configuration)
    assert.Nil(t, err)
    assert.True(t, len(bytes) > 0)
}

func TestAutoCompleteHelp(t *testing.T) {
    AutoCompleteHelp()
    assert.True(t, true)
}

func TestAutoCompleteOperationHelp(t *testing.T) {
    AutoCompleteOperationHelp(On)
    AutoCompleteOperationHelp(Off)
    assert.True(t, true)
}

func TestCheckSetParam(t *testing.T) {
    params := map[string]string{}
    standardParamMap := make(map[string]string, 10)
    err := checkSetParam(params, standardParamMap)
    assert.Equal(t, fmt.Errorf(util.GetMessage(util.MSG_PARAM_NO_ERROR, Language)), err)
    params[Mode] = "test"
    err = checkSetParam(params, standardParamMap)
    assert.Equal(t, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_MODE_UNSUPPORT_ERROR, Language, Mode, params[Mode])), err)
    params[Mode] = "AKSK"
    params[AccessKey] = "TESTACCESSKEYIDXXX01"
    err = checkSetParam(params, standardParamMap)
    assert.Equal(t, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_MUST_ERROR, Language)), err)
    params[SecretKey] = "Test"
    err = checkSetParam(params, standardParamMap)
    assert.Nil(t, err)
    params[SecretKey] = "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"
    err = checkSetParam(params, standardParamMap)
    assert.Nil(t, err)
    params[Mode] = "token"
    err = checkSetParam(params, standardParamMap)
    assert.Nil(t, err)
    params[XAuthToken] = "tokenXXX"
    err = checkSetParam(params, standardParamMap)
    assert.Nil(t, err)
    params[lang] = "test"
    err = checkSetParam(params, standardParamMap)
    assert.Equal(t, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_LANGUAGE_UNSUPPORT_ERROR, Language, params[lang])), err)
}

func TestGetOutPutParamsFromMap(t *testing.T) {
    paramMap := map[string]string{
        "output-cols":     "aa",
        "cli-output-rows": "bb",
        "output-rows":     "bbb",
        "output-num":      "false",
        "aa":              "false",
    }
    targetValue := getOutPutParamsFromMap(paramMap)
    assert.Equal(t, "bb", targetValue[0])
    assert.Equal(t, "aa", targetValue[1])
    assert.Equal(t, "false", targetValue[2])
}

func TestReadConfigureFile(t *testing.T) {
    var configuration Configuration
    meta.SetDefaultPath()
    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
    err := readConfigureFile(configPath, &configuration)
    assert.NotNil(t, err)
    configuration, err = CreateConfiguration()
    if err == nil {
        err = saveConfiguration(configuration)
        if err == nil {
            err = readConfigureFile(configPath, &configuration)
            assert.Nil(t, err)
            _ = os.Remove(configPath)
        }
    }
}

func TestGetConfigFilePath(t *testing.T) {
    path := getConfigFilePath()
    assert.True(t, strings.Contains(path, configFile))
}

func TestCheckConfigureFormat(t *testing.T) {
    meta.SetDefaultPath()
    var paramMap map[string]string
    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
    CheckConfigureFormat(paramMap)
    assert.True(t, true)
    configuration, err := CreateConfiguration()
    assert.Nil(t, err)
    if err == nil {
        err = saveConfiguration(configuration)
        assert.Nil(t, err)
        if err == nil {
            CheckConfigureFormat(paramMap)
            _ = os.Remove(configPath)
        }
    }
}

func TestChangeNonce(t *testing.T) {
    newConfigure, err := CreateConfiguration()
    assert.Nil(t, err)
    paramMap := make(map[string]string)
    paramMap[ProfileField] = "test"
    paramMap[Region] = "cn-north-7"
    paramMap[AccessKey] = "H9NNFDXXXXXX3SG65MXW"
    paramMap[SecretKey] = "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"
    profile := Profile{config: &newConfigure, AuthMode: meta.AkSk}
    err = setProfileValue(paramMap, &profile)
    assert.Nil(t, err)
    newConfigure.modifyProfile(profile)
    err = changeNonce(&newConfigure)
    assert.Nil(t, err)
    resultProfile, flag := newConfigure.GetProfile("test")
    assert.True(t, flag)
    akTemp, err := resultProfile.GetEncryptAccessKeyId()
    assert.Nil(t, err)
    assert.Equal(t, "H9NNFDXXXXXX3SG65MXW", akTemp)
    skTemp, err := resultProfile.GetEncryptSecretAccessKey()
    assert.Nil(t, err)
    assert.Equal(t, "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58", skTemp)
}

func TestDecryptProfileProjectId(t *testing.T) {
    configuration, err := CreateConfiguration()
    assert.Nil(t, err)
    err = decryptProfileProjectId(&configuration)
    assert.Nil(t, err)
    profile1 := Profile{ProfileName: "test1", config: &configuration}
    cryptData, _ := util.AesEncrypt([]byte("projectIdxxxxxxxxxxxxxxxxxxxx001"), util.GCM, profile1.config.Crypter, profile1.config.Nonce)
    profile1.ProjectId = util.Base64Encode(cryptData)
    configuration.Profiles = append(configuration.Profiles, profile1)
    err = decryptProfileProjectId(&configuration)
    assert.Nil(t, err)
    assert.Equal(t, "projectIdxxxxxxxxxxxxxxxxxxxx001", configuration.Profiles[0].ProjectId)
}

func TestProcessUserConfirmation(t *testing.T) {
    standardParamMap := map[string]string{
        ProfileField: "test1",
        AccessKey:    "TESTACCESSKEYIDXXX01",
        SecretKey:    "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01",
    }
    isSetErr, err := processUserConfirmation(standardParamMap)
    assert.NotNil(t, err)
    assert.False(t, isSetErr)
}

func TestCheckLevel(t *testing.T) {
    result, err := checkLevel("level", "test")
    assert.NotNil(t, err)
    assert.Equal(t, -1, result)
    result, err = checkLevel("level", "info")
    assert.Nil(t, err)
    assert.Equal(t, 4, result)
}

func TestCheckIntTypeParam(t *testing.T) {
    result, err := checkIntTypeParam(maxFileSize, "test")
    assert.NotNil(t, err)
    assert.Equal(t, -1, result)
    result, err = checkIntTypeParam(maxFileSize, "-10")
    assert.NotNil(t, err)
    assert.Equal(t, -1, result)
    result, err = checkIntTypeParam(maxFileSize, "10")
    assert.Nil(t, err)
    assert.Equal(t, 10, result)
}

func TestCheckLogSetParam(t *testing.T) {
    paramMap := make(map[string]string)
    logMap := make(map[string]int, 4)
    paramMap[retentionPeriod] = "test"
    result, err := checkLogSetParam(paramMap)
    assert.NotNil(t, err)
    paramMap[retentionPeriod] = "30"
    result, err = checkLogSetParam(paramMap)
    assert.Nil(t, err)
    logMap[retentionPeriod] = 30
    assert.Equal(t, logMap, result)

    paramMap[maxFileSize] = "test"
    result, err = checkLogSetParam(paramMap)
    assert.NotNil(t, err)
    paramMap[maxFileSize] = "10"
    result, err = checkLogSetParam(paramMap)
    assert.Nil(t, err)
    logMap[maxFileSize] = 10
    assert.Equal(t, logMap, result)

    paramMap[maxFileNum] = "test"
    result, err = checkLogSetParam(paramMap)
    assert.NotNil(t, err)
    paramMap[maxFileNum] = "10"
    result, err = checkLogSetParam(paramMap)
    assert.Nil(t, err)
    logMap[maxFileNum] = 10
    assert.Equal(t, logMap, result)

    paramMap[level] = "test"
    result, err = checkLogSetParam(paramMap)
    assert.NotNil(t, err)
    paramMap[level] = "info"
    result, err = checkLogSetParam(paramMap)
    assert.Nil(t, err)
    logMap[level] = 4
    assert.Equal(t, logMap, result)
}

func TestSetLogConfig(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap[maxFileSize] = "10"
    paramMap[maxFileNum] = "3"
    paramMap[level] = "info"
    paramMap[retentionPeriod] = "30"
    result := SetLogConfig(paramMap)
    assert.Nil(t, result)
}

func TestGetLogConfig(t *testing.T) {
    result, err := GetLogConfig()
    assert.Nil(t, err)
    assert.Equal(t, logrus.InfoLevel, result.LogLevel)
    assert.Equal(t, int64(10), result.MaxFileSize)
    assert.Equal(t, 3, result.MaxFileNum)
    assert.Equal(t, 30, result.LogRetentionPeriod)
}

func TestShowLogConfig(t *testing.T) {
    ShowLogConfig()
    util.RemovePath(meta.GetRootPath() + util.CliLogConfigName)
    assert.True(t, true)
}

func TestLogOperationHelp(t *testing.T) {
    LogOperationHelp()
    assert.True(t, true)
}

func TestLogDetailOperationHelp(t *testing.T) {
    LogDetailOperationHelp(SetOperation)
    assert.True(t, true)
}

func TestLogSetHelp(t *testing.T) {
    logSetHelp()
    assert.True(t, true)
}

func TestLogShowHelp(t *testing.T) {
    logShowHelp()
    assert.True(t, true)
}

func TestWriteConfigureFileToLocal(t *testing.T) {
    meta.SetDefaultPath()
    err := writeConfigureFileToLocal(meta.GetRootPath()+"test.txt", []byte("testBytes"), 0600)
    assert.Nil(t, err)
    util.RemovePath(meta.GetRootPath() + "test.txt")
}
