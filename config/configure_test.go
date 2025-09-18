// Copyright (c) Huawei Technologies Co., Ltd. 2020-2025. All rights reserved.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"os"
	"testing"
)

var write = new(bytes.Buffer)

func TestMain(m *testing.M) {
	common.RootPath = util.NullString
	common.CipherFilePath = "cipher.json"
	common.ConfigPath = "config.json"
	common.RootFolderPath = "root"
	stationEndpoint = "testEndpoint"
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

func createAndSaveConfigureForTest(paramMap common.InputParams) error {
	c, err := createConfigurationForTest(util.TrueStr, paramMap)
	if err != nil {
		return err
	}
	return saveConfiguration(c)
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

	util.Station = "pcloud"
	assert.Equal(t, util.NullString, GetAgreePrivacyByEnv())

	util.Station = "cn"
	assert.Equal(t, util.FalseStr, GetAgreePrivacyByEnv())
}

func TestConfiguration_getProfile(t *testing.T) {
	defaultP := Profile{ProfileName: DefaultStr}
	c := &configuration{CurrentProfile: DefaultStr, Profiles: []Profile{defaultP}}
	defaultP.config = c
	p, isExist := c.GetProfile(DefaultStr)
	assert.True(t, isExist)
	assert.Equal(t, defaultP, p)
	p, isExist = c.GetProfile("test")
	assert.False(t, isExist)
	assert.Equal(t, Profile{ProfileName: "test", SkipSecureVerify: util.TrueStr, config: c}, p)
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
	defaultP := Profile{ProfileName: DefaultStr}
	configuration := &configuration{CurrentProfile: DefaultStr, Profiles: []Profile{defaultP}}
	defaultP.config = configuration
	idx := configuration.getProfileIndex(DefaultStr)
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

func createConfigurationForTest(authEncrypt string, paramMap common.InputParams) (*configuration, error) {
	c, err := createConfigurationByDea(util.IntlDea)
	if err != nil {
		return nil, err
	}
	c.AuthEncrypt = authEncrypt
	profileName, ok := paramMap[ProfileParam]
	if !ok {
		profileName, _ = paramMap[ProfileOldParam]
	}
	return c, ModifyProfile(c, profileName.Value, paramMap)
}

func getConfigurationAndOriginProfileForTest(paramMap common.InputParams) (*configuration, Profile, error) {
	var p Profile
	c, err := createConfigurationForTest(util.TrueStr, paramMap)
	if err != nil {
		return c, p, err
	}
	var got bool
	profileName, ok := paramMap[ProfileParam]
	if !ok {
		profileName, _ = paramMap[ProfileOldParam]
	}
	p, got = c.GetProfile(profileName.Value)
	if !got {
		return c, p, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value))
	}
	err = p.decryptAuthParams()
	if err != nil {
		return c, p, err
	}
	p.SetConfiguration(nil)
	return c, p, err
}

func TestReadConfigureFile(t *testing.T) {
	var c configuration
	err := readConfigureFile(common.ConfigPath, &c)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	assert.Equal(t, util.NullString, c.Crypter)
	err = createAndSaveConfigureForTest(defaultParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = readConfigureFile(common.ConfigPath, &c)
	assert.Nil(t, err)
	assert.Len(t, c.Crypter, 64)
	util.RemovePath(common.ConfigPath, common.RootFolderPath, common.CipherFilePath)
}

func TestSourceProfileValid_ConfErr(t *testing.T) {
	params := common.InputParams{ProfileParam: &common.InputParam{Value: "test", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError("test err")}
	_, err := SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, "test err"))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	_, err = SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))
}

func TestSourceProfileValid(t *testing.T) {
	params := common.InputParams{ProfileParam: &common.InputParam{Value: "test", HasParsed: true}}
	c, err := createConfigurationForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: c}
	_, err = SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_ITSELF_ERROR)))

	_, err = SourceProfileValid(conf, params, "testA")
	assert.Equal(t, err.(util.CliErrorType).GetErrorMessage(), fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testA")))

	sourceProfileMap := common.InputParams{ProfileParam: &common.InputParam{Value: "testA", HasParsed: true},
		ModeParam: &common.InputParam{Value: string(common.Agency), HasParsed: true}, RegionParam: &common.InputParam{Value: "cn-north-1", HasParsed: true},
		AgDomainId: &common.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true},
		AgName:     &common.InputParam{Value: "testB", HasParsed: true}, SourceProfile: &common.InputParam{Value: "testC", HasParsed: true},
		ProjectIdParam: &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}
	err = ModifyProfile(conf.Configuration, "testA", sourceProfileMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "testA")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AGENCY_MODE_ERROR, "testA")))

	sourceProfileMap[ModeParam].Value = string(common.AkSk)
	delete(sourceProfileMap, ProfileParam)
	err = ModifyProfile(conf.Configuration, util.NullString, sourceProfileMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SourceProfileValid(conf, params, "testA")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		"testA", string(common.AkSk), AccessKeyParam+util.Comma+SecretKeyParam)))

	sourceProfileMap = common.InputParams{ModeParam: &common.InputParam{Value: string(common.EcsAgency), HasParsed: true},
		RegionParam:    &common.InputParam{Value: "cn-north-1", HasParsed: true},
		ProjectIdParam: &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}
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
	assert.True(t, util.IsPathExist(common.ConfigPath, common.RootFolderPath, common.CipherFilePath))

	for _, path := range []string{common.ConfigPath, common.RootFolderPath, common.CipherFilePath} {
		err := os.RemoveAll(path)
		assert.Nil(t, err)
		if err != nil {
			return
		}
	}
	ClearAllConfigure()
	for _, path := range []string{common.CipherFilePath, common.ConfigPath, common.RootFolderPath} {
		_, err := os.Stat(path)
		assert.NotNil(t, err)
		if err != nil {
			assert.True(t, os.IsNotExist(err))
		}
	}
}

func TestHandleStatConfigureError(t *testing.T) {
	errMsg := handleStatConfigureError(os.ErrPermission, common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, common.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))), errMsg)
	errMsg = handleStatConfigureError(os.ErrNotExist, common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName), errMsg)
	errMsg = handleStatConfigureError(errors.New("test"), common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, "test"), errMsg)
}

func TestAskSkpSecureVerify(t *testing.T) {
	res, err := AskSkpSecureVerify(true)
	assert.False(t, res)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))

	res, err = AskSkpSecureVerify(false)
	assert.False(t, res)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))
}

func TestDeleteProfile(t *testing.T) {
	conf, err := createConfigurationByDea(util.IntlDea)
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
	assert.True(t, util.IsPathExist(common.ConfigPath))
	updateConf := &configuration{}
	err = readConfigureFile(common.ConfigPath, updateConf)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test01", updateConf.CurrentProfile)
	deleteProfile(updateConf, "test01")
	assert.True(t, util.IsPathExist(common.ConfigPath))
	assert.Equal(t, util.NullString, updateConf.CurrentProfile)
	assert.Len(t, updateConf.Profiles, 0)
	util.RemovePath(common.ConfigPath, common.RootFolderPath, common.CipherFilePath)
}

func TestDeleteProfile_NotExist(t *testing.T) {
	conf, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	deleteProfile(conf, "test02")
	assert.Len(t, conf.Profiles, 0)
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

func TestSetGlobalVarsByConfigureAndCheck(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.SetGlobalVarsByConfigureAndCheck(false)
	assert.Nil(t, err)
	util.RemovePath(common.OnlineMetaRepo)
}

func TestSetGlobalVarsByConfigureAndCheck_LanguageError(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.Language = "test"
	err = c.SetGlobalVarsByConfigureAndCheck(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"language", util.BracketJoined(GetLangList()), util.CliShortName, LangParam)))
}

func TestSetGlobalVarsByConfigureAndCheck_OfflineError(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.Offline = "test"
	err = c.SetGlobalVarsByConfigureAndCheck(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"offline", util.BracketJoined(BoolValueList), util.CliShortName, OfflineParam)))
	err = c.SetGlobalVarsByConfigureAndCheck(true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, common.MetadataPath, common.OnlineMetaRepo)
	util.RemovePath(common.OnlineMetaRepo)
}

func TestSetGlobalVarsByConfigureAndCheck_WarningError(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.Warning = "test"
	err = c.SetGlobalVarsByConfigureAndCheck(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"warning", util.BracketJoined(BoolValueList), util.CliShortName, WarningParam)))
	err = c.SetGlobalVarsByConfigureAndCheck(true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, util.WarnMode)
	util.RemovePath(common.OnlineMetaRepo)
}

func TestSetGlobalVarsByConfigureAndCheck_AgreePrivacyError(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.AgreePrivacy = "test"
	err = c.SetGlobalVarsByConfigureAndCheck(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"agreePrivacy", util.BracketJoined(BoolValueList), util.CliShortName, AgreePrivacyStatement)))
	err = c.SetGlobalVarsByConfigureAndCheck(true)
	assert.Nil(t, err)
	util.RemovePath(common.OnlineMetaRepo)
}

func TestSetGlobalVarsByConfigureAndCheck_AuthEncryptError(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.AuthEncrypt = "test"
	err = c.SetGlobalVarsByConfigureAndCheck(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"authEncrypt", util.BracketJoined(BoolValueList), util.CliShortName, AuthEncrypt)))
	err = c.SetGlobalVarsByConfigureAndCheck(true)
	assert.Nil(t, err)
	util.RemovePath(common.OnlineMetaRepo)
}

func TestCheckAndSetLang(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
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
		"language", util.BracketJoined(GetLangList()), util.CliShortName, LangParam)))
	err = c.checkAndSetLang(true)
	assert.Nil(t, err)
}

func TestCheckAndSetMetadataMode(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"offline", util.BracketJoined(BoolValueList), util.CliShortName, OfflineParam)))
	err = c.checkAndSetMetadataMode(true)
	assert.Nil(t, err)
	util.RemovePath(common.MetadataPath)
}

func TestCheckAndSetWarnMode(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.checkAndSetWarnMode(false)
	assert.Nil(t, err)
	c.Warning = "test"
	err = c.checkAndSetWarnMode(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"warning", util.BracketJoined(BoolValueList), util.CliShortName, WarningParam)))
	err = c.checkAndSetWarnMode(true)
	assert.Nil(t, err)
}

func TestCheckAgreePrivacy(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.checkAgreePrivacy(false)
	assert.Nil(t, err)
	c.AgreePrivacy = "test"
	err = c.checkAgreePrivacy(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"agreePrivacy", util.BracketJoined(BoolValueList), util.CliShortName, AgreePrivacyStatement)))
	err = c.checkAndSetWarnMode(true)
	assert.Nil(t, err)
}

func TestModifyAndSaveProfile(t *testing.T) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
		RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TestAK", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "TestSK", HasParsed: true}}
	c, err := createConfigurationForTest(util.TrueStr, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	profile := Profile{ProfileName: DefaultStr, XAuthToken: "tk", AuthMode: common.XAuthToken}
	err = c.ModifyAndSaveProfile(profile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	if assert.Len(t, c.Profiles, 2) {
		assert.Equal(t, "tk", c.Profiles[1].XAuthToken)
	}
	util.RemovePath(common.CipherFilePath, common.RootFolderPath, common.ConfigPath)
}

func TestModifyCommonConfig(t *testing.T) {
	akSkParamMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
		RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TestAK", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "TestSK", HasParsed: true}}
	c, err := createConfigurationForTest(util.TrueStr, akSkParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	inputParam := common.InputParams{LocalDea: &common.InputParam{Value: util.GMDea.String(), HasParsed: true},
		LangParam:             &common.InputParam{Value: util.LangCn, HasParsed: true},
		OfflineParam:          &common.InputParam{Value: util.FalseStr, HasParsed: true},
		AgreePrivacyStatement: &common.InputParam{Value: util.TrueStr, HasParsed: true},
		WarningParam:          &common.InputParam{Value: util.FalseStr, HasParsed: true}}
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
