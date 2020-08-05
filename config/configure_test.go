package config

import (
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
        Language:       LANG_CN,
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
    p, bool := configuration.getProfile(profileName)
    assert.True(t, bool)
    assert.Equal(t, defaultProfile, p)

    p, bool = configuration.getProfile("test")
    assert.False(t, bool)
    assert.Equal(t, p, Profile{config: configuration})
}

func getProfileAndParamMap(profileName string, accessKey string, secretKey string) (Profile, map[string]string) {
    paramMap := make(map[string]string)
    paramMap["profile"] = profileName
    paramMap["access-key"] = accessKey
    paramMap["secret-key"] = secretKey

    p := Profile{
        ProfileName:     profileName,
        AuthMode:        "AKSK",
        AccessKeyId:     accessKey,
        SecretAccessKey: secretKey,
        OutputFormat:    "json",
    }

    return p, paramMap
}

func getProfileWithParam(profileName string, accessKey string, secretKey string) (Profile, map[string]string) {
    defaultProfile, paramMap := getProfileAndParamMap(profileName, accessKey, secretKey)

    return defaultProfile, paramMap
}

func getConfigurationWithProfile(profileName string, p Profile) Configuration {
    return Configuration{
        Language:       LANG_CN,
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

    pf, bool := config.getProfile(profileName)
    assert.True(t, bool)
    pf.SetConfiguration(nil)
    assert.Equal(t, p, pf)

    deleteConfiguration()
}

func TestSet(t *testing.T) {
    if checkCloudShell() {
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
        Language:       LANG_CN,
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
    deleteMap[PROFILE] = profileName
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
        Language:       LANG_CN,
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
}

func TestPrintVersion(t *testing.T) {
    inputCommandStr := []string{"hcloud", " version"}
    ShowVersion(inputCommandStr)
}

func TestCheckCloudShell(t *testing.T) {
    isCloudShell := checkCloudShell()
    cloudShell := os.Getenv(cloudShell)
    if cloudShell == "true" {
        assert.Equal(t, true, isCloudShell)
    } else {
        assert.Equal(t, false, isCloudShell)
    }

}

func TestGetCurrentProfile(t *testing.T) {
    p := GetCurrentProfile()
    assert.NotNil(t, p)
}

func TestCheckOldAksk(t *testing.T) {
    conf := CreateConfiguration("fefault")
    profile := CreateProfile("default")
    profile.config = &conf
    err := profile.SetEncryptAkAndSk("TESTACCESSKEYIDNUM01", "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01")
    assert.Nil(t, err)
    paramMap := map[string]string{
        "access-key": "TESTACCESSKEYIDNUM01",
        "secret-key": "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
    }
    err = checkOldAksk(paramMap, &profile)
    assert.Nil(t, err)

    paramMap = map[string]string{
        "access-key": "TESTACCESSKEYIDNUM02",
        "secret-key": "TESTsecretKEYIDNUM02TESTsecretKEYIDNUM02",
    }
    err = checkOldAksk(paramMap, &profile)
    assert.Equal(t, io.EOF, err)
}

func TestGetConfigureParamUsage(t *testing.T) {
    params := []string{PROFILE, ACCESS_KEY, SECRET_KEY, PROJECT_ID, REGION, OUTPUT, MODE, SECURITY_TOKEN, X_AUTH_TOKEN}
    expect := []string{"profile name", "access key", "secrete key", "project id", "region id", "output format", "authentication mode", SECURITY_TOKEN, X_AUTH_TOKEN}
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
    paramMap["profile"] = "test"
    err = CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)

    operation = "delete"
    err = CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)

    paramMap["region"] = "xxx"
    err = CheckConfigureParam(paramMap, operation)
    assert.NotNil(t, err)

    operation = "list"
    paramMap["output-rows"] = "profiles"
    delete(paramMap, "region")
    delete(paramMap, "profile")
    err = CheckConfigureParam(paramMap, operation)
    assert.Nil(t, err)
}

func TestGetAndPrintDefaultValue(t *testing.T) {
    output := "raw"
    region := "cn-south-1"
    configuration := Configuration{Crypter: util.GenerateCryptKey()}
    p := Profile{OutputFormat: output, Region: region, config: &configuration}
    err := p.SetEncryptAkAndSk("TESTACCESSKEYIDNUM01", "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01")
    assert.Nil(t, err)
    err = p.SetProjectId("projectIdxxxxxxxxxxxxxxxxxxxx001")
    assert.Nil(t, err)
    params := []string{ACCESS_KEY, SECRET_KEY, PROJECT_ID, REGION, OUTPUT, "test"}
    expect := []string{"TESTACCESSKEYIDNUM01", "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", "projectIdxxxxxxxxxxxxxxxxxxxx001", region, output, ""}

    for index := 0; index < len(params); index++ {
        result := getAndPrintDefaultValue(p, params[index])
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
    paramMap["mode"] = "AKSK"
    paramMap["access-key"] = "TESTACCESSKEYIDNUM01"
    paramMap["secret-key"] = "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"
    paramMap["X-Auth-Token"] = "1"
    err := modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    delete(paramMap, "X-Auth-Token")
    err = modeAndKeyCheck(paramMap)
    assert.Nil(t, err)
    delete(paramMap, "secret-key")
    err = modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    paramMap["secret-key"] = "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"
    delete(paramMap, "access-key")
    err = modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    paramMap["mode"] = "token"
    paramMap["access-key"] = "1"
    paramMap["secret-key"] = "1"
    paramMap["X-Auth-Token"] = "1"
    err = modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    delete(paramMap, "X-Auth-Token")
    err = modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    paramMap["X-Auth-Token"] = "1"
    delete(paramMap, "secret-key")
    err = modeAndKeyCheck(paramMap)
    assert.NotNil(t, err)
    delete(paramMap, "access-key")
    err = modeAndKeyCheck(paramMap)
    assert.Nil(t, err)
}

func TestConfigureHelp(t *testing.T) {
    ConfigureHelp("configure")
    ConfigureHelp("auto-complete")
    ConfigureHelp("test")
}

func TestSetConfigure(t *testing.T) {
    meta.SetDefaultPath()
    profileName := "testdnc6b2pQvjomf"
    configuration, err := GetConfiguration()
    paramMap := make(map[string]string)
    paramMap["profile"] = profileName
    paramMap["mode"] = "AKSK"
    paramMap["access-key"] = "H9NNFDXXXXXX3SG65MXW"
    paramMap["secret-key"] = "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58"
    paramMap["region"] = "cn-north-7"
    paramMap["project-id"] = "4ff018cxxxxxxf5fbaed94936df31948"
    var currentProfile string
    if err == nil {
        currentProfile = configuration.CurrentProfile
        configuration.deleteProfile(profileName)
        profile, isProfileExist := configuration.getProfile(profileName)
        assert.Equal(t, "", profile.ProfileName)
        assert.Equal(t, false, isProfileExist)
    }
    SetConfigure(paramMap)
    configuration, err = GetConfiguration()
    assert.Nil(t, err)
    profile, isProfileExist := configuration.getProfile(profileName)
    assert.Equal(t, profileName, profile.ProfileName)
    assert.Equal(t, true, isProfileExist)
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

func TestGetAndPrintAccessKey(t *testing.T) {
    profile := CreateProfile("default")
    configuration := Configuration{Crypter: util.GenerateCryptKey()}
    profile.SetConfiguration(&configuration)
    err := profile.SetEncryptAkAndSk("TESTACCESSKEYIDXXX01", "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
    assert.Nil(t, err)
    accessKey := getAndPrintAccessKey(profile)
    assert.Equal(t, "TESTACCESSKEYIDXXX01", accessKey)
}

func TestGetInitParam(t *testing.T) {
    profile := CreateProfile("default")
    configuration := Configuration{Crypter: util.GenerateCryptKey()}
    profile.SetConfiguration(&configuration)
    err := profile.SetEncryptAkAndSk("TESTACCESSKEYIDXXX01", "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
    assert.Nil(t, err)
    paramMap := make(map[string]string)
    assert.Error(t, io.EOF, getInitParam(profile, paramMap, "access-key"))
}

func TestIsPathExist(t *testing.T) {
    path := meta.GetRootPath() + cipherRoot
    assert.Equal(t, true, IsPathExist(path))
}

func TestSetLanguage(t *testing.T) {
    conf := CreateConfiguration("test01")
    err := saveConfiguration(conf)
    assert.Nil(t, err)
    assert.Nil(t, SetLanguage())
    deleteConfiguration()
}

func TestSetValue(t *testing.T) {
    profile := CreateProfile("default")
    profile.SetConfiguration(&Configuration{Crypter: util.GenerateCryptKey()})
    paramMap := map[string]string{
        "access-key": "TESTACCESSKEYIDNUM01",
        "secret-key": "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        "region":     "cn-north-7",
        "output":     "json",
        "project-id": "projectIdxxxxxxxxxxxxxxxxxxxx001",
        "domain-id":  "domainIdxxxxxxxxxxxxxxxxxxxxx001",
    }
    _ = setValue(paramMap, &profile)
    assert.NotNil(t, profile.AccessKeyId, profile.SecretAccessKey)
    assert.Equal(t, "cn-north-7", profile.Region)
    assert.Equal(t, true, meta.AuthMode("AKSK") == profile.AuthMode)
    assert.Equal(t, "json", profile.OutputFormat)
    assert.Equal(t, "projectIdxxxxxxxxxxxxxxxxxxxx001", profile.ProjectId)
    assert.Equal(t, "domainIdxxxxxxxxxxxxxxxxxxxxx001", profile.DomainId)
    profile = Profile{
        AuthMode:     meta.XAuthToken,
        OutputFormat: "raw",
    }
    profile.SetConfiguration(&Configuration{Crypter: util.GenerateCryptKey()})
    paramMap = map[string]string{
        "X-Auth-Token": "abc",
    }
    _ = setValue(paramMap, &profile)
    assert.NotNil(t, profile.XAuthToken)
}

func TestGetAndPrintDomainId(t *testing.T) {
    profile := CreateProfile("default")
    domainId := getAndPrintDomainId(profile)
    assert.Equal(t, NullString, domainId)
}

func TestCheckRegExp(t *testing.T) {
    testValue := "1234"
    ok := checkRegExp(PROJECT_ID, testValue)
    assert.True(t, !ok)
    ok = checkRegExp(PROJECT_ID, "projectIdxxxxxxxxxxxxxxxxxxxx001")
    assert.True(t, ok)
    ok = checkRegExp(ACCESS_KEY, testValue)
    assert.True(t, !ok)
    ok = checkRegExp(SECRET_KEY, "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01")
    assert.True(t, ok)
    ok = checkRegExp(SECRET_KEY, testValue)
    assert.True(t, !ok)
    ok = checkRegExp(REGION, "cn-north-7")
    assert.True(t, ok)
    ok = checkRegExp(REGION, testValue)
    assert.True(t, !ok)
    ok = checkRegExp(DOMAIN_ID, "domainIdxxxxxxxxxxxxxxxxxxxxx001")
    assert.True(t, ok)
    ok = checkRegExp(DOMAIN_ID, testValue)
    assert.True(t, !ok)
}
