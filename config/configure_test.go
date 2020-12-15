// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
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
    "strings"
    "testing"
)

var write = new(bytes.Buffer)

func TestCreateConfiguration(t *testing.T) {
    configuration := Configuration{
        Language: util.LangCn,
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
        Language:       util.LangCn,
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
        Language:       util.LangCn,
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
        Language:       util.LangCn,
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
    write.Reset()
    configureInitHelp(write)
    expect := "  初始化并且添加一个默认的profile\n\nUsage:\n  hcloud configure init\n"
    assert.Equal(t, expect, write.String())
}

func TestConfigureSetHelp(t *testing.T) {
    write.Reset()
    configureSetHelp(write)
    expect := `
Params:
  --profile <cli-profile>
    optional    string    指定profile
  --access-key <cli-access-key>
    optional    string    AKSK模式时需要的参数Access Key Id,可使用 ` + "`hcloud configure set`" + ` 命令配置在文件中
  --secret-key <cli-secret-key>
    optional    string    AKSK模式时需要的参数Secret Access Key,可使用 ` + "`hcloud configure set`" + ` 命令配置在文件中
  --project-id <cli-project-id>
    optional    string    指定项目ID
  --region <cli-region>
    optional    string    指定区域
  --mode <cli-mode>
    optional    string    指定鉴权模式,AKSK或者token
  --security-token <cli-security-token>
    optional    string    用户获取的临时token,必须和临时AKSK同时使用
  --X-Auth-Token <cli-x-auth-token>
    optional    string    系统颁发给IAM用户的访问令牌,承载用户的身份、权限等信息
  --lang <cli-lang>
    optional    string    指定语言[cn|en]
  --domain-id <cli-domain-id>
    optional    string    账号ID
  --read-timeout <cli-read-timeout>
    optional    int       指定I/O超时时间(秒)
  --connect-timeout <cli-connect-timeout>
    optional    int       指定请求连接超时时间(秒)
  --retry-count <cli-retry-count>
    optional    int       指定请求连接重试次数
`
    assert.Contains(t, write.String(), "hcloud configure set --profile=profileName --param1=value1 ...")
    assert.Contains(t, write.String(), expect)
}

func TestConfigureListHelp(t *testing.T) {
    write.Reset()
    configureListHelp(write)
    expect := `
Params:
  --output-rows <cli-output-rows>
    optional    string    表格化输出时,指定需要打印的层级
  --output-cols <cli-output-cols>
    optional    string    表格化输出时,指定需要打印的字段
  --output-num <cli-output-num>
    optional    string    表格化输出时,是否打印行号
`
    assert.Contains(t, write.String(), "hcloud configure list [--output-rows=profiles]")
    assert.Contains(t, write.String(), expect)
}

func TestConfigureShowHelp(t *testing.T) {
    write.Reset()
    configureShowHelp(write)
    expect := `
Params:
  --profile <cli-profile>
    required    string    指定profile
  --output-rows <cli-output-rows>
    optional    string    表格化输出时,指定需要打印的层级
  --output-cols <cli-output-cols>
    optional    string    表格化输出时,指定需要打印的字段
  --output-num <cli-output-num>
    optional    string    表格化输出时,是否打印行号
`
    assert.Contains(t, write.String(), "hcloud configure show --profile=profileName [--output-cols=name,mode,accessKeyId,secretAccessKey]")
    assert.Contains(t, write.String(), expect)
}

func TestConfigureDeleteHelp(t *testing.T) {
    write.Reset()
    configureDeleteHelp(write)
    assert.Contains(t, write.String(), "hcloud configure delete --profile=profileName")
    assert.Contains(t, write.String(), "--profile <cli-profile>\n    required    string    指定profile")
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
    write.Reset()
    ConfigureHelp(write)
    assert.Contains(t, write.String(), "Description:\n  配置管理, 进行profile配置添加、删除和修改等操作")
    assert.Contains(t, write.String(), "Usage:\n  hcloud configure <operation> --param1=value1 ...")
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "Available Operations:\n  init\n  set\n  list\n  show\n  delete\n  test\n")
    }
}

func TestConfigureOperationHelp(t *testing.T) {
    write.Reset()
    ConfigureOperationHelp(InitOperation, write)
    assert.Contains(t, write.String(), "初始化并且添加一个默认的profile")
    assert.Contains(t, write.String(), "hcloud configure init")

    write.Reset()
    ConfigureOperationHelp(SetOperation, write)
    assert.Contains(t, write.String(), "--retry-count <cli-retry-count>\n    optional    int       指定请求连接重试次数")
    assert.Contains(t, write.String(), "--lang <cli-lang>\n    optional    string    指定语言[cn|en]")

    write.Reset()
    ConfigureOperationHelp(ShowOperation, write)
    assert.Contains(t, write.String(), "hcloud configure show --profile=profileName [--output-cols=name,mode,accessKeyId,secretAccessKey]")
    assert.Contains(t, write.String(), "--output-rows <cli-output-rows>\n    optional    string    表格化输出时,指定需要打印的层级")

    write.Reset()
    ConfigureOperationHelp(ListOperation, write)
    assert.Contains(t, write.String(), "hcloud configure list [--output-rows=profiles]")
    assert.Contains(t, write.String(), "--output-cols <cli-output-cols>\n    optional    string    表格化输出时,指定需要打印的字段")

    write.Reset()
    ConfigureOperationHelp(DeleteOperation, write)
    assert.Contains(t, write.String(), "hcloud configure delete --profile=profileName")
    assert.Contains(t, write.String(), "--profile <cli-profile>\n    required    string    指定profile")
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
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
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
    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
    conf, err := CreateConfiguration()
    assert.Nil(t, err)
    err = saveConfiguration(conf)
    assert.Nil(t, err)
    SetLanguage()
    assert.Equal(t, util.LangCn, util.Language)
    _ = os.Remove(configPath)
    SetLanguage()
    assert.Equal(t, util.LangCn, util.Language)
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
        Language:       util.LangCn,
        Profiles: []Profile{
            CreateProfile(profileName),
        },
    }
    bytes, err := getJsonByte(configuration)
    assert.Nil(t, err)
    assert.True(t, len(bytes) > 0)
}

func TestAutoCompleteHelp(t *testing.T) {
    write.Reset()
    AutoCompleteHelp(write)
    assert.Contains(t, write.String(), "Description:\n  命令行自动补全开关, 包含自动补全的开启和关闭")
    assert.Contains(t, write.String(), "Usage:\n  hcloud auto-complete <operation>")
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "Available Operations:\n  on\n  off\n")
    }
}

func TestAutoCompleteOperationHelp(t *testing.T) {
    write.Reset()
    AutoCompleteOperationHelp(On, write)
    assert.Contains(t, write.String(), "开启自动补全功能")
    assert.Contains(t, write.String(), "hcloud auto-complete on")

    write.Reset()
    AutoCompleteOperationHelp(Off, write)
    assert.Contains(t, write.String(), "关闭自动补全功能")
    assert.Contains(t, write.String(), "hcloud auto-complete off")
}

func TestCheckSetParam(t *testing.T) {
    params := map[string]string{}
    standardParamMap := make(map[string]string, 10)
    err := checkSetParam(params, standardParamMap)
    assert.Equal(t, fmt.Errorf(util.GetMessage(util.MSG_PARAM_NO_ERROR)), err)
    params[Mode] = "test"
    err = checkSetParam(params, standardParamMap)
    assert.Equal(t, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_MODE_UNSUPPORT_ERROR, Mode, params[Mode])), err)
    params[Mode] = "AKSK"
    params[AccessKey] = "TESTACCESSKEYIDXXX01"
    err = checkSetParam(params, standardParamMap)
    assert.Equal(t, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_MUST_ERROR)), err)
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
    assert.Equal(t, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_LANGUAGE_UNSUPPORT_ERROR, params[lang])), err)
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
    write.Reset()
    ShowLogConfig(write)
    expect := "{\n  \"logLevel\": \"info\",\n  \"logRetentionPeriod\": 30,\n  \"maxFileNum\": 3,\n  \"maxFileSize\": 10\n}\n"
    assert.Equal(t, expect, write.String())
    util.RemovePath(meta.GetRootPath() + util.CliLogConfigName)
}

func TestLogOperationHelp(t *testing.T) {
    write.Reset()
    LogOperationHelp(write)
    expect := "\nHCloud (Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\nDescription:\n  配置或查看日志相关参数\n\nUsage:\n" +
        "  hcloud log <operation>\n\nAvailable Operations:\n"
    if util.IsWindows() {
        assert.Equal(t, expect, write.String())
    } else {
        assert.Equal(t, expect+"  set\n  show\n", write.String())
    }

}

func TestLogDetailOperationHelp(t *testing.T) {
    write.Reset()
    LogDetailOperationHelp(SetOperation, write)
    expect := `
Params:
  --level
    optional    string    指定日志记录级别[info|warning|error]
  --max-file-size
    optional    int       指定单个日志文件大小(M)（0表示日志不切分）
  --max-file-num
    optional    int       指定日志文件保留个数（0表示保留所有日志文件）
  --retention-period
    optional    int       指定日志文件保留时间(天)（0表示永久保留）
`
    assert.Contains(t, write.String(), "Description:\n  配置日志相关参数")
    assert.Contains(t, write.String(), "Usage:\n  hcloud log set --level=info --param1=value1 ...")
    assert.Contains(t, write.String(), expect)

    write.Reset()
    LogDetailOperationHelp(ShowOperation, write)
    assert.Contains(t, write.String(), "Description:\n  列出所有日志相关参数")
    assert.Contains(t, write.String(), "Usage:\n  hcloud log show")
}

func TestWriteConfigureFileToLocal(t *testing.T) {
    meta.SetDefaultPath()
    err := writeConfigureFileToLocal(meta.GetRootPath()+"test.txt", []byte("testBytes"), 0600)
    assert.Nil(t, err)
    util.RemovePath(meta.GetRootPath() + "test.txt")
}
