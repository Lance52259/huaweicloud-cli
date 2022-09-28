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
	_ = m.Run()
}

func TestCreateConfiguration(t *testing.T) {
	configuration := &Configuration{
		Language: util.LangCn,
		Offline:  util.FalseStr,
	}
	config, err := CreateConfiguration()
	assert.Nil(t, err)
	configuration.CryptKey = config.CryptKey
	configuration.Crypter = config.Crypter
	configuration.Nonce = config.Nonce
	assert.Equal(t, configuration, config)
}

func TestGetLangByZone(t *testing.T) {
	assert.Equal(t, util.LangCn, GetLangByZone())
}

func TestGetOfflineByRegion(t *testing.T) {
	util.Environment = util.G42Env
	assert.Equal(t, util.TrueStr, GetOfflineByRegion())
	util.Environment = util.IntlEnv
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
	util.Environment = util.ECloudEnv
	assert.Equal(t, util.FalseStr, GetOfflineByRegion())
	util.Environment = util.BetaEnv
	assert.Equal(t, util.FalseStr, GetOfflineByRegion())
}

func createAndSaveConfigureForTest(paramMap meta.UserParams) (*Conf, error) {
	conf := &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	err := createConfigForTest(conf, paramMap)
	if err != nil {
		return conf, err
	}
	err = saveConfiguration(conf.Configuration)
	return conf, err
}

func TestGetConfiguration(t *testing.T) {
	config, err := GetConfiguration()
	assert.NotNil(t, err)
	assert.Equal(t, &Configuration{}, config)
	paramMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
		Region:    &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.UserParamValue{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.UserParamValue{Value: "TestSK", HasParsed: true}}
	_, err = createAndSaveConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	temp := util.Environment
	util.Environment = "test"
	config, err = GetConfiguration()
	assert.Nil(t, err)
	assert.Equal(t, "test", config.CurrentProfile)
	util.Environment = temp
	util.RemovePath(meta.RootsFilePath, meta.ConfigPath, meta.RootKeyPath)
}

func TestConfiguration_getProfile(t *testing.T) {
	defaultProfile := Profile{ProfileName: DefaultProfile}
	configuration := &Configuration{CurrentProfile: DefaultProfile, Profiles: []Profile{defaultProfile}}
	defaultProfile.config = configuration
	p, isExist := configuration.GetProfile(DefaultProfile)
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

func getConfigurationWithProfileForTest(profileName string, p Profile) *Configuration {
	return &Configuration{
		Language:       util.LangCn,
		Offline:        util.FalseStr,
		CurrentProfile: profileName,
		Profiles: []Profile{
			p,
		},
	}
}

func TestNormalInit(t *testing.T) {
	util.SetCliLoggerFormat("configure", InitOperation)
	p, paramMap := getProfileAndParamMapForTest(DefaultProfile, []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
	configuration := getConfigurationWithProfileForTest(DefaultProfile, p)

	isPathExist := util.IsPathExist(meta.RootsFilePath, meta.ConfigPath, meta.RootKeyPath)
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

	pf, isExist := config.GetProfile(DefaultProfile)
	assert.True(t, isExist)
	pf.SetConfiguration(nil)
	assert.Equal(t, p, pf)
}

func TestDelete(t *testing.T) {
	_, paramMap := getProfileAndParamMapForTest(DefaultProfile, []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
	conf := &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	_, err := Set(conf, paramMap)
	assert.Nil(t, err)
	deleteMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true}}
	Delete(conf, deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))

	deleteMap[ProfileField].Value = DefaultProfile
	temp := util.IsMutual
	util.IsMutual = false
	err = os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	Delete(conf, deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	util.IsMutual = temp
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)

	deleteMap[CustomKey] = &meta.UserParamValue{Value: "test", HasParsed: true}
	Delete(conf, deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))

	delete(deleteMap, CustomKey)
	Delete(conf, deleteMap)
	assert.False(t, util.IsPathExist(meta.ConfigPath))

	_, err = Set(conf, paramMap)
	assert.Nil(t, err)
	testProfile, paramMap := getProfileAndParamMapForTest("test", []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
	_, err = Set(conf, paramMap)
	assert.Nil(t, err)
	Delete(conf, deleteMap)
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
	conf := &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	err := GetProfile(conf, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)))

	conf.ConfigureErr = nil
	paramMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
		Region:    &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.UserParamValue{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.UserParamValue{Value: "TestSK", HasParsed: true}}
	err = createConfigForTest(conf, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetProfile(conf, DefaultProfile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, DefaultProfile)))

	err = GetProfile(conf, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, "test", conf.CustomProfile.ProfileName)
	util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
}

func TestNoConfigExistError(t *testing.T) {
	message := util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)
	assert.True(t, NoConfigExistError(message))
	assert.False(t, NoConfigExistError("test"))
}

func TestLoadCurrentProfile(t *testing.T) {
	conf := &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	err := LoadCurrentProfile(conf)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)))

	newConfig, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	newConfig.CurrentProfile = "test"
	newProfile := Profile{ProfileName: "test", XAuthToken: "1", AuthMode: meta.XAuthToken}
	newConfig.Profiles = append(newConfig.Profiles, newProfile)
	conf.ConfigureErr = nil
	conf.Configuration = newConfig
	err = LoadCurrentProfile(conf)
	assert.Nil(t, err)

	conf.Configuration.CurrentProfile = "testerr"
	err = LoadCurrentProfile(conf)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, "testerr", util.CliShortName)))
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
	profile := Profile{ProfileName: DefaultProfile}
	key, err := util.GenerateRandomData(util.WorkCrypterLen)
	assert.Nil(t, err)
	nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
	assert.Nil(t, err)
	configuration := Configuration{Crypter: key, Nonce: nonceStr}
	profile.SetConfiguration(&configuration)
	err = profile.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDXXX01"), []byte("TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01"))
	assert.Nil(t, err)
	paramMap := meta.UserParams{}
	assert.Nil(t, getInitParam(paramMap, XAuthToken))
	assert.Error(t, io.EOF, getInitParam(paramMap, AccessKey))
	assert.Error(t, io.EOF, getInitParam(paramMap, SecretKey))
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

func TestList(t *testing.T) {
	listParam := meta.UserParams{}
	conf := &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	paramMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
		Region:    &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.UserParamValue{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.UserParamValue{Value: "TestSK", HasParsed: true}}
	err := createConfigForTest(conf, paramMap)
	assert.Nil(t, err)
	List(conf, listParam)
	_, err = setCustomProfileAndAddCustomParamForTest(conf)
	assert.Nil(t, err)
	listParam[CustomFlag] = &meta.UserParamValue{Value: util.TrueStr, HasParsed: true}
	List(conf, listParam)
	assert.True(t, true)
}

func createConfigForTest(conf *Conf, paramMap meta.UserParams) error {
	newConfigure, err := CreateConfiguration()
	if err != nil {
		return err
	}
	profileName, ok := paramMap[ProfileFieldWithCli]
	if !ok {
		profileName, _ = paramMap[ProfileField]
	}
	conf.ConfigureErr = ModifyConfiguration(newConfigure, profileName.Value, paramMap)
	conf.Configuration = newConfigure
	return conf.ConfigureErr
}

func TestShow(t *testing.T) {
	conf := &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	paramMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
		Region:    &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.UserParamValue{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.UserParamValue{Value: "TestSK", HasParsed: true}}
	err := createConfigForTest(conf, paramMap)
	assert.Nil(t, err)
	params := meta.UserParams{
		ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
	}
	Show(conf, params)
	assert.True(t, true)
}

func TestGetJsonByte(t *testing.T) {
	configuration := Configuration{
		CurrentProfile: DefaultProfile,
		Language:       util.LangCn,
		Profiles: []Profile{
			Profile{ProfileName: DefaultProfile},
		},
	}
	bytesValue, err := getJsonByte(configuration)
	assert.Nil(t, err)
	assert.True(t, len(bytesValue) > 0)
}

func TestReadConfigureFile(t *testing.T) {
	var configuration Configuration
	err := readConfigureFile(meta.ConfigPath, &configuration)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	assert.Empty(t, configuration.Crypter)
	paramMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
		Region:    &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.UserParamValue{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.UserParamValue{Value: "TestSK", HasParsed: true}}
	_, err = createAndSaveConfigureForTest(paramMap)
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
	conf := &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	_, err := SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))

	err = createConfigForTest(conf, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_ITSELF_ERROR)))

	_, err = SourceProfileValid(conf, params, "testA")
	assert.Equal(t, err.(util.CliErrorType).GetErrorMessage(), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testA")))

	sourceProfileMap := meta.UserParams{ProfileFieldWithCli: &meta.UserParamValue{Value: "testA", HasParsed: true},
		ModeWithCli: &meta.UserParamValue{Value: string(meta.Agency), HasParsed: true}, RegionWithCli: &meta.UserParamValue{Value: "cn-north-1", HasParsed: true},
		AgencyDomainId: &meta.UserParamValue{Value: "domainIdxxxxxxxxxxxxxxxxxxxxx001", HasParsed: true},
		AgencyName:     &meta.UserParamValue{Value: "testB", HasParsed: true}, SourceProfile: &meta.UserParamValue{Value: "testC", HasParsed: true},
		SystemProjectIdWithCli: &meta.UserParamValue{Value: "projectIdxxxxxxxxxxxxxxxxxxxx001", HasParsed: true}}
	err = ModifyConfiguration(conf.Configuration, "testA", sourceProfileMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "testA")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AGENCY_MODE_ERROR, "testA")))

	sourceProfileMap[ModeWithCli].Value = string(meta.AkSk)
	delete(sourceProfileMap, ProfileFieldWithCli)
	err = ModifyConfiguration(conf.Configuration, util.NullString, sourceProfileMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "testA")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, "testA", string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli)))

	sourceProfileMap = meta.UserParams{ModeWithCli: &meta.UserParamValue{Value: string(meta.EcsAgency), HasParsed: true},
		RegionWithCli: &meta.UserParamValue{Value: "cn-north-1", HasParsed: true}, SystemProjectIdWithCli: &meta.UserParamValue{Value: "projectIdxxxxxxxxxxxxxxxxxxxx001", HasParsed: true}}
	err = ModifyConfiguration(conf.Configuration, util.NullString, sourceProfileMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "testA")
	assert.Nil(t, err)
}

func TestClearAllConfigure(t *testing.T) {
	paramMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
		Region:    &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.UserParamValue{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.UserParamValue{Value: "TestSK", HasParsed: true}}
	conf, err := createAndSaveConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	clearAllConfigure(conf, meta.UserParams{})
	assert.True(t, util.IsPathExist(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath))

	for _, path := range []string{meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath} {
		err := os.RemoveAll(path)
		assert.Nil(t, err)
		if err != nil {
			return
		}
	}
	clearAllConfigure(conf, meta.UserParams{})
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
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName))

	inputParams[SourceProfile] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = AllParamForAgencyExist(inputParams)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName+util.Comma+SourceProfile))

	inputParams[AgencyName] = &meta.UserParamValue{Value: "test", HasParsed: true}
	assert.Nil(t, AllParamForAgencyExist(inputParams))
}

func TestInteractiveInitConfig(t *testing.T) {
	temp := util.InteractiveMode
	util.InteractiveMode = true
	conf := &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	InteractiveInitConfig(conf, meta.UserParams{})
	assert.False(t, util.IsPathExist(meta.ConfigPath))
	util.InteractiveMode = temp

	paramMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
		Region:    &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.UserParamValue{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.UserParamValue{Value: "TestSK", HasParsed: true}}
	conf, err := createAndSaveConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	temp = util.IsMutual
	util.IsMutual = false
	InteractiveInitConfig(conf, meta.UserParams{})
	assert.True(t, util.IsPathExist(meta.ConfigPath))

	err = os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	InteractiveInitConfig(conf, meta.UserParams{})
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)

	util.IsMutual = true
	InteractiveInitConfig(conf, meta.UserParams{})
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
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))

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

func TestAskSkipSecureVerify(t *testing.T) {
	res, err := AskSkipSecureVerify(true)
	assert.False(t, res)
	util.EqualError(t, err, util.GetMessage(util.MSG_INVALID_PARAMETER))

	res, err = AskSkipSecureVerify(false)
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
	updateConf := &Configuration{}
	err = readConfigureFile(meta.ConfigPath, updateConf)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test01", updateConf.CurrentProfile)
	deleteProfile(updateConf, "test01")
	assert.False(t, util.IsPathExist(meta.ConfigPath))
}
