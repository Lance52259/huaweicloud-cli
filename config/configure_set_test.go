// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"testing"
)

func TestSetLanguage(t *testing.T) {
	conf := Configuration{}
	conf.setLanguage(util.LangEn)
	assert.Equal(t, util.LangEn, conf.Language)
	util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)
}

func TestSetOffline(t *testing.T) {
	conf := Configuration{}
	conf.setOffline(util.TrueStr)
	assert.Equal(t, util.TrueStr, conf.Offline)
	util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)
}

func TestSetCurrentProfile(t *testing.T) {
	conf := Configuration{}
	conf.setCurrentProfile(DefaultProfile)
	assert.Equal(t, DefaultProfile, conf.CurrentProfile)
}

func TestSetAgreePrivacy_configure(t *testing.T) {
	conf := Configuration{AgreePrivacy: util.TrueStr}
	conf.SetAgreePrivacy(util.FalseStr)
	assert.Equal(t, util.FalseStr, conf.AgreePrivacy)
	conf.SetAgreePrivacy(util.TrueStr)
	assert.Equal(t, util.TrueStr, conf.AgreePrivacy)
}

func TestAutoSetMode(t *testing.T) {
	paramMap := meta.InputParams{}
	autoSetMode(paramMap, meta.Agency)
	assert.Len(t, paramMap, 1)
	assert.Equal(t, string(meta.Agency), paramMap[ModeWithCli].Value)

	autoSetMode(paramMap, meta.AkSk)
	assert.Len(t, paramMap, 1)
	assert.Equal(t, string(meta.Agency), paramMap[ModeWithCli].Value)
}

func TestSetAuthParam(t *testing.T) {
	testParams := meta.InputParams{
		AgDomainId:        &meta.InputParam{Value: "test", HasParsed: true},
		AgDomainName:      &meta.InputParam{Value: "test", HasParsed: true},
		AgName:            &meta.InputParam{Value: "test", HasParsed: true},
		SourceProfile:     &meta.InputParam{Value: "test", HasParsed: true},
		XAuthTokenWithCli: &meta.InputParam{Value: "test", HasParsed: true},
	}
	testProfile := &Profile{}
	err := SetConfigKeyAndNonce(testProfile)
	if err != nil {
		return
	}
	err = setAuthParam(testParams, testProfile)
	assert.Nil(t, err)

	testParams = meta.InputParams{
		AccessKey:    &meta.InputParam{Value: "test", HasParsed: true},
		SecretKey:    &meta.InputParam{Value: "test", HasParsed: true},
		ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
	}
	testProfile.AccessKeyId = "ak"
	err = setAuthParam(testParams, testProfile)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR,
		AccessKeyWithCli, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))))
}

func TestSetAgAuthParam(t *testing.T) {
	testParam := meta.InputParams{
		AgDomainId:    &meta.InputParam{Value: "test", HasParsed: true},
		AgDomainName:  &meta.InputParam{Value: "test", HasParsed: true},
		AgName:        &meta.InputParam{Value: "test", HasParsed: true},
		SourceProfile: &meta.InputParam{Value: "test", HasParsed: true},
	}
	agProfile := &Profile{}
	setAgAuthParam(testParam, agProfile)
	for _, value := range []string{agProfile.AgencyDomainId, agProfile.AgencyDomainName, agProfile.AgencyName, agProfile.SourceProfile} {
		assert.Equal(t, "test", value)
	}
}

func TestSetAKSKAuthParam(t *testing.T) {
	testParam := meta.InputParams{
		AccessKeyWithCli:     &meta.InputParam{Value: "test", HasParsed: true},
		SecretKeyWithCli:     &meta.InputParam{Value: "test", HasParsed: true},
		SecurityTokenWithCli: &meta.InputParam{Value: "test", HasParsed: true},
	}
	akSkProfile := &Profile{}
	err := SetConfigKeyAndNonce(akSkProfile)
	if err != nil {
		return
	}
	err = SetAKSKAuthParam(testParam, akSkProfile)
	assert.Nil(t, err)
	aK, err := akSkProfile.GetEncryptAccessKeyId()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test", string(aK))
	delete(testParam, AccessKeyWithCli)
	delete(testParam, SecretKeyWithCli)
	testParam[SecurityTokenWithCli] = &meta.InputParam{Value: "test1", HasParsed: true}
	err = SetAKSKAuthParam(testParam, akSkProfile)
	assert.Nil(t, err)
	sT, err := akSkProfile.GetEncryptSecurityToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test", string(sT))
}

func TestWriteConfigureFileToLocal(t *testing.T) {
	err := writeConfigureFileToLocal(filepath.Join(meta.RootPath, "test.txt"), []byte("testBytes"), 0600)
	assert.Nil(t, err)
	util.RemovePath(filepath.Join(meta.RootPath, "test.txt"))
}

func TestHandleErrorForWriteConfFile(t *testing.T) {
	err := handleErrorForWriteConfFile(nil)
	assert.Nil(t, err)

	err = handleErrorForWriteConfFile(os.ErrPermission)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_OTHER_FILE_DIR_PERMISSION_ERROR, meta.RootPath)))

	err = handleErrorForWriteConfFile(os.ErrNotExist)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR, meta.RootPath)))

	err = handleErrorForWriteConfFile(errors.New(util.NoSpaceToWritStr))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR, meta.RootPath)))

	err = handleErrorForWriteConfFile(errors.New("error"))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR, "error")))
}

func TestHandleWriteErrorForSaveConf(t *testing.T) {
	err := handleWriteErrorForSaveConf(nil)
	assert.Nil(t, err)

	err = handleWriteErrorForSaveConf(os.ErrPermission)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR, meta.ConfigPath)))

	err = handleWriteErrorForSaveConf(os.ErrNotExist)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR, meta.ConfigPath)))

	err = handleWriteErrorForSaveConf(errors.New(util.NoSpaceToWritStr))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR, meta.ConfigPath)))

	err = handleWriteErrorForSaveConf(errors.New("error"))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR, "error")))
}

func TestSetConfigure(t *testing.T) {
	profileName := "testSetConfigure"
	paramMap := meta.InputParams{
		ProfileField:    &meta.InputParam{Value: profileName, HasParsed: true},
		Mode:            &meta.InputParam{Value: "AKSK", HasParsed: true},
		AccessKey:       &meta.InputParam{Value: "TestAK", HasParsed: true},
		SecretKey:       &meta.InputParam{Value: "TestSK", HasParsed: true},
		Region:          &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		SystemProjectId: &meta.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	conf := &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	SetConfigure(conf, paramMap)
	profile, isProfileExist := conf.Configuration.GetProfile(profileName)
	assert.Equal(t, profileName, profile.ProfileName)
	assert.True(t, isProfileExist)
	conf.Configuration.deleteProfile(profileName)

	conf = &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)
	paramMap[CustomFlag] = &meta.InputParam{Value: util.TrueStr, HasParsed: true}
	SetConfigure(conf, paramMap)
	assert.False(t, util.IsPathExist(meta.ConfigPath))

	temp := util.InteractiveMode
	util.InteractiveMode = true
	SetConfigure(conf, paramMap)
	assert.False(t, util.IsPathExist(meta.ConfigPath))
	util.InteractiveMode = temp
}

func TestSetConfigureContent(t *testing.T) {
	if util.CheckCloudShell() {
		util.IsMutual = true
	}
	defaultProfile, paramMap := getProfileAndParamMapForTest(DefaultProfile, []byte("TESTACCESSKEYVALUE01"), []byte("testSecretAccessKeyValueOfNormalLength01"))
	configuration := getConfigurationWithProfileForTest(DefaultProfile, defaultProfile)
	conf := &Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	// 创建一个含有default profile的configuration
	err := SetProfileContent(conf, paramMap)
	assert.Nil(t, err)
	config, err := GetConfiguration()
	assert.Nil(t, err)
	configuration.CryptKey = config.CryptKey
	configuration.Crypter = config.Crypter
	configuration.Nonce = config.Nonce
	configuration.AgreePrivacy = util.FalseStr
	cryptData, _ := util.AesEncrypt([]byte(defaultProfile.AccessKeyId), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
	defaultProfile.AccessKeyId = base64Encode(cryptData)
	cryptData, _ = util.AesEncrypt([]byte(defaultProfile.SecretAccessKey), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
	defaultProfile.SecretAccessKey = base64Encode(cryptData)
	defaultProfile.SkipSecureVerify = util.TrueStr
	configuration.modifyProfile(defaultProfile)
	assert.Equal(t, configuration, config)

	// 新增一个test profile
	testProfile, paramMap := getProfileAndParamMapForTest("test", []byte("TESTACCESSKEYVALUE01"), []byte("testSecretAccessKeyValueOfNormalLength01"))
	configuration.Profiles = append(configuration.Profiles, testProfile)
	configuration.CurrentProfile = "test"
	err = SetProfileContent(conf, paramMap)
	assert.Nil(t, err)
	config, err = GetConfiguration()
	assert.Nil(t, err)
	cryptData, _ = util.AesEncrypt([]byte(testProfile.AccessKeyId), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
	testProfile.AccessKeyId = base64Encode(cryptData)
	cryptData, _ = util.AesEncrypt([]byte(testProfile.SecretAccessKey), []byte(config.Crypter), []byte(config.Nonce), util.GCM)
	testProfile.SecretAccessKey = base64Encode(cryptData)
	configuration.modifyProfile(testProfile)
	assert.Equal(t, configuration, config)
	util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
}

func TestCheckNewSet(t *testing.T) {
	paramMap := meta.InputParams{}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR)))

	paramMap[AgDomainId] = &meta.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true}
	err = checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))

	paramMap[AgName] = &meta.InputParam{Value: "test", HasParsed: true}
	paramMap[SourceProfile] = &meta.InputParam{Value: "test", HasParsed: true}
	err = checkNewSet(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, string(meta.Agency), paramMap[ModeWithCli].Value)

	delete(paramMap, ModeWithCli)
	delete(paramMap, AgDomainId)
	delete(paramMap, AgName)
	delete(paramMap, SourceProfile)
	paramMap[Mode] = &meta.InputParam{Value: string(meta.Agency), HasParsed: true}
	err = checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.Agency), AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))

	delete(paramMap, Mode)
	paramMap[AccessKeyWithCli] = &meta.InputParam{Value: "TestAK", HasParsed: true}
	err = checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AccessKeyWithCli+util.Comma+SecretKeyWithCli)))

	paramMap[SecretKeyWithCli] = &meta.InputParam{Value: "TestSK", HasParsed: true}
	err = checkNewSet(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, string(meta.AkSk), paramMap[ModeWithCli].Value)

	delete(paramMap, ModeWithCli)
	delete(paramMap, AccessKeyWithCli)
	delete(paramMap, SecretKeyWithCli)
	paramMap[Mode] = &meta.InputParam{Value: string(meta.AkSk), HasParsed: true}
	err = checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli)))

	delete(paramMap, Mode)
	paramMap[XAuthTokenWithCli] = &meta.InputParam{Value: "TestToken", HasParsed: true}
	err = checkNewSet(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, string(meta.XAuthToken), paramMap[ModeWithCli].Value)

	delete(paramMap, XAuthTokenWithCli)
	err = checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), XAuthTokenWithCli)))

	paramMap = meta.InputParams{ModeWithCli: &meta.InputParam{Value: string(meta.EcsAgency), HasParsed: true}}
	err = checkNewSet(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, string(meta.EcsAgency), paramMap[ModeWithCli].Value)
}

func TestSetConfigKeyAndNonce(t *testing.T) {
	akSkProfile := &Profile{}
	err := SetConfigKeyAndNonce(akSkProfile)
	if err != nil {
		return
	}
	err = akSkProfile.SetEncryptAkAndSk(AccessKeyWithCli, SecretKeyWithCli, []byte("test"), []byte("test"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
}

func TestCheckOldAksk(t *testing.T) {
	conf, err := CreateConfiguration()
	assert.Nil(t, err)
	profile := Profile{ProfileName: DefaultProfile}
	profile.config = conf
	err = profile.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDNUM01"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = checkOldAkSk([]byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"), &profile)
	assert.Nil(t, err)
	err = checkOldAkSk([]byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"), &profile)
	assert.Nil(t, err)
	err = checkOldAkSk([]byte("TEST"), []byte("testSecretAccessKeyIdValueOfNormalLength"), &profile)
	assert.Nil(t, err)
}

func TestModifyAndSaveConfiguration(t *testing.T) {
	conf, err := CreateConfiguration()
	assert.Nil(t, err)
	conf.CurrentProfile = "test"
	paramMap[Lang] = &meta.InputParam{Value: util.LangEn}
	err = ModifyAndSaveConfiguration(conf, util.NullString, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)

	paramMap[Lang] = &meta.InputParam{Value: util.LangCn}
	paramMap[Mode] = &meta.InputParam{Value: "test"}
	err = ModifyAndSaveConfiguration(conf, DefaultProfile, paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, Mode, util.BracketSliceToString(ModeList))))

	paramMap[AgName] = &meta.InputParam{Value: "test"}
	err = ModifyProfile(conf, DefaultProfile, paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))
	delete(paramMap, Lang)
	delete(paramMap, AgName)
	paramMap[Mode] = &meta.InputParam{Value: string(meta.AkSk), HasParsed: true}
}

func TestModifyCommonConfig(t *testing.T) {
	configuration := &Configuration{}
	paramMap := meta.InputParams{Offline: &meta.InputParam{Value: util.FalseStr}}
	ModifyCommonConfig(configuration, paramMap)
	assert.Equal(t, util.FalseStr, configuration.Offline)
	assert.Len(t, paramMap, 0)
	paramMap = meta.InputParams{AgreePrivacyStatement: &meta.InputParam{Value: util.FalseStr}}
	ModifyCommonConfig(configuration, paramMap)
	assert.Equal(t, util.FalseStr, configuration.AgreePrivacy)
	assert.Len(t, paramMap, 0)
}

func TestSetProfileValue(t *testing.T) {
	config, err := CreateConfiguration()
	assert.Nil(t, err)
	profile := Profile{config: config, AccessKeyId: "ak"}
	err = setProfileValue(meta.InputParams{Mode: &meta.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, Mode, util.BracketSliceToString(ModeList))))

	err = setProfileValue(meta.InputParams{AccessKey: &meta.InputParam{Value: "test"}, SecretKey: &meta.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR,
		AccessKeyWithCli, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))))

	err = setProfileValue(meta.InputParams{RetryCount: &meta.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	err = setProfileValue(meta.InputParams{SkipSecureVerify: &meta.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, SkipSecureVerify, util.BracketSliceToString(BoolValueList))))

	err = setProfileValue(meta.InputParams{ReadTimeout: &meta.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ReadTimeout)))

	err = setProfileValue(meta.InputParams{ConnectTimeout: &meta.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ConnectTimeout)))

	err = setProfileValue(meta.InputParams{SystemProjectId: &meta.InputParam{Value: "forTestTooLongProjectIdOrDomainId"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, SystemProjectId, util.GetSupportUrl(util.AuthSupport))))

	err = setProfileValue(meta.InputParams{DomainId: &meta.InputParam{Value: "forTestTooLongProjectIdOrDomainId"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_NOT_AKSK_DOMAINID_ERROR, DomainId, string(profile.AuthMode))))

	err = setProfileValue(meta.InputParams{DomainId: &meta.InputParam{Value: "forTestTooLongProjectIdOrDomainId"}, Mode: &meta.InputParam{Value: string(meta.AkSk)}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, DomainId, util.GetSupportUrl(util.AuthSupport))))

	profile.AccessKeyId = util.NullString
	err = setProfileValue(paramMap, &profile)
	assert.Nil(t, err)
}
