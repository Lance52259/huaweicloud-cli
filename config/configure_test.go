package config

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "os"
    "testing"
)

func TestCreateConfiguration(t *testing.T) {
    profileName := "default"
    configuration := Configuration{
        CurrentProfile: profileName,
        Language:       LangCn,
        Profiles: []Profile{
            CreateProfile(profileName),
        },
    }

    config := CreateConfiguration(profileName)
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    assert.Equal(t, config, configuration)

    deleteConfiguration()
}

func TestGetConfiguration(t *testing.T) {
    config, err := GetConfiguration()
    assert.NotNilf(t, err, "error message %s", err)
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
    p, isExist := configuration.getProfile(profileName)
    assert.True(t, isExist)
    assert.Equal(t, defaultProfile, p)

    p, isExist = configuration.getProfile("test")
    assert.False(t, isExist)
    assert.Equal(t, p, Profile{config: configuration})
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
        OutputFormat:    JsonFormat,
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
    profileName := "default"
    accessKey := "TESTACCESSKEYIDXXX01"
    secretKey := "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"
    p, paramMap := getProfileWithParam(profileName, accessKey, secretKey)
    configuration := getConfigurationWithProfile(profileName, p)
    cipherPath := meta.GetRootPath() + cipherFile
    configPath := meta.GetRootPath() + configFile
    rootPath := meta.GetRootPath() + cipherRoot

    isPathExist := IsPathExist(cipherPath, configPath, rootPath)
    if isPathExist {
        util.RemovePath(cipherPath, configPath, rootPath)
    }
    cipherKey, _ := LoadCipherKey()
    // 初始化一个含有default profile的configuration
    NormalInit(paramMap, cipherKey)

    config, err := GetConfiguration()
    assert.Nil(t, err)
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    cryptData, _ := util.AesEncrypt([]byte(p.AccessKeyId), util.GCM, config.Crypter)
    p.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(p.SecretAccessKey), util.GCM, config.Crypter)
    p.SecretAccessKey = util.Base64Encode(cryptData)
    configuration.modifyProfile(p)
    assert.Equal(t, configuration, config)

    pf, isExist := config.getProfile(profileName)
    assert.True(t, isExist)
    pf.SetConfiguration(nil)
    assert.Equal(t, p, pf)

    deleteConfiguration()
}

func TestSet(t *testing.T) {
    if CheckCloudShell() {
        IsMutual = true
    }
    profileName := "default"
    accessKey := "TESTACCESSKEYIDXXX01"
    secretKey := "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"
    p, paramMap := getProfileWithParam(profileName, accessKey, secretKey)
    configuration := getConfigurationWithProfile(profileName, p)

    // 创建一个含有default profile的configuration
    err := Set(paramMap)
    assert.Nil(t, err)
    config, err := GetConfiguration()
    assert.Nil(t, err)
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    cryptData, _ := util.AesEncrypt([]byte(p.AccessKeyId), util.GCM, config.Crypter)
    p.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(p.SecretAccessKey), util.GCM, config.Crypter)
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

    err = Set(paramMap)
    assert.Nil(t, err)
    config, err = GetConfiguration()
    assert.Nil(t, err)
    configuration.CryptKey = config.CryptKey
    configuration.Crypter = config.Crypter
    cryptData, _ = util.AesEncrypt([]byte(testProfile.AccessKeyId), util.GCM, config.Crypter)
    testProfile.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(testProfile.SecretAccessKey), util.GCM, config.Crypter)
    testProfile.SecretAccessKey = util.Base64Encode(cryptData)
    configuration.modifyProfile(testProfile)
    assert.Equal(t, configuration, config)

    deleteConfiguration()
}

func TestDelete(t *testing.T) {
    profileName := "default"
    accessKey := "TESTACCESSKEYIDXXX01"
    secretKey := "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"
    defaultProfile, paramMap := getProfileAndParamMap(profileName, accessKey, secretKey)
    defaultProfile.Region = "cn-north-1"

    // 创建只有一个default profile的configuration，然后删除default profile,再判断configuration是否删除
    err := Set(paramMap)
    assert.Equal(t, err, nil)
    deleteMap := make(map[string]string)
    deleteMap[ProfileField] = profileName
    Delete(deleteMap)
    config, err := GetConfiguration()
    assert.NotNilf(t, err, "error message %s", err)
    assert.Equal(t, config, Configuration{})

    // 创建一个包含default profile的configuration, 然后新增一个test profile, 删除default profile，判断configuration是否存在test profile,并且CurrentProfile修改为test
    err = Set(paramMap)
    assert.Equal(t, err, nil)
    testProfile, paramMap := getProfileAndParamMap("test", accessKey, secretKey)
    err = Set(paramMap)
    assert.Equal(t, err, nil)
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
    cryptData, _ := util.AesEncrypt([]byte(testProfile.AccessKeyId), util.GCM, config.Crypter)
    testProfile.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(testProfile.SecretAccessKey), util.GCM, config.Crypter)
    testProfile.SecretAccessKey = util.Base64Encode(cryptData)
    configuration.modifyProfile(testProfile)

    assert.Equal(t, config, configuration)

    deleteConfiguration()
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
    conf := CreateConfiguration("fefault")
    profile := CreateProfile("default")
    profile.config = &conf
    err := profile.SetEncryptAkAndSk("TESTACCESSKEYIDNUM01", "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01")
    assert.Nil(t, err)
    paramMap := map[string]string{
        AccessKey: "TESTACCESSKEYIDNUM01",
        SecretKey: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
    }
    err = checkOldAksk(paramMap, &profile)
    assert.Nil(t, err)

    paramMap = map[string]string{
        AccessKey: "TESTACCESSKEYIDNUM02",
        SecretKey: "TESTsecretKEYIDNUM02TESTsecretKEYIDNUM02",
    }
    err = checkOldAksk(paramMap, &profile)
    assert.Equal(t, fmt.Errorf(util.GetMessage(util.MSG_READ_INPUT_MESSAGE_ERROR, Language)), err)
}

func TestGetConfigureParamUsage(t *testing.T) {
    params := []string{ProfileField, AccessKey, SecretKey, SystemProjectId, Region, Mode, SecurityToken, XAuthToken, lang}
    expect := []string{"profile name", "access key", "secrete key", "project id", "region id", "authentication mode", "security-token", "x-auth-token", "language[cn|en]"}
    for index := 0; index < len(params); index++ {
        result := getConfigureParamUsage(params[index])
        assert.Equal(t, expect[index], result)
    }
}

func TestCheckConfigureParam(t *testing.T) {
    paramMap := make(map[string]string)
    operation := "init"
    err := CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)

    operation = "show"
    paramMap[ProfileField] = "test"
    err = CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)

    operation = "delete"
    err = CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)

    paramMap[Region] = "xxx"
    err = CheckConfigureParam(paramMap, operation)
    assert.NotNil(t, err)

    operation = "list"
    paramMap[OutputRows] = "profiles"
    delete(paramMap, Region)
    delete(paramMap, ProfileField)
    err = CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)
}

func TestGetAndPrintDefaultValue(t *testing.T) {
    params := []string{AccessKey, SecretKey, SystemProjectId, Region, DomainId, "test"}
    expect := []string{"Access Key[]: ", "Secret Key[]: ", "Project ID[]: ", "Region Name[]: ", "Domain ID[]: ", ""}

    for index := 0; index < len(params); index++ {
        result := getAndPrintDefaultValue(params[index])
        assert.Equal(t, expect[index], result)
    }
}

func TestGetProfile(t *testing.T) {
    _, err := GetProfile("test")
    assert.NotNil(t, err)
}

func TestLoadCurrentProfile(t *testing.T) {
    config := CreateConfiguration("test01")
    err := saveConfiguration(config)
    assert.Nil(t, err)

    _, err = LoadCurrentProfile()
    assert.Nil(t, err)

    deleteConfiguration()
}

func TestSetCurrentProfile(t *testing.T) {
    intputProfile := Profile{ProfileName: "test", XAuthToken: "1", AuthMode: meta.XAuthToken}
    SetCurrentProfile(intputProfile)

    outputProfile := GetCurrentProfile()

    assert.Equal(t, intputProfile, outputProfile)
}

func TestModeAndKeyCheck(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap[Mode] = "AKSK"
    paramMap[AccessKey] = "TESTACCESSKEYIDNUM01"
    paramMap[SecretKey] = "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"
    paramMap[XAuthToken] = "1"
    err := modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    delete(paramMap, XAuthToken)
    err = modeAndKeyCheck(paramMap)
    assert.Nil(t, err)
    delete(paramMap, SecretKey)
    err = modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    paramMap[SecretKey] = "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"
    delete(paramMap, AccessKey)
    err = modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    paramMap[Mode] = "token"
    paramMap[AccessKey] = "1"
    paramMap[SecretKey] = "1"
    paramMap[XAuthToken] = "1"
    err = modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    delete(paramMap, XAuthToken)
    err = modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    paramMap[XAuthToken] = "1"
    delete(paramMap, SecretKey)
    err = modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    delete(paramMap, AccessKey)
    err = modeAndKeyCheck(paramMap)
    assert.Nil(t, err)
}

func TestConfigureHelp(t *testing.T) {
    ConfigureHelp("configure")
    ConfigureHelp("auto-complete")
    ConfigureHelp("test")
    assert.True(t, true)
}

func TestOperationHelp(t *testing.T) {
    OperationHelp(InitOperation)
    OperationHelp(SetOperation)
    OperationHelp(ShowOperation)
    OperationHelp(ListOperation)
    OperationHelp(DeleteOperation)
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
        profile, isProfileExist := configuration.getProfile(profileName)
        assert.Equal(t, NullString, profile.ProfileName)
        assert.False(t, isProfileExist)
    }
    SetConfigure(paramMap)
    configuration, err = GetConfiguration()
    assert.Nil(t, err)
    profile, isProfileExist := configuration.getProfile(profileName)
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
    configuration := Configuration{Crypter: util.GenerateCryptKey()}
    profile.SetConfiguration(&configuration)
    err := profile.SetEncryptAkAndSk("TESTACCESSKEYIDXXX01", "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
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
    result := IsAkSkEmpty(ak, NullString)
    assert.True(t, result)
    result = IsAkSkEmpty(NullString, sk)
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
    result = IsKeyEmpty(paramMap, Output)
    assert.True(t, result)

}

func TestGetMode(t *testing.T) {
    var isTokenEmpty bool
    result := getMode(isTokenEmpty)
    assert.Equal(t, "token", result)
    isTokenEmpty = true
    result = getMode(isTokenEmpty)
    assert.Equal(t, "AKSK", result)
}

func TestNoAssignModeCheck(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap[ProfileField] = "test"
    paramMap[Region] = "cn-north-7"
    paramMap[SystemProjectId] = "4ff018cxxxxxxf5fbaed94936df31948"
    profile := CreateProfile("test")
    profile.AuthMode = NullString
    err := noAssignModeCheck(paramMap, &profile)
    assert.NotNil(t, err)

    paramMap[AccessKey] = "H9NNFDXXXXXX3SG65MXW"
    paramMap[SecretKey] = "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"
    err = noAssignModeCheck(paramMap, &profile)
    assert.Nil(t, err)
    assert.Equal(t, "AKSK", paramMap[Mode])
    delete(paramMap, Mode)
    paramMap[XAuthToken] = "H9NNFDXXXXXX3SG65MXW"
    err = noAssignModeCheck(paramMap, &profile)
    assert.Nil(t, err)
    assert.Equal(t, "token", paramMap[Mode])

}

func TestCheckInputParam(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap[ProfileField] = "test"
    paramMap[Region] = "cn-north-7"
    paramMap[SystemProjectId] = "4ff018cxxxxxxf5fbaed94936df31948"
    profile := CreateProfile("test")
    profile.AuthMode = NullString
    err := checkInputParam(paramMap, &profile)
    assert.NotNil(t, err)

    paramMap[AccessKey] = "H9NNFDXXXXXX3SG65MXW"
    paramMap[SecretKey] = "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"
    err = checkInputParam(paramMap, &profile)
    assert.Nil(t, err)
    paramMap[XAuthToken] = "H9NNFDXXXXXX3SG65MXW"
    err = checkInputParam(paramMap, &profile)
    assert.NotNil(t, err)
}

func TestIsInputKeyEmpty(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap[ProfileField] = "test"
    paramMap[Region] = "cn-north-7"
    paramMap[SystemProjectId] = "4ff018cxxxxxxf5fbaed94936df31948"
    _, flag := IsInputKeyEmpty(paramMap, []string{AccessKey, SecretKey})
    assert.True(t, flag)
    paramMap[AccessKey] = "H9NNFDXXXXXX3SG65MXW"
    paramMap[SecretKey] = "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"
    _, flag = IsInputKeyEmpty(paramMap, []string{AccessKey, SecretKey})
    assert.False(t, flag)
}

func TestHasModifiedParam(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap["test"] = "test"
    flag := hasModifiedParam(paramMap)
    assert.False(t, flag)
    paramMap[Region] = "cn-north-7"
    flag = hasModifiedParam(paramMap)
    assert.True(t, flag)
}

func TestSetDefaultValue(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap["test"] = "test"
    setDefaultValue(paramMap)
    assert.Equal(t, JsonFormat, paramMap[Output])
}

func TestSetLanguage(t *testing.T) {
    conf := CreateConfiguration("test01")
    err := saveConfiguration(conf)
    assert.Nil(t, err)
    SetLanguage()
    deleteConfiguration()
    assert.True(t, true)
}

func TestSetValue(t *testing.T) {
    profile := CreateProfile("default")
    profile.SetConfiguration(&Configuration{Crypter: util.GenerateCryptKey()})
    paramMap := map[string]string{
        AccessKey:       "TESTACCESSKEYIDNUM01",
        SecretKey:       "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        Region:          "cn-north-7",
        Output:          JsonFormat,
        SystemProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
        DomainId:        "domainIdxxxxxxxxxxxxxxxxxxxxx001",
    }
    _ = setValue(paramMap, &profile)
    assert.NotNil(t, profile.AccessKeyId, profile.SecretAccessKey)
    assert.Equal(t, "cn-north-7", profile.Region)
    assert.True(t, meta.AuthMode("AKSK") == profile.AuthMode)
    assert.Equal(t, JsonFormat, profile.OutputFormat)
    assert.Equal(t, "projectIdxxxxxxxxxxxxxxxxxxxx001", profile.ProjectId)
    assert.Equal(t, "domainIdxxxxxxxxxxxxxxxxxxxxx001", profile.DomainId)
    profile = Profile{
        AuthMode:     meta.XAuthToken,
        OutputFormat: RawFormat,
    }
    profile.SetConfiguration(&Configuration{Crypter: util.GenerateCryptKey()})
    paramMap = map[string]string{
        XAuthToken: "abc",
    }
    _ = setValue(paramMap, &profile)
    assert.NotNil(t, profile.XAuthToken)
}

func TestCheckRegExp(t *testing.T) {
    testValue := "1234"
    ok := checkRegExp(SystemProjectId, testValue)
    assert.False(t, ok)
    ok = checkRegExp(SystemProjectId, "projectIdxxxxxxxxxxxxxxxxxxxx001")
    assert.True(t, ok)
    ok = checkRegExp(AccessKey, testValue)
    assert.False(t, ok)
    ok = checkRegExp(SecretKey, "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
    assert.True(t, ok)
    ok = checkRegExp(SecretKey, testValue)
    assert.False(t, ok)
    ok = checkRegExp(Region, "cn-north-7")
    assert.True(t, ok)
    ok = checkRegExp(Region, testValue)
    assert.False(t, ok)
    ok = checkRegExp(DomainId, "domainIdxxxxxxxxxxxxxxxxxxxxx001")
    assert.True(t, ok)
    ok = checkRegExp(DomainId, testValue)
    assert.False(t, ok)
}

func TestCheckInputModeAndKey(t *testing.T) {
    paramMap := map[string]string{
        SecretKey: "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01",
    }
    err := checkInputModeAndKey(paramMap)
    assert.NotNil(t, err)
    paramMap[AccessKey] = "TESTACCESSKEYIDXXX01"
    err = checkInputModeAndKey(paramMap)
    assert.Nil(t, err)
    paramMap[Mode] = "token"
    err = checkInputModeAndKey(paramMap)
    assert.NotNil(t, err)
    paramMap = map[string]string{
        XAuthToken: "TESTACCESSKEYIDXXX01",
        Mode:       "AKSK",
    }
    err = checkInputModeAndKey(paramMap)
    assert.NotNil(t, err)
}

func TestSetOldProfileValue(t *testing.T) {
    profile := Profile{
        ProfileName:  "test",
        AuthMode:     meta.AkSk,
        OutputFormat: RawFormat,
    }
    paramMap := map[string]string{
        "aaa": "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01",
    }
    err := setOldProfileValue(paramMap, &profile)
    assert.NotNil(t, err)
    paramMap = map[string]string{
        DomainId:        "domainIdxxxxxxxxxxxxxxxxxxxxx001",
        SystemProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
    }
    err = setOldProfileValue(paramMap, &profile)
    assert.Nil(t, err)
    profile = Profile{
        ProfileName:  "test",
        AuthMode:     meta.XAuthToken,
        OutputFormat: RawFormat,
    }
    err = setOldProfileValue(paramMap, &profile)
    assert.NotNil(t, err)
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

func TestShow(t *testing.T) {
    meta.SetDefaultPath()
    params := map[string]string{
        AccessKey: "TESTACCESSKEYIDXXX01",
        SecretKey: "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01",
    }
    Show(params)
    assert.True(t, true)
}

func TestList(t *testing.T) {
    meta.SetDefaultPath()
    params := map[string]string{
        DomainId:        "domainIdxxxxxxxxxxxxxxxxxxxxx001",
        SystemProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
    }
    List(params)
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
