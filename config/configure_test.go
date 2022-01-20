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
    "path/filepath"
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
    tempInnerRequestFlag := util.InnerFlag
    util.InnerFlag = true
    profileName := "default"
    defaultProfile := Profile{ProfileName: profileName}
    configuration := &Configuration{CurrentProfile: profileName, Profiles: []Profile{defaultProfile}}
    defaultProfile.config = configuration
    p, isExist := configuration.GetProfile(profileName)
    assert.True(t, isExist)
    assert.Equal(t, defaultProfile, p)

    p, isExist = configuration.GetProfile("test")
    assert.False(t, isExist)
    assert.Equal(t, Profile{ProfileName: "test", SkipSecureVerify: TrueStr, config: configuration}, p)
    util.InnerFlag = tempInnerRequestFlag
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
        SkipSecureVerify: TrueStr,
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
    assert.Nil(t, meta.SetDefaultPath())
    util.InnerFlag = strings.EqualFold(meta.EnvType, meta.BetaEnvironment)
    if util.CliLog == nil {
        util.CliLog = logrus.New()
    }
    util.SetCliLoggerFormat("configure", InitOperation)
    profileName := "default"
    accessKey := "TESTACCESSKEYIDXXX01"
    p, paramMap := getProfileAndParamMapForTest(profileName, []byte(accessKey), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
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
    cryptData, _ := util.AesEncrypt([]byte(p.AccessKeyId), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    p.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(p.SecretAccessKey), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    p.SecretAccessKey = util.Base64Encode(cryptData)
    p.SkipSecureVerify = TrueStr
    configuration.modifyProfile(p)
    assert.Equal(t, configuration, config)

    pf, isExist := config.GetProfile(profileName)
    assert.True(t, isExist)
    pf.SetConfiguration(nil)
    assert.Equal(t, p, pf)
    util.RemovePath(configPath)
}

func TestDelete(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    profileName := "default"
    accessKey := "TESTACCESSKEYIDXXX01"
    defaultProfile, paramMap := getProfileAndParamMapForTest(profileName, []byte(accessKey), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
    defaultProfile.Region = "cn-north-1"

    // 创建只有一个default profile的configuration，然后删除default profile,再判断configuration是否删除
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    deleteMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: profileName, HasParsed: true}}
    Delete(deleteMap)
    config, err := GetConfiguration()
    assert.NotNilf(t, err, "error message %s", err)
    assert.Equal(t, config, Configuration{})

    // 创建一个包含default profile的configuration, 然后新增一个test profile, 删除default profile，判断configuration是否存在test profile,并且CurrentProfile修改为test
    isSetErr, err = Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    testProfile, paramMap := getProfileAndParamMapForTest("test", []byte(accessKey), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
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
    cryptData, _ := util.AesEncrypt([]byte(testProfile.AccessKeyId), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    testProfile.AccessKeyId = util.Base64Encode(cryptData)
    cryptData, _ = util.AesEncrypt([]byte(testProfile.SecretAccessKey), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
    testProfile.SecretAccessKey = util.Base64Encode(cryptData)
    testProfile.ConnectTimeout = 5
    testProfile.ReadTimeout = 10
    testProfile.SkipSecureVerify = TrueStr
    configuration.modifyProfile(testProfile)

    assert.Equal(t, config, configuration)

    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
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
    util.RemovePath(configPath)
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
    err = profile.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
    assert.Nil(t, err)
    paramMap := meta.UserParams{}
    assert.Error(t, io.EOF, getInitParam(paramMap, AccessKey))
}

func TestList(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    newConfigure, err := CreateConfiguration()
    assert.Nil(t, err)
    paramMap := meta.UserParams{
        ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
        Region:       &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
        AccessKey:    &meta.UserParamValue{Value: "H9NNFDXXXXXX3SG65MXW", HasParsed: true},
        SecretKey:    &meta.UserParamValue{Value: "Mls73EP8rXXXXXXHbe4KQbAVPowqFVCDFpTZOe58", HasParsed: true},
    }
    profile := Profile{config: &newConfigure, AuthMode: meta.AkSk}
    err = setProfileValue(paramMap, &profile)
    assert.Nil(t, err)
    newConfigure.modifyProfile(profile)
    listParam := meta.UserParams{}
    err = saveConfiguration(newConfigure)
    assert.Nil(t, err)
    List(listParam)
    assert.True(t, true)
}

func TestShow(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    params := meta.UserParams{
        ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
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

func TestGetOutPutParamsFromMap(t *testing.T) {
    paramMap := meta.UserParams{
        OutputCols:        &meta.UserParamValue{Value: "aa", HasParsed: true},
        OutputRowsWithCli: &meta.UserParamValue{Value: "bb", HasParsed: true},
        OutputRows:        &meta.UserParamValue{Value: "bbb", HasParsed: true},
        OutputNum:         &meta.UserParamValue{Value: "false", HasParsed: true},
        "aa":              &meta.UserParamValue{Value: "false", HasParsed: true},
        JsonFilter:        &meta.UserParamValue{Value: "what", HasParsed: true},
        JsonFilterWithCli: &meta.UserParamValue{Value: "test", HasParsed: true},
    }
    outputInfo := BuildInitOutputInfo()
    targetValue := GetOutPutParamsFromMap(outputInfo, paramMap)
    assert.Equal(t, "bb", targetValue[OutputRows])
    assert.Equal(t, "aa", targetValue[OutputCols])
    assert.Equal(t, "false", targetValue[OutputNum])
    assert.Equal(t, "test", targetValue[JsonFilter])
    assert.Equal(t, OutputRowsWithCli, outputInfo.TableRowsKey)
    assert.Equal(t, OutputCols, outputInfo.TableColsKey)
    assert.Equal(t, JsonFilterWithCli, outputInfo.JsonFilterKey)
}

func TestReadConfigureFile(t *testing.T) {
    var configuration Configuration
    assert.Nil(t, meta.SetDefaultPath())
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
    err := readConfigureFile(configPath, &configuration)
    assert.NotNil(t, err)
    configuration, err = CreateConfiguration()
    if err == nil {
        err = saveConfiguration(configuration)
        if err == nil {
            err = readConfigureFile(configPath, &configuration)
            assert.Nil(t, err)
            util.RemovePath(configPath)
        }
    }
}

func TestGetColAndRowValues(t *testing.T) {
    tableParam := map[string]string{
        OutputRows: "vpcs[0:2",
    }
    cols, rows := GetColAndRowValues(tableParam)
    assert.Len(t, cols, 1)
    assert.Equal(t, "vpcs[0:2", rows)

    tableParam[OutputRows] = "vpcs[0].routes"
    tableParam[OutputCols] = "destination,nexthop"
    cols, rows = GetColAndRowValues(tableParam)
    assert.Len(t, cols, 3)
    assert.Equal(t, "vpcs[0].routes", rows)

    tableParam[OutputRows] = ""
    tableParam[OutputCols] = "name,mode,projectId"
    cols, rows = GetColAndRowValues(tableParam)
    assert.Len(t, cols, 4)
    assert.Equal(t, util.NullString, rows)

    tableParam[OutputNum] = "false"
    cols, _ = GetColAndRowValues(tableParam)
    assert.Len(t, cols, 3)
}

func TestPrintResultAccordingToFormat(t *testing.T) {
    write.Reset()
    inputMap := meta.UserParams{
        JsonFilterWithCli: &meta.UserParamValue{Value: "mode", HasParsed: true},
        JsonFilter:        &meta.UserParamValue{Value: "aa.cc", HasParsed: true},
        OutputCols:        &meta.UserParamValue{Value: "accessKeyId", HasParsed: true},
        OutputNum:         &meta.UserParamValue{Value: "false", HasParsed: true},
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
    inputMap = meta.UserParams{
        JsonFilterWithCli: &meta.UserParamValue{Value: "mode", HasParsed: true},
        JsonFilter:        &meta.UserParamValue{Value: "aa.cc", HasParsed: true},
    }
    printResultByOutPutParams(inputMap, jsonStr, write)
    assert.Equal(t, "\"modeTest\"\n", write.String())
}

func TestJMESPathAndPrintln(t *testing.T) {
    write.Reset()
    outputInfo := BuildInitOutputInfo()
    outputInfo.FilterExpression = "cliJsonFilter"
    inputStr := `{"cli-json-filter":"mode","json-filter":"aa.cc","outputCols":"accessKeyId","output-num":"false"}`
    JMESPathAndPrintln([]byte(inputStr), outputInfo, write)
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
    JMESPathAndPrintln([]byte(inputStr), outputInfo, write)
    assert.Equal(t, "\"accessKeyId\"\n", write.String())

    write.Reset()
    outputInfo.FilterExpression = util.NullString
    JMESPathAndPrintln([]byte(inputStr), outputInfo, write)
    assert.Equal(t, except, write.String())

    write.Reset()
    outputInfo.FilterExpression = JsonFilterWithCli
    JMESPathAndPrintln([]byte(inputStr), outputInfo, write)
    assert.Equal(t, "\"mode\"\n", write.String())
}

func TestBuildTableParamAndOutput(t *testing.T) {
    outputInfo := &util.OutputInfo{OutputFormat: util.TableFormat, TableRowsKey: OutputRows, TableColsKey: OutputCols}
    outputValues := map[string]string{
        OutputNum:  "true",
        OutputCols: "interface",
        OutputRows: "response_body.token.catalog[0].endpoints[0]",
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
    buildTableParamAndOutput(outputInfo, outputValues, bodyStr)
    assert.True(t, true)
}

func TestSourceProfileValid(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    isSetErr, err := Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, isSetErr)
    params := meta.UserParams{ProfileFieldWithCli: &meta.UserParamValue{Value: "test", HasParsed: true}}
    _, err = SourceProfileValid(params, "test")
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_ITSELF_ERROR)))

    _, err = SourceProfileValid(params, "testA")
    assert.NotNil(t, err)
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
    isSetErr, err = Set(sourceProfileMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, isSetErr)
    _, err = SourceProfileValid(params, "testA")
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AGENCY_MODE_ERROR, "testA")))
    delete(sourceProfileMap, AgencyDomainId)
    delete(sourceProfileMap, AgencyName)
    delete(sourceProfileMap, SourceProfile)
    sourceProfileMap[ModeWithCli] = &meta.UserParamValue{Value: string(meta.EcsAgency), HasParsed: true}
    isSetErr, err = Set(sourceProfileMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, isSetErr)
    _, err = SourceProfileValid(params, "testA")
    assert.Nil(t, err)
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
}

func TestClearAllConfigure(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    rootPath := filepath.Join(meta.GetRootPath(), cipherRoot)
    for _, path := range []string{cipherPath, configPath, rootPath} {
        err := os.RemoveAll(path)
        assert.Nil(t, err)
        if err != nil {
            return
        }
    }
    clearAllConfigure(meta.UserParams{})
    for _, path := range []string{cipherPath, configPath, rootPath} {
        _, err := os.Stat(path)
        assert.NotNil(t, err)
        if err != nil {
            assert.True(t, os.IsNotExist(err))
        }
    }
}

func TestAllParamForAgencyExist(t *testing.T) {
    inputParams := meta.UserParams{
        AgencyDomainId: &meta.UserParamValue{Value: "test", HasParsed: true},
    }
    err := AllParamForAgencyExist(inputParams)
    assert.NotNil(t, err)
    assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName))

    inputParams[SourceProfile] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = AllParamForAgencyExist(inputParams)
    assert.NotNil(t, err)
    assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName+util.Comma+SourceProfile))

    inputParams[AgencyName] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = AllParamForAgencyExist(inputParams)
    assert.Nil(t, err)
}

func TestInjectTwoMessageForExistError(t *testing.T) {
    err := InjectTwoMessageForExistError(string(util.OpenApiError)+"sss", util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test")
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test", "sss")))

    err = InjectTwoMessageForExistError("sss", util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test")
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, "test", "sss")))
}
