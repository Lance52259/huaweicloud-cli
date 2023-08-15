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
	err = createAndSaveConfigureForTest(defaultParamMap)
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
	err := createAndSaveConfigureForTest(defaultParamMap)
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

func TestHandleStatConfigureError(t *testing.T) {
	errMsg := handleStatConfigureError(os.ErrPermission, meta.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, meta.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))), errMsg)
	errMsg = handleStatConfigureError(os.ErrNotExist, meta.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName), errMsg)
	errMsg = handleStatConfigureError(errors.New("test"), meta.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, "test"), errMsg)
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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"language", util.BracketJoined(GetLangList()), util.CliShortName, LangWithCli)))
	c.Language = util.LangCn
	c.Offline = "test"
	err = c.SetGlobalVarsByConfigure(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"offline", util.BracketJoined(BoolValueList), util.CliShortName, Offline)))
	err = c.SetGlobalVarsByConfigure(true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, meta.MetadataPath, meta.OnlineMetaRepo)
	c.Offline = util.FalseStr
	c.Warning = "test"
	err = c.SetGlobalVarsByConfigure(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"warning", util.BracketJoined(BoolValueList), util.CliShortName, Warning)))
	err = c.SetGlobalVarsByConfigure(true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, util.WarnMode)
	c.Warning = util.TrueStr
	c.AgreePrivacy = "test"
	err = c.SetGlobalVarsByConfigure(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"agreePrivacy", util.BracketJoined(BoolValueList), util.CliShortName, AgreePrivacyStatement)))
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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"language", util.BracketJoined(GetLangList()), util.CliShortName, LangWithCli)))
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
	util.RemovePath(meta.MetadataPath)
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
