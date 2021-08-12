// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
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
    "path/filepath"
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
    defaultProfile := Profile{ProfileName: profileName}
    configuration := &Configuration{CurrentProfile: profileName, Profiles: []Profile{defaultProfile}}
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
        ConnectTimeout:  5,
        ReadTimeout:     10,
    }

    return p, paramMap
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
    _ = meta.SetDefaultPath()
    if util.CliLog == nil {
        util.CliLog = logrus.New()
    }
    util.SetCliLoggerFormat("configure", InitOperation)
    profileName := "default"
    accessKey := "TESTACCESSKEYIDXXX01"
    p, paramMap := getProfileAndParamMap(profileName, accessKey, "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
    configuration := getConfigurationWithProfile(profileName, p)
    cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    rootPath := filepath.Join(meta.GetRootPath(), cipherRoot)

    isPathExist := IsPathExist(cipherPath, configPath, rootPath)
    if isPathExist {
        util.RemovePath(cipherPath, configPath, rootPath)
    }
    // 初始化一个含有default profile的configuration
    NormalInit(paramMap)

    config, err := GetConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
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
    _ = meta.SetDefaultPath()
    if util.CheckCloudShell() {
        IsMutual = true
    }
    defaultProfile, paramMap := getProfileAndParamMap("default", "TESTACCESSKEYIDXXX01", "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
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
    cryptData, _ := util.AesEncrypt([]byte(defaultProfile.AccessKeyId), util.GCM, config.Crypter, config.Nonce)
    defaultProfile.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(defaultProfile.SecretAccessKey), util.GCM, config.Crypter, config.Nonce)
    defaultProfile.SecretAccessKey = util.Base64Encode(cryptData)
    configuration.modifyProfile(defaultProfile)
    assert.Equal(t, configuration, config)

    // 新增一个test profile
    testProfile, paramMap := getProfileAndParamMap("test", "TESTACCESSKEYIDXXX01", "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
    configuration.Profiles = append(configuration.Profiles, testProfile)
    configuration.CurrentProfile = "test"
    isSetErr, err = Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    config, err = GetConfiguration()
    assert.Nil(t, err)
    cryptData, _ = util.AesEncrypt([]byte(testProfile.AccessKeyId), util.GCM, config.Crypter, config.Nonce)
    testProfile.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(testProfile.SecretAccessKey), util.GCM, config.Crypter, config.Nonce)
    testProfile.SecretAccessKey = util.Base64Encode(cryptData)
    configuration.modifyProfile(testProfile)
    assert.Equal(t, configuration, config)

    configPath := filepath.Join(meta.GetRootPath(), configFile)
    _ = os.Remove(configPath)
}

func TestDelete(t *testing.T) {
    _ = meta.SetDefaultPath()
    profileName := "default"
    accessKey := "TESTACCESSKEYIDXXX01"
    defaultProfile, paramMap := getProfileAndParamMap(profileName, accessKey, "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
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
    testProfile, paramMap := getProfileAndParamMap("test", accessKey, "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
    isSetErr, err = Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    Delete(deleteMap)
    config, err = GetConfiguration()
    assert.Nil(t, err)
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

    configPath := filepath.Join(meta.GetRootPath(), configFile)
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
  --mode <cli-mode>
    optional    string    指定认证模式,AKSK或者token
  --region <cli-region>
    optional    string    指定区域
  --access-key <cli-access-key>
    optional    string    AKSK模式时需要的参数Access Key Id,可使用` + "`hcloud configure set`" + `命令配置在文件中
  --secret-key <cli-secret-key>
    optional    string    AKSK模式时需要的参数Secret Access Key,可使用` + "`hcloud configure set`" + `命令配置在文件中
  --X-Auth-Token <cli-x-auth-token>
    optional    string    系统颁发给IAM用户的访问令牌,承载用户的身份、权限等信息
  --security-token <cli-security-token>
    optional    string    用户获取的临时token,必须和临时AK/SK同时使用
  --lang <cli-lang>
    optional    string    指定语言[cn|en]
  --project-id <cli-project-id>
    optional    string    指定项目ID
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
    optional    string    table输出时,指定需要打印的层级
  --output-cols <cli-output-cols>
    optional    string    table输出时,指定需要打印的字段
  --output-num <cli-output-num>
    optional    string    table输出时,是否打印行号
  --json-filter <cli-json-filter>
    optional    string    json输出时,对json结果执行JMESPath查询
`
    assert.Contains(t, write.String(), "hcloud configure list [--output-rows=profiles]")
    assert.Contains(t, write.String(), expect)
}

func TestConfigureShowHelp(t *testing.T) {
    write.Reset()
    configureShowHelp(write)
    assert.Contains(t, write.String(), "hcloud configure show --profile=profileName [--output-cols=name,mode,accessKeyId,secretAccessKey]")
    assert.Contains(t, write.String(), "--profile <cli-profile>")
    assert.Contains(t, write.String(), "--output-rows <cli-output-rows>")
    assert.Contains(t, write.String(), "--output-cols <cli-output-cols>")
    assert.Contains(t, write.String(), "--output-num <cli-output-num>")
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

func TestGetProfile(t *testing.T) {
    _, err := GetProfile("test")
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
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    _ = os.Remove(configPath)
}

func TestConfigureHelp(t *testing.T) {
    write.Reset()
    ConfigureHelp(write)
    assert.Contains(t, write.String(), "Description:\n  配置管理,进行profile配置添加、删除和修改等操作")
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
    assert.Contains(t, write.String(), "--output-rows <cli-output-rows>\n    optional    string    table输出时,指定需要打印的层级")

    write.Reset()
    ConfigureOperationHelp(ListOperation, write)
    assert.Contains(t, write.String(), "hcloud configure list [--output-rows=profiles]")
    assert.Contains(t, write.String(), "--output-cols <cli-output-cols>\n    optional    string    table输出时,指定需要打印的字段")

    write.Reset()
    ConfigureOperationHelp(DeleteOperation, write)
    assert.Contains(t, write.String(), "hcloud configure delete --profile=profileName")
    assert.Contains(t, write.String(), "--profile <cli-profile>\n    required    string    指定profile")
}

func TestSetConfigure(t *testing.T) {
    _ = meta.SetDefaultPath()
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

func TestConfiguration_GetProfileIndex(t *testing.T) {
    profileName := "default"
    defaultProfile := Profile{ProfileName: profileName}
    configuration := &Configuration{CurrentProfile: profileName, Profiles: []Profile{defaultProfile}}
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
    path := filepath.Join(meta.GetRootPath(), cipherRoot)
    assert.True(t, IsPathExist(path))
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
    configPath := filepath.Join(meta.GetRootPath(), configFile)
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
    _ = meta.SetDefaultPath()
    newConfigure, err := CreateConfiguration()
    assert.Nil(t, err)
    paramMap := map[string]string{ProfileField: "test", Region: "cn-north-7",
        AccessKey: "H9NNFDXXXXXX3SG65MXW", SecretKey: "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"}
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
    _ = meta.SetDefaultPath()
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
    bytesValue, err := getJsonByte(configuration)
    assert.Nil(t, err)
    assert.True(t, len(bytesValue) > 0)
}

func TestAutoCompleteHelp(t *testing.T) {
    write.Reset()
    AutoCompleteHelp(write)
    assert.Contains(t, write.String(), "Description:\n  命令行自动补全开关,包含自动补全的开启和关闭")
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
    assert.Equal(t, fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, Mode, params[Mode], modeOptions)), err)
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
    assert.Equal(t, fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, lang, params[lang], langOptions)), err)
}

func TestGetOutPutParamsFromMap(t *testing.T) {
    paramMap := map[string]string{
        OutputCols:        "aa",
        OutputRowsWithCli: "bb",
        OutputRows:        "bbb",
        OutputNum:         "false",
        "aa":              "false",
        JsonFilter:        "what",
        JsonFilterWithCli: "test",
    }
    outputInfo := BuildInitOutputInfo()
    targetValue := getOutPutParamsFromMap(outputInfo, paramMap)
    assert.Equal(t, "bb", targetValue[0])
    assert.Equal(t, "aa", targetValue[1])
    assert.Equal(t, "false", targetValue[2])
    assert.Equal(t, "test", targetValue[3])
    assert.Equal(t, OutputRowsWithCli, outputInfo.TableRowsKey)
    assert.Equal(t, OutputCols, outputInfo.TableColsKey)
    assert.Equal(t, JsonFilterWithCli, outputInfo.JsonFilterKey)
}

func TestReadConfigureFile(t *testing.T) {
    var configuration Configuration
    _ = meta.SetDefaultPath()
    configPath := filepath.Join(meta.GetRootPath(), configFile)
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

func TestCheckConfigureFormat(t *testing.T) {
    _ = meta.SetDefaultPath()
    var paramMap map[string]string
    configPath := filepath.Join(meta.GetRootPath(), configFile)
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
    paramMap := map[string]string{ProfileField: "test", Region: "cn-north-7",
        AccessKey: "H9NNFDXXXXXX3SG65MXW", SecretKey: "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"}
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

func TestWriteConfigureFileToLocal(t *testing.T) {
    _ = meta.SetDefaultPath()
    err := writeConfigureFileToLocal(filepath.Join(meta.GetRootPath(), "test.txt"), []byte("testBytes"), 0600)
    assert.Nil(t, err)
    util.RemovePath(filepath.Join(meta.GetRootPath(), "test.txt"))
}

func TestGetColAndRowValues(t *testing.T) {
    var tableParam = [4]string{"vpcs[0:2"}
    cols, rows := GetColAndRowValues(tableParam)
    assert.Len(t, cols, 1)
    assert.Equal(t, "vpcs[0:2", rows)

    tableParam = [4]string{"vpcs[0].routes", "destination,nexthop"}
    cols, rows = GetColAndRowValues(tableParam)
    assert.Len(t, cols, 3)
    assert.Equal(t, "vpcs[0].routes", rows)

    tableParam = [4]string{"", "name,mode,projectId", util.NullString}
    cols, rows = GetColAndRowValues(tableParam)
    assert.Len(t, cols, 4)
    assert.Equal(t, util.NullString, rows)

    tableParam = [4]string{"", "name,mode,projectId", "false"}
    cols, _ = GetColAndRowValues(tableParam)
    assert.Len(t, cols, 3)
}

func TestPrintResultAccordingToFormat(t *testing.T) {
    write.Reset()
    inputMap := map[string]string{
        JsonFilterWithCli: "mode",
        JsonFilter:        "aa.cc",
        OutputCols:        "accessKeyId",
        OutputNum:         "false",
    }
    testProfile := Profile{
        ProfileName:     "test",
        AuthMode:        "modeTest",
        AccessKeyId:     "akTest",
        SecretAccessKey: "skTest",
    }
    jsonStr, err := getJsonByte(testProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    printResultByOutPutParams(inputMap, jsonStr, write)
    assert.Equal(t, util.NullString, write.String())

    write.Reset()
    inputMap = map[string]string{
        JsonFilterWithCli: "mode",
        JsonFilter:        "aa.cc",
    }
    printResultByOutPutParams(inputMap, jsonStr, write)
    assert.Equal(t, "\"modeTest\"\n", write.String())
}

func TestJMESPathAndPrintln(t *testing.T) {
    write.Reset()
    outputInfo := BuildInitOutputInfo()
    outputInfo.FilterExpression = "cliJsonFilter"
    inputStr := `{"cli-json-filter":"mode","json-filter":"aa.cc","outputCols":"accessKeyId","output-num":"false"}`
    jMESPathAndPrintln([]byte(inputStr), outputInfo, write)
    except := `{
  "cli-json-filter": "mode",
  "json-filter": "aa.cc",
  "outputCols": "accessKeyId",
  "output-num": "false"
}
`
    assert.Equal(t, except, write.String())

    write.Reset()
    outputInfo.FilterExpression = "outputCols"
    jMESPathAndPrintln([]byte(inputStr), outputInfo, write)
    assert.Equal(t, "\"accessKeyId\"\n", write.String())

    write.Reset()
    outputInfo.FilterExpression = util.NullString
    jMESPathAndPrintln([]byte(inputStr), outputInfo, write)
    assert.Equal(t, except, write.String())

    write.Reset()
    outputInfo.FilterExpression = JsonFilterWithCli
    jMESPathAndPrintln([]byte(inputStr), outputInfo, write)
    assert.Equal(t, "\"mode\"\n", write.String())
}

func TestBuildTableParamAndOutPut(t *testing.T) {
    outputInfo := &util.OutputInfo{OutputFormat:util.TableFormat,TableRowsKey:OutputRows,TableColsKey:OutputCols}
    outputValues := [4]string{
        "response_body.token.catalog[0].endpoints[0]","interface","true","",
    }
    bodyStr := `{
    "response_body": {
        "token": {
            "expires_at": "2021-08-07T02:44:04.178000Z",
            "methods": [
                "password"
            ],
            "catalog": [
                {
                    "endpoints": [
                        {
                            "id": "5522ec63xxxxxxxxxxxx8ac297d",
                            "interface": "public",
                            "region": "br-iaas-odin1",
                            "region_id": "br-iaas-odin1",
                            "url": "https://dss.br-iaas-odin1.huaweicloud.com/v1/5522ec63xxxxxxxxxxxx8ac297d"
                        }
                    ],
                    "name": "dss",
                    "type": "dss"
                }
            ]
        }
    }
}`
    buildTableParamAndOutPut(outputInfo,outputValues, bodyStr)
    assert.True(t, true)
}
