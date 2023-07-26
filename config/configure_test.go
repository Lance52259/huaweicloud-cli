// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package config

import (
	"bytes"
	"errors"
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
	meta.CipherFilePath = "cipher.json"
	meta.ConfigPath = "config.json"
	meta.RootFolderPath = "root"
	util.CliLog = logrus.New()
	_ = m.Run()
}

func TestGetOfflineByRegion(t *testing.T) {
	util.Station = "g42"
	assert.Equal(t, util.FalseStr, GetOfflineByRegion())
	util.Station = "cae"
	assert.Equal(t, util.FalseStr, GetOfflineByRegion())
	util.Station = "fe"
	assert.Equal(t, util.FalseStr, GetOfflineByRegion())
	util.Station = "europe"
	assert.Equal(t, util.FalseStr, GetOfflineByRegion())
	util.Station = "intl"
	assert.Equal(t, util.TrueStr, GetOfflineByRegion())
	err := os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.FalseStr, GetOfflineByRegion())
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.Station = "ecloud"
	assert.Equal(t, util.FalseStr, GetOfflineByRegion())
	util.Station = "cn"
	assert.Equal(t, util.FalseStr, GetOfflineByRegion())
}

func createAndSaveConfigureForTest(paramMap meta.InputParams) error {
	c, err := createConfigurationForTest(paramMap)
	if err != nil {
		return err
	}
	return saveConfiguration(c)
}

func TestGetConfiguration(t *testing.T) {
	util.RemovePath(meta.ConfigPath)
	c, err := GetConfiguration()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Equal(t, &configuration{}, c)
	newC, err := CreateConfiguration()
	if err != nil {
		return
	}
	newC.Warning = util.NullString
	paramMap := meta.InputParams{Region: &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true}, SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}
	err = ModifyAndSaveConfiguration(newC, "test", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.Station = "test"
	c, err = GetConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test", c.CurrentProfile)
	util.Station = "cn"
	util.RemovePath(meta.CipherFilePath, meta.ConfigPath, meta.RootFolderPath)
}

func TestGetAgreePrivacyByEnv(t *testing.T) {
	err := os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	assert.Equal(t, util.TrueStr, GetAgreePrivacyByEnv())

	err = os.Setenv("STACK", "test")
	assert.Nil(t, err)
	assert.Equal(t, util.FalseStr, GetAgreePrivacyByEnv())

	err = os.Setenv("STACK", "hcloud-toolkit")
	assert.Nil(t, err)
	assert.Equal(t, util.TrueStr, GetAgreePrivacyByEnv())

	err = os.Unsetenv("STACK")
	assert.Nil(t, err)
	assert.Equal(t, util.FalseStr, GetAgreePrivacyByEnv())
}

func TestConfiguration_getProfile(t *testing.T) {
	defaultProfile := Profile{ProfileName: DefaultProfile}
	configuration := &configuration{CurrentProfile: DefaultProfile, Profiles: []Profile{defaultProfile}}
	defaultProfile.config = configuration
	p, isExist := configuration.GetProfile(DefaultProfile)
	assert.True(t, isExist)
	assert.Equal(t, defaultProfile, p)
	p, isExist = configuration.GetProfile("test")
	assert.False(t, isExist)
	assert.Equal(t, Profile{ProfileName: "test", SkipSecureVerify: util.TrueStr, config: configuration}, p)
}

func TestNormalInit(t *testing.T) {
	util.SetCliLoggerFormat("configure", InitOperation)
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: DefaultProfile, HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "testSecretAccessKeyValueOfNormalLength01", HasParsed: true}}
	newC, p, err := getConfigurationAndOriginProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	isPathExist := util.IsPathExist(meta.CipherFilePath, meta.ConfigPath, meta.RootFolderPath)
	if isPathExist {
		util.RemovePath(meta.CipherFilePath, meta.ConfigPath, meta.RootFolderPath)
	}
	// 初始化一个含有default profile的configuration
	NormalInit(paramMap)
	defer util.RemovePath(meta.ConfigPath, meta.RootFolderPath, meta.CipherFilePath)

	c, err := GetConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	newC.CryptKey = c.CryptKey
	newC.Crypter = c.Crypter
	newC.Nonce = c.Nonce
	cryptData, _ := util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte(p.AccessKeyId), []byte(c.Crypter), []byte(c.Nonce))
	p.AccessKeyId = base64Encode(cryptData)
	cryptData, _ = util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte(p.SecretAccessKey), []byte(c.Crypter), []byte(c.Nonce))
	p.SecretAccessKey = base64Encode(cryptData)
	p.SkipSecureVerify = util.TrueStr
	newC.modifyProfile(p)
	assert.Equal(t, newC, c)

	pf, got := c.GetProfile(DefaultProfile)
	assert.True(t, got)
	pf.SetConfiguration(nil)
	assert.Equal(t, p, pf)
}

func TestDeleteConfigure_OneProfile(t *testing.T) {
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: DefaultProfile, HasParsed: true},
		XAuthTokenWithCli: &meta.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err := SetProfileContent(conf, paramMap)
	assert.Nil(t, err)
	conf.GetErr = util.UseTagError("test")
	deleteMap := meta.InputParams{}
	DeleteConfigure(conf, deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	conf.GetErr = nil
	DeleteConfigure(conf, deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	deleteMap = meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true}}
	DeleteConfigure(conf, deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))

	deleteMap[ProfileField].Value = DefaultProfile
	temp := util.IsMutual
	util.IsMutual = false
	err = os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	DeleteConfigure(conf, deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	util.IsMutual = temp
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)

	deleteMap[CustomKey] = &meta.InputParam{Value: "test", HasParsed: true}
	DeleteConfigure(conf, deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))

	delete(deleteMap, CustomKey)
	DeleteConfigure(conf, deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	assert.Empty(t, conf.Configuration.CurrentProfile, conf.Configuration.Profiles)
}

func TestDeleteConfigure_MultipleProfiles(t *testing.T) {
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: DefaultProfile, HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "testSecretAccessKeyValueOfNormalLength01", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err := SetProfileContent(conf, paramMap)
	assert.Nil(t, err)
	paramMap[ProfileField].Value = "test"
	err = SetProfileContent(conf, paramMap)
	assert.Nil(t, err)
	_, testProfile, err := getConfigurationAndOriginProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	deleteMap := meta.InputParams{ProfileField: &meta.InputParam{Value: DefaultProfile, HasParsed: true}}
	DeleteConfigure(conf, deleteMap)
	c, err := GetConfiguration()
	assert.Nil(t, err)
	cryptData, _ := util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte(testProfile.AccessKeyId), []byte(c.Crypter), []byte(c.Nonce))
	testProfile.AccessKeyId = base64Encode(cryptData)
	cryptData, _ = util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte(testProfile.SecretAccessKey), []byte(c.Crypter), []byte(c.Nonce))
	testProfile.SecretAccessKey = base64Encode(cryptData)
	testProfile.ConnectTimeout = 5
	testProfile.ReadTimeout = 10
	testProfile.SkipSecureVerify = util.TrueStr
	if !assert.Len(t, c.Profiles, 1) {
		return
	}
	assert.Equal(t, c.Profiles[0], testProfile)
	util.RemovePath(meta.ConfigPath, meta.RootFolderPath, meta.CipherFilePath)
}

func TestGetProfile(t *testing.T) {
	conf := &Conf{}
	err := GetProfile(conf, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	err = GetProfile(conf, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		Region:    &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}
	c, err := createConfigurationForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{Configuration: c}
	err = GetProfile(conf, DefaultProfile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, DefaultProfile)))

	err = GetProfile(conf, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, "test", conf.CustomProfile.ProfileName)
	util.RemovePath(meta.ConfigPath, meta.RootFolderPath, meta.CipherFilePath)
}

func TestNoConfigExistError(t *testing.T) {
	message := util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)
	assert.True(t, NoConfigExistError(message))
	assert.False(t, NoConfigExistError("test"))
}

func TestNoProfileExistError(t *testing.T) {
	message := util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)
	assert.True(t, NoProfileExistError(message))
	assert.False(t, NoProfileExistError("test"))
}

func TestLoadCurrentProfile(t *testing.T) {
	conf := &Conf{}
	err := LoadCurrentProfile(conf)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err = LoadCurrentProfile(conf)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	newConfig, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.Configuration = newConfig
	conf.GetErr = nil
	err = LoadCurrentProfile(conf)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))

	newConfig.CurrentProfile = "test"
	newProfile := Profile{ProfileName: "test", XAuthToken: "1", AuthMode: meta.XAuthToken}
	newConfig.Profiles = append(newConfig.Profiles, newProfile)

	err = LoadCurrentProfile(conf)
	assert.Nil(t, err)

	conf.Configuration.CurrentProfile = "testerr"
	err = LoadCurrentProfile(conf)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, "testerr", util.CliShortName)))
}

func TestConfiguration_GetProfileIndex(t *testing.T) {
	defaultProfile := Profile{ProfileName: DefaultProfile}
	configuration := &configuration{CurrentProfile: DefaultProfile, Profiles: []Profile{defaultProfile}}
	defaultProfile.config = configuration
	idx := configuration.getProfileIndex(DefaultProfile)
	assert.Equal(t, 0, idx)

	idx = configuration.getProfileIndex("ztt")
	assert.Equal(t, -1, idx)
}

func TestAssignDefaultValue(t *testing.T) {
	c := &configuration{Profiles: []Profile{{}, {}}}
	saveFlag := c.assignDefaultValue()
	assert.True(t, saveFlag)
	assert.Equal(t, util.IntlDea, c.LocalDea)
	assert.Equal(t, util.FalseStr, c.AgreePrivacy)
	assert.Equal(t, util.FalseStr, c.Offline)
	assert.Equal(t, util.TrueStr, c.Warning)
	assert.Equal(t, DefaultReadTimeout, c.Profiles[0].ReadTimeout)
}

func TestGetInitParam(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	profile.SetConfiguration(c)
	err = profile.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	paramMap := meta.InputParams{}
	assert.Nil(t, getInitParam(paramMap, XAuthToken))
	util.EqualError(t, getInitParam(paramMap, AccessKey), fmt.Sprint(util.UseError, io.EOF.Error()))
	if util.IsWindows() {
		util.EqualError(t, getInitParam(paramMap, SecretKey), fmt.Sprint(util.UseError, "The handle is invalid."))
	} else {
		util.EqualError(t, getInitParam(paramMap, SecretKey), fmt.Sprint(util.UseError, "inappropriate ioctl for device"))
	}
}

func TestCheckInitParamValid(t *testing.T) {
	paramValue := []byte("test")
	err := checkInitParamValid(paramValue, Region, AKSKConfigureParamMessage[Region])
	assert.Nil(t, err)
	err = checkInitParamValid(paramValue, SecretKey, AKSKConfigureParamMessage[SecretKey])
	assert.Nil(t, err)
	paramValue = []byte(util.NullString)
	err = checkInitParamValid(paramValue, SecretKey, AKSKConfigureParamMessage[SecretKey])
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, "Secret Access Key")))
}

func TestReConfirmSk(t *testing.T) {
	skValue := []byte("test")
	assert.NotNil(t, reConfirmSk(skValue))
}

func TestCheckReConfirmValue(t *testing.T) {
	skValue := []byte("test")
	err := checkReConfirmValue(skValue, skValue)
	assert.Nil(t, err)
	err = checkReConfirmValue(skValue, []byte("test "))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_DIFFERENT_VALUE_IN_TWO_TIMES_ERROR)))
}

func TestCheckInitSk(t *testing.T) {
	skValue := []byte("test")
	err := checkInitSk(skValue, SecretKey, AKSKConfigureParamMessage[SecretKey])
	assert.NotNil(t, err)
	err = checkInitSk([]byte(util.NullString), SecretKey, AKSKConfigureParamMessage[SecretKey])
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, "Secret Access Key")))
}

func TestListConfigure_NotExist(t *testing.T) {
	listParam := meta.InputParams{}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	ListConfigure(conf, listParam, write)
	assert.Empty(t, write.String())
}

func TestListConfigure_Custom(t *testing.T) {
	c, err := createConfigurationAndAddCustomParamForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: c}
	listParam := meta.InputParams{CustomFlag: &meta.InputParam{Value: util.TrueStr, HasParsed: true}}
	ListConfigure(conf, listParam, write)
	except := "{\n  \"current\": \"testCustom\",\n  \"profiles\": [\n    {\n      \"name\": \"testCustom\",\n      \"custom\": {\n        \"aa\": {\n          \"value\": \"****\",\n          \"isEncrypted\": true\n        },\n        \"bb\": {\n          \"value\": \"testB\",\n          \"isEncrypted\": false\n        }\n      }\n    }\n  ]\n}\n"
	assert.Equal(t, except, write.String())
	write.Reset()
}

func TestListConfigure_Station(t *testing.T) {
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true}, Region: &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		XAuthTokenWithCli: &meta.InputParam{Value: "TestTK", HasParsed: true}, AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true}, SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}
	c, err := createConfigurationForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	tempStation := util.Station
	util.Station = "cn"
	ListConfigure(&Conf{Configuration: c}, meta.InputParams{}, write)
	except := "{\n  \"localDea\": \"intl\",\n  \"language\": \"" + util.GetOsLang() + "\",\n  \"offline\": \"false\",\n  \"agreePrivacy\": \"false\",\n  \"warning\": \"true\",\n  \"current\": \"test\",\n  \"profiles\": [\n    {\n      \"name\": \"test\",\n      \"mode\": \"AKSK\",\n      \"accessKeyId\": \"T****K\",\n      \"secretAccessKey\": \"****\",\n      \"securityToken\": \"\",\n      \"xAuthToken\": \"****\",\n      \"region\": \"cn-north-7\",\n      \"projectId\": \"\",\n      \"domainId\": \"\",\n      \"skipSecureVerify\": \"true\",\n      \"readTimeout\": 10,\n      \"connectTimeout\": 5,\n      \"retryCount\": 0\n    }\n  ]\n}\n"
	assert.Equal(t, except, write.String())
	write.Reset()
	util.Station = "g42"
	c, err = createConfigurationForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ListConfigure(&Conf{Configuration: c}, meta.InputParams{}, write)
	except = "{\n  \"language\": \"" + util.GetOsLang() + "\",\n  \"offline\": \"false\",\n  \"agreePrivacy\": \"false\",\n  \"warning\": \"true\",\n  \"current\": \"test\",\n  \"profiles\": [\n    {\n      \"name\": \"test\",\n      \"mode\": \"AKSK\",\n      \"accessKeyId\": \"T****K\",\n      \"secretAccessKey\": \"****\",\n      \"securityToken\": \"\",\n      \"xAuthToken\": \"****\",\n      \"region\": \"cn-north-7\",\n      \"projectId\": \"\",\n      \"domainId\": \"\",\n      \"skipSecureVerify\": \"true\",\n      \"readTimeout\": 10,\n      \"connectTimeout\": 5,\n      \"retryCount\": 0\n    }\n  ]\n}\n"
	assert.Equal(t, except, write.String())
	write.Reset()
	util.Station = tempStation
}

func createConfigurationForTest(paramMap meta.InputParams) (*configuration, error) {
	c, err := CreateConfiguration()
	if err != nil {
		return nil, err
	}
	profileName, ok := paramMap[ProfileFieldWithCli]
	if !ok {
		profileName, _ = paramMap[ProfileField]
	}
	err = ModifyProfile(c, profileName.Value, paramMap)
	return c, err
}

func getConfigurationAndOriginProfileForTest(paramMap meta.InputParams) (*configuration, Profile, error) {
	var p Profile
	c, err := createConfigurationForTest(paramMap)
	if err != nil {
		return c, p, err
	}
	var got bool
	profileName, ok := paramMap[ProfileFieldWithCli]
	if !ok {
		profileName, _ = paramMap[ProfileField]
	}
	p, got = c.GetProfile(profileName.Value)
	if !got {
		return c, p, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value))
	}
	err = p.decryptAuths()
	if err != nil {
		return c, p, err
	}
	p.SetConfiguration(nil)
	return c, p, err
}

func TestShowConfigure(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	params := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true}}
	ShowConfigure(conf, params, write)
	assert.Empty(t, write.String())
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		Region:    &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}
	c, err := createConfigurationForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{Configuration: c}
	ShowConfigure(conf, params, write)
	except := "{\n  \"name\": \"test\",\n  \"mode\": \"AKSK\",\n  \"accessKeyId\": \"T****K\",\n  \"secretAccessKey\": \"****\",\n  \"securityToken\": \"\",\n  \"region\": \"cn-north-7\",\n  \"projectId\": \"\",\n  \"domainId\": \"\",\n  \"skipSecureVerify\": \"true\",\n  \"readTimeout\": 10,\n  \"connectTimeout\": 5,\n  \"retryCount\": 0\n}\n"
	assert.Equal(t, except, write.String())
	write.Reset()
}

func TestGetJsonByte(t *testing.T) {
	configuration := configuration{
		CurrentProfile: DefaultProfile,
		Language:       util.LangCn,
		Profiles: []Profile{
			{ProfileName: DefaultProfile},
		},
	}
	bytesValue, err := getJsonByte(configuration)
	assert.Nil(t, err)
	assert.True(t, len(bytesValue) > 0)
}

func TestReadConfigureFile(t *testing.T) {
	var configuration configuration
	err := readConfigureFile(meta.ConfigPath, &configuration)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	assert.Empty(t, configuration.Crypter)
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		Region:    &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}
	err = createAndSaveConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = readConfigureFile(meta.ConfigPath, &configuration)
	assert.Nil(t, err)
	assert.Len(t, configuration.Crypter, 64)
	util.RemovePath(meta.ConfigPath, meta.RootFolderPath, meta.CipherFilePath)
}

func TestSourceProfileValid(t *testing.T) {
	params := meta.InputParams{ProfileFieldWithCli: &meta.InputParam{Value: "test", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError("test err")}
	_, err := SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, "test err"))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	_, err = SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))

	c, err := createConfigurationForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{Configuration: c}
	_, err = SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_ITSELF_ERROR)))

	_, err = SourceProfileValid(conf, params, "testA")
	assert.Equal(t, err.(util.CliErrorType).GetErrorMessage(), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testA")))

	sourceProfileMap := meta.InputParams{ProfileFieldWithCli: &meta.InputParam{Value: "testA", HasParsed: true},
		ModeWithCli: &meta.InputParam{Value: string(meta.Agency), HasParsed: true}, RegionWithCli: &meta.InputParam{Value: "cn-north-1", HasParsed: true},
		AgDomainId: &meta.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true},
		AgName:     &meta.InputParam{Value: "testB", HasParsed: true}, SourceProfile: &meta.InputParam{Value: "testC", HasParsed: true},
		SystemProjectIdWithCli: &meta.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}
	err = ModifyProfile(conf.Configuration, "testA", sourceProfileMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "testA")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AGENCY_MODE_ERROR, "testA")))

	sourceProfileMap[ModeWithCli].Value = string(meta.AkSk)
	delete(sourceProfileMap, ProfileFieldWithCli)
	err = ModifyProfile(conf.Configuration, util.NullString, sourceProfileMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "testA")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, "testA", string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli)))

	sourceProfileMap = meta.InputParams{ModeWithCli: &meta.InputParam{Value: string(meta.EcsAgency), HasParsed: true},
		RegionWithCli: &meta.InputParam{Value: "cn-north-1", HasParsed: true}, SystemProjectIdWithCli: &meta.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}
	err = ModifyProfile(conf.Configuration, util.NullString, sourceProfileMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "testA")
	assert.Nil(t, err)
}

func TestClearAllConfigure(t *testing.T) {
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		Region:    &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}
	err := createAndSaveConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ClearAllConfigure()
	assert.True(t, util.IsPathExist(meta.ConfigPath, meta.RootFolderPath, meta.CipherFilePath))

	for _, path := range []string{meta.ConfigPath, meta.RootFolderPath, meta.CipherFilePath} {
		err := os.RemoveAll(path)
		assert.Nil(t, err)
		if err != nil {
			return
		}
	}
	ClearAllConfigure()
	for _, path := range []string{meta.CipherFilePath, meta.ConfigPath, meta.RootFolderPath} {
		_, err := os.Stat(path)
		assert.NotNil(t, err)
		if err != nil {
			assert.True(t, os.IsNotExist(err))
		}
	}
}

func TestHandleClearConfigureError(t *testing.T) {
	errMsg := handleClearConfigureError(os.ErrPermission, meta.RootFolderPath)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_DELETE_FOLDER_IN_ROOT_PATH_ERROR, meta.RootFolderPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleClearConfigureError(os.ErrPermission, meta.CipherFilePath)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, meta.CipherFilePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleClearConfigureError(os.ErrPermission, meta.ConfigPath)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, meta.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleClearConfigureError(errors.New("test"), meta.ConfigPath)
	assert.Equal(t, "test", errMsg)
}

func TestHandleStatConfigureError(t *testing.T) {
	errMsg := handleStatConfigureError(os.ErrPermission, meta.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, meta.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))), errMsg)
	errMsg = handleStatConfigureError(os.ErrNotExist, meta.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName), errMsg)
	errMsg = handleStatConfigureError(errors.New("test"), meta.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, "test"), errMsg)
}

func TestAllParamForAgExist(t *testing.T) {
	inputParams := meta.InputParams{
		AgDomainId: &meta.InputParam{Value: "test", HasParsed: true},
	}
	err := AllParamForAgExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName)))

	inputParams[SourceProfile] = &meta.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAgExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))

	inputParams[AgName] = &meta.InputParam{Value: "test", HasParsed: true}
	assert.Nil(t, AllParamForAgExist(inputParams))
}

func TestInitConfigure(t *testing.T) {
	temp := util.InteractiveMode
	util.InteractiveMode = true
	InitConfigure()
	assert.False(t, util.IsPathExist(meta.ConfigPath))
	util.InteractiveMode = temp

	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		Region:    &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}
	err := createAndSaveConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	temp = util.IsMutual
	util.IsMutual = false
	InitConfigure()
	assert.True(t, util.IsPathExist(meta.ConfigPath))

	err = os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	InitConfigure()
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)

	util.IsMutual = true
	InitConfigure()
	assert.False(t, util.IsPathExist(meta.ConfigPath))
	util.IsMutual = temp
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
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))

	conf, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	profile.config = conf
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
	assert.Equal(t, util.AnonymizePartial([]byte(profile.AccessKeyId)), profile.AccessKeyId)
}

func TestAskSkpSecureVerify(t *testing.T) {
	res, err := AskSkpSecureVerify(true)
	assert.False(t, res)
	util.EqualError(t, err, util.GetMessage(util.MSG_INVALID_PARAMETER))

	res, err = AskSkpSecureVerify(false)
	assert.False(t, res)
	util.EqualError(t, err, util.GetMessage(util.MSG_INVALID_PARAMETER))
}

func TestDeleteProfile(t *testing.T) {
	conf, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.Profiles = append(conf.Profiles, Profile{ProfileName: "test01"}, Profile{ProfileName: "test02"})
	conf.CurrentProfile = "test02"
	err = saveConfiguration(conf)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	deleteProfile(conf, "test02")
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	updateConf := &configuration{}
	err = readConfigureFile(meta.ConfigPath, updateConf)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test01", updateConf.CurrentProfile)
	deleteProfile(updateConf, "test01")
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	assert.Empty(t, updateConf.CurrentProfile)
	assert.Len(t, updateConf.Profiles, 0)

}

func TestBase64Encode(t *testing.T) {
	expected := "test"
	testBytes := []byte{0xb5, 0xeb, 0x2d}
	result := base64Encode(testBytes)
	assert.Equal(t, expected, result)
}

func TestBase64Decode(t *testing.T) {
	expected := []byte{0xb5, 0xeb, 0x2d}
	result, err := base64Decode("test")
	assert.Nil(t, err)
	assert.Equal(t, expected, result)
}

func TestSetGlobalVarsByConfigure(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.SetGlobalVarsByConfigure(false)
	assert.Nil(t, err)
	c.Language = "test"
	err = c.SetGlobalVarsByConfigure(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "language", util.BracketJoined(util.LangList), util.CliShortName, LangWithCli)))
	c.Language = util.LangCn
	c.Offline = "test"
	err = c.SetGlobalVarsByConfigure(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "offline", util.BracketJoined(BoolValueList), util.CliShortName, Offline)))
	err = c.SetGlobalVarsByConfigure(true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, meta.MetadataPath, meta.OnlineMetaRepo)
	c.Offline = util.FalseStr
	c.Warning = "test"
	err = c.SetGlobalVarsByConfigure(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "warning", util.BracketJoined(BoolValueList), util.CliShortName, Warning)))
	err = c.SetGlobalVarsByConfigure(true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, util.WarnMode)
	c.Warning = util.TrueStr
	c.AgreePrivacy = "test"
	err = c.SetGlobalVarsByConfigure(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "agreePrivacy", util.BracketJoined(BoolValueList), util.CliShortName, AgreePrivacyStatement)))
}

func TestCheckAndSetLang(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.checkAndSetLang(false)
	assert.Nil(t, err)
	assert.Equal(t, c.Language, util.MsgLang)
	c.Language = "test"
	err = c.checkAndSetLang(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "language", util.BracketJoined(util.LangList), util.CliShortName, LangWithCli)))
	err = c.checkAndSetLang(true)
	assert.Nil(t, err)
}

func TestCheckAndSetMetadataMode(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.checkAndSetMetadataMode(false)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.Offline = "test"
	err = c.checkAndSetMetadataMode(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "offline", util.BracketJoined(BoolValueList), util.CliShortName, Offline)))
	err = c.checkAndSetMetadataMode(true)
	assert.Nil(t, err)
}

func TestCheckAndSetWarnMode(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.checkAndSetWarnMode(false)
	assert.Nil(t, err)
	c.Warning = "test"
	err = c.checkAndSetWarnMode(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "warning", util.BracketJoined(BoolValueList), util.CliShortName, Warning)))
	err = c.checkAndSetWarnMode(true)
	assert.Nil(t, err)
}

func TestCheckAgreePrivacy(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.checkAgreePrivacy(false)
	assert.Nil(t, err)
	c.AgreePrivacy = "test"
	err = c.checkAgreePrivacy(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "agreePrivacy", util.BracketJoined(BoolValueList), util.CliShortName, AgreePrivacyStatement)))
	err = c.checkAndSetWarnMode(true)
	assert.Nil(t, err)
}

func TestCreateConfiguration(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	exceptConfiguration := &configuration{
		LocalDea:     util.IntlDea,
		Language:     util.GetOsLang(),
		Offline:      util.FalseStr,
		AgreePrivacy: util.FalseStr,
		Warning:      util.TrueStr,
	}
	exceptConfiguration.CryptKey = c.CryptKey
	exceptConfiguration.Crypter = c.Crypter
	exceptConfiguration.Nonce = c.Nonce
	assert.Equal(t, exceptConfiguration, c)
}

func TestModifyCommonConfig(t *testing.T) {
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		Region:            &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		XAuthTokenWithCli: &meta.InputParam{Value: "TestTK", HasParsed: true},
		AccessKey:         &meta.InputParam{Value: "TestAK", HasParsed: true},
		SecretKey:         &meta.InputParam{Value: "TestSK", HasParsed: true}}
	c, err := createConfigurationForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	inputParam := meta.InputParams{LocalDea: &meta.InputParam{Value: util.GMDea.String(), HasParsed: true},
		LangWithCli:           &meta.InputParam{Value: util.LangCn, HasParsed: true},
		Offline:               &meta.InputParam{Value: util.FalseStr, HasParsed: true},
		AgreePrivacyStatement: &meta.InputParam{Value: util.TrueStr, HasParsed: true},
		Warning:               &meta.InputParam{Value: util.FalseStr, HasParsed: true}}
	tempStation := util.Station
	util.Station = "g42"
	err = c.modifyCommonConfig(inputParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, LocalDea))))

	util.Station = "cn"
	err = c.modifyCommonConfig(inputParam)
	assert.Nil(t, err)
	assert.Equal(t, util.LangCn, c.Language)
	assert.Equal(t, util.GMDea, c.LocalDea)
	assert.Equal(t, util.FalseStr, c.Offline)
	assert.Equal(t, util.TrueStr, c.AgreePrivacy)
	assert.Equal(t, util.FalseStr, c.Warning)
	assert.Empty(t, inputParam)
	util.Station = tempStation
}
