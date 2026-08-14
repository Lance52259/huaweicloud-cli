// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

var write = new(bytes.Buffer)

func cleanupConfigTestFiles() {
	patterns := []string{
		"config.json", "config_ext.json",
		"config_unrecoverable.json", "config_ext_unrecoverable.json",
	}
	for _, p := range patterns {
		_ = os.Remove(p)
	}
	matches, _ := filepath.Glob("config_unrecoverable_*.json")
	for _, m := range matches {
		_ = os.Remove(m)
	}
	matches, _ = filepath.Glob("config_ext_unrecoverable_*.json")
	for _, m := range matches {
		_ = os.Remove(m)
	}
}

func TestMain(m *testing.M) {
	common.RootPath = util.NullString
	common.ConfigPath = "config.json"
	common.ConfigExtPath = "config_ext.json"
	common.ConfigUnrecoverablePath = "config_unrecoverable.json"
	common.ConfigExtUnrecoverablePath = "config_ext_unrecoverable.json"
	stationEndpoint = "testEndpoint"
	util.CliLog = logrus.New()
	cleanupConfigTestFiles()
	code := m.Run()
	cleanupConfigTestFiles()
	os.Exit(code)
}

func createAndSaveConfigureForTest(paramMap common.InputParams) error {
	c, err := createConfigurationForTest(util.TrueStr, paramMap)
	if err != nil {
		return err
	}
	return saveConfiguration(c)
}

// TestGetAgreePrivacyByEnv 验证 GetAgreePrivacyByEnv 在不同 STACK 环境变量和 station 下的返回值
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

// TestConfiguration_getProfile 验证 GetProfile 在 profile 存在和不存在时的返回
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

// TestNoConfigExistError 验证 NoConfigExistError 判断配置不存在错误消息
func TestNoConfigExistError(t *testing.T) {
	message := util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)
	assert.True(t, NoConfigExistError(message))
	assert.False(t, NoConfigExistError("test"))
}

// TestNoProfileExistError 验证 NoProfileExistError 判断 profile 不存在错误消息
func TestNoProfileExistError(t *testing.T) {
	message := util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)
	assert.True(t, NoProfileExistError(message))
	assert.False(t, NoProfileExistError("test"))
}

// TestConfiguration_GetProfileIndex 验证 getProfileIndex 返回 profile 在列表中的索引
func TestConfiguration_GetProfileIndex(t *testing.T) {
	testProfile := Profile{ProfileName: DefaultStr}
	c := &configuration{CurrentProfile: DefaultStr, Profiles: []Profile{testProfile}}
	testProfile.config = c
	idx := c.getProfileIndex(DefaultStr)
	assert.Equal(t, 0, idx)

	idx = c.getProfileIndex("test")
	assert.Equal(t, -1, idx)
}

// TestAssignDefaultValue 验证 assignDefaultValue 为 profile 设置默认值
func TestAssignDefaultValue(t *testing.T) {
	c := &configuration{Profiles: []Profile{{}, {}}}
	saveFlag := c.assignDefaultValue()
	assert.True(t, saveFlag)
	assert.Equal(t, util.FalseStr, c.AgreePrivacy)
	assert.Equal(t, util.FalseStr, c.Offline)
	assert.Equal(t, util.TrueStr, c.Warning)
	assert.Equal(t, DefaultReadTimeout, c.Profiles[0].ReadTimeout)
}

func createConfigurationForTest(authEncrypt string, paramMap common.InputParams) (*configuration, error) {
	c, err := createConfigureByParam(paramMap)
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

// TestReadConfigureFile 验证 readConfigureFile 在文件不存在和正常 V2 配置文件时的读取行为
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
	util.RemovePath(common.ConfigPath)
}

// TestSourceProfileValid_ConfErr 验证 SourceProfileValid 在配置错误和配置不存在时的返回
func TestSourceProfileValid_ConfErr(t *testing.T) {
	params := common.InputParams{ProfileParam: &common.InputParam{Value: "test", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError("test err")}
	_, err := SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, "test err"))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	_, err = SourceProfileValid(conf, params, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))
}

// TestSourceProfileValid 验证 SourceProfileValid 对自身引用、不存在、agency 模式、空 AK/SK 的校验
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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AGENCY_MODE_ERROR,
		string(common.Agency), "testA")))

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

// TestClearAllConfigure 验证 ClearAllConfigure 清理配置文件
func TestClearAllConfigure(t *testing.T) {
	err := createAndSaveConfigureForTest(defaultParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ClearAllConfigure()
	assert.True(t, util.IsPathExist(common.ConfigPath))

	for _, path := range []string{common.ConfigPath} {
		err := os.RemoveAll(path)
		assert.Nil(t, err)
		if err != nil {
			return
		}
	}
	ClearAllConfigure()
	for _, path := range []string{common.ConfigPath} {
		_, err := os.Stat(path)
		assert.NotNil(t, err)
		if err != nil {
			assert.True(t, os.IsNotExist(err))
		}
	}
}

// TestHandleStatConfigureError 验证 handleStatConfigureError 对权限错误、文件不存在和通用错误的错误消息生成
func TestHandleStatConfigureError(t *testing.T) {
	errMsg := handleStatConfigureError(os.ErrPermission, common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, common.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))), errMsg)
	errMsg = handleStatConfigureError(os.ErrNotExist, common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName), errMsg)
	errMsg = handleStatConfigureError(errors.New("test"), common.ConfigPath)
	assert.Equal(t, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, "test"), errMsg)
}

// TestAskSkpSecureVerify 验证 AskSkpSecureVerify 在无效参数下返回 false 和错误
func TestAskSkpSecureVerify(t *testing.T) {
	res, err := AskSkpSecureVerify(true)
	assert.False(t, res)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))

	res, err = AskSkpSecureVerify(false)
	assert.False(t, res)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))
}

// TestDeleteProfile 验证 deleteProfile 删除当前 profile 后自动切换到其他 profile
func TestDeleteProfile(t *testing.T) {
	conf, err := createTestV2Configuration()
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
	util.RemovePath(common.ConfigPath)
}

// TestDeleteProfile_NotExist 验证 deleteProfile 删除不存在的 profile 时无副作用
func TestDeleteProfile_NotExist(t *testing.T) {
	conf, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	deleteProfile(conf, "test02")
	assert.Len(t, conf.Profiles, 0)
}

// TestBase64Encode 验证 base64Encode 编码正确
func TestBase64Encode(t *testing.T) {
	expected := "test"
	testBytes := []byte{0xb5, 0xeb, 0x2d}
	result := base64Encode(testBytes)
	assert.Equal(t, expected, result)
}

// TestBase64Decode 验证 base64Decode 解码正确
func TestBase64Decode(t *testing.T) {
	expected := []byte{0xb5, 0xeb, 0x2d}
	result, err := base64Decode("test")
	assert.Nil(t, err)
	assert.Equal(t, expected, result)
}

// TestSetGlobalVarsByConfigureAndCheck 验证 SetGlobalVarsByConfigureAndCheck 在正常 V2 配置下设置全局变量
func TestSetGlobalVarsByConfigureAndCheck(t *testing.T) {
	c, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.SetGlobalVarsByConfigureAndCheck(false)
	assert.Nil(t, err)
	util.RemovePath(common.OnlineMetaRepo)
}

// TestSetGlobalVarsByConfigureAndCheck_LanguageError 验证 SetGlobalVarsByConfigureAndCheck 在语言无效时返回错误
func TestSetGlobalVarsByConfigureAndCheck_LanguageError(t *testing.T) {
	c, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.Language = "test"
	err = c.SetGlobalVarsByConfigureAndCheck(false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"language", util.BracketJoined(GetLangList()), util.CliShortName, LangParam)))
}

// TestSetGlobalVarsByConfigureAndCheck_OfflineError 验证 SetGlobalVarsByConfigureAndCheck 在 offline 无效时返回错误，且 warn 模式下恢复
func TestSetGlobalVarsByConfigureAndCheck_OfflineError(t *testing.T) {
	c, err := createTestV2Configuration()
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

// TestSetGlobalVarsByConfigureAndCheck_WarningError 验证 SetGlobalVarsByConfigureAndCheck 在 warning 无效时返回错误，且 warn 模式下恢复
func TestSetGlobalVarsByConfigureAndCheck_WarningError(t *testing.T) {
	c, err := createTestV2Configuration()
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

// TestSetGlobalVarsByConfigureAndCheck_AgreePrivacyError 验证 SetGlobalVarsByConfigureAndCheck 在 agreePrivacy 无效时返回错误，且 warn 模式下恢复
func TestSetGlobalVarsByConfigureAndCheck_AgreePrivacyError(t *testing.T) {
	c, err := createTestV2Configuration()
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

// TestSetGlobalVarsByConfigureAndCheck_AuthEncryptError 验证 SetGlobalVarsByConfigureAndCheck 在 authEncrypt 无效时返回错误，且 warn 模式下恢复
func TestSetGlobalVarsByConfigureAndCheck_AuthEncryptError(t *testing.T) {
	c, err := createTestV2Configuration()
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

// TestCheckAndSetLang 验证 checkAndSetLang 在正常和无效语言下的行为
func TestCheckAndSetLang(t *testing.T) {
	c, err := createTestV2Configuration()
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

// TestCheckAndSetMetadataMode 验证 checkAndSetMetadataMode 在正常和无效 offline 下的行为
func TestCheckAndSetMetadataMode(t *testing.T) {
	c, err := createTestV2Configuration()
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

// TestCheckAndSetWarnMode 验证 checkAndSetWarnMode 在正常和无效 warning 下的行为
func TestCheckAndSetWarnMode(t *testing.T) {
	c, err := createTestV2Configuration()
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

// TestCheckAgreePrivacy 验证 checkAgreePrivacy 在正常和无效 agreePrivacy 下的行为
func TestCheckAgreePrivacy(t *testing.T) {
	c, err := createTestV2Configuration()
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

// TestModifyAndSaveProfile 验证 ModifyAndSaveProfile 添加新 profile 到配置并持久化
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
	profile := Profile{ProfileName: DefaultStr, XAuthToken: SecureBytes("tk"), AuthMode: common.XAuthToken}
	err = c.ModifyAndSaveProfile(profile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	if assert.Len(t, c.Profiles, 2) {
		assert.Equal(t, SecureBytes("tk"), c.Profiles[1].XAuthToken)
	}
	util.RemovePath(common.ConfigPath)
}

// TestModifyCommonConfig 验证 modifyCommonConfig 从输入参数设置通用配置并消费参数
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
	inputParam := common.InputParams{
		LangParam:             &common.InputParam{Value: util.LangCn, HasParsed: true},
		OfflineParam:          &common.InputParam{Value: util.FalseStr, HasParsed: true},
		AgreePrivacyStatement: &common.InputParam{Value: util.TrueStr, HasParsed: true},
		WarningParam:          &common.InputParam{Value: util.FalseStr, HasParsed: true}}
	err = c.modifyCommonConfig(inputParam)
	assert.Nil(t, err)
	assert.Equal(t, util.LangCn, c.Language)
	assert.Equal(t, util.FalseStr, c.Offline)
	assert.Equal(t, util.TrueStr, c.AgreePrivacy)
	assert.Equal(t, util.FalseStr, c.Warning)
	assert.Empty(t, inputParam)
}
