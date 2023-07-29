// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

func TestSetLanguage(t *testing.T) {
	conf := configuration{}
	conf.setLanguage(util.LangEn)
	assert.Equal(t, util.LangEn, conf.Language)
}

func TestSetOffline(t *testing.T) {
	conf := configuration{}
	conf.setOffline(util.TrueStr)
	assert.Equal(t, util.TrueStr, conf.Offline)
}

func TestSetCurrentProfile(t *testing.T) {
	conf := configuration{}
	conf.setCurrentProfile(DefaultProfile)
	assert.Equal(t, DefaultProfile, conf.CurrentProfile)
}

func TestSetAgreePrivacy_configure(t *testing.T) {
	conf := configuration{AgreePrivacy: util.TrueStr}
	conf.setAgreePrivacy(util.FalseStr)
	assert.Equal(t, util.FalseStr, conf.AgreePrivacy)
	conf.setAgreePrivacy(util.TrueStr)
	assert.Equal(t, util.TrueStr, conf.AgreePrivacy)
}

func TestSetWarning(t *testing.T) {
	conf := configuration{Warning: util.TrueStr}
	conf.setWarning(util.FalseStr)
	assert.Equal(t, util.FalseStr, conf.Warning)
	conf.setWarning(util.TrueStr)
	assert.Equal(t, util.TrueStr, conf.Warning)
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
	var testParams meta.InputParams
	for _, dea := range util.GetSupportDea() {
		testParams = meta.InputParams{
			AgDomainId:        &meta.InputParam{Value: "test", HasParsed: true},
			AgDomainName:      &meta.InputParam{Value: "test", HasParsed: true},
			AgName:            &meta.InputParam{Value: "test", HasParsed: true},
			SourceProfile:     &meta.InputParam{Value: "test", HasParsed: true},
			XAuthTokenWithCli: &meta.InputParam{Value: "test", HasParsed: true},
		}
		testProfile := &Profile{}
		err := testProfile.SetKeyAndNonceByDea(dea)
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
			AccessKeyWithCli, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))))
	}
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
	var testParam meta.InputParams
	for _, dea := range util.GetSupportDea() {
		testParam = meta.InputParams{
			AccessKeyWithCli:     &meta.InputParam{Value: "test", HasParsed: true},
			SecretKeyWithCli:     &meta.InputParam{Value: "test", HasParsed: true},
			SecurityTokenWithCli: &meta.InputParam{Value: "test", HasParsed: true},
		}
		akSkProfile := &Profile{}
		err := akSkProfile.SetKeyAndNonceByDea(dea)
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
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	SetConfigure(conf, paramMap)
	profile, isProfileExist := conf.Configuration.GetProfile(profileName)
	assert.Equal(t, profileName, profile.ProfileName)
	assert.True(t, isProfileExist)
	conf.Configuration.deleteProfile(profileName)

	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	util.RemovePath(meta.RootFolderPath, meta.CipherFilePath, meta.ConfigPath)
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
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: DefaultProfile, HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "testSecretAccessKeyValueOfNormalLength01", HasParsed: true}}
	newC, p, err := getConfigurationAndOriginProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	// 创建一个含有default profile的configuration
	err = SetProfileContent(conf, paramMap)
	assert.Nil(t, err)
	c, err := GetConfiguration()
	assert.Nil(t, err)
	newC.CryptKey = c.CryptKey
	newC.Crypter = c.Crypter
	newC.Nonce = c.Nonce
	newC.AgreePrivacy = util.FalseStr
	cryptData, _ := util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte(p.AccessKeyId), []byte(c.Crypter), []byte(c.Nonce))
	p.AccessKeyId = base64Encode(cryptData)
	cryptData, _ = util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte(p.SecretAccessKey), []byte(c.Crypter), []byte(c.Nonce))
	p.SecretAccessKey = base64Encode(cryptData)
	p.SkipSecureVerify = util.TrueStr
	newC.modifyProfile(p)
	assert.Equal(t, newC, c)

	// 新增一个test profile
	paramMap[ProfileField].Value = "test"
	err = SetProfileContent(conf, paramMap)
	assert.Nil(t, err)
	c, err = GetConfiguration()
	assert.Nil(t, err)
	if !assert.Len(t, c.Profiles, 2) {
		return
	}
	assert.Equal(t, c.Profiles[0].AccessKeyId, c.Profiles[1].AccessKeyId)
	assert.Equal(t, c.Profiles[0].SecretAccessKey, c.Profiles[1].SecretAccessKey)
	util.RemovePath(meta.ConfigPath, meta.RootFolderPath, meta.CipherFilePath)
}

func TestCheckNewSet(t *testing.T) {
	paramMap := meta.InputParams{}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR, string(meta.AkSk))))

	paramMap[AgDomainId] = &meta.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true}
	err = checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))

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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AccessKeyWithCli+util.Comma+SecretKeyWithCli)))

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
	defer util.RemovePath(meta.ConfigPath, meta.RootFolderPath, meta.CipherFilePath)

	paramMap[Lang] = &meta.InputParam{Value: util.LangCn}
	paramMap[Mode] = &meta.InputParam{Value: "test"}
	err = ModifyAndSaveConfiguration(conf, DefaultProfile, paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, Mode, util.BracketJoined(ModeListNoPkiToken))))

	util.Station = "europe"
	err = ModifyAndSaveConfiguration(conf, DefaultProfile, paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, Mode, util.BracketJoined(ModeList))))
	util.Station = "cn"

	paramMap[AgName] = &meta.InputParam{Value: "test"}
	err = ModifyProfile(conf, DefaultProfile, paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))
	delete(paramMap, Lang)
	delete(paramMap, AgName)
	paramMap[Mode] = &meta.InputParam{Value: string(meta.AkSk), HasParsed: true}
}

func TestSetLangByInputParam(t *testing.T) {
	c := &configuration{}
	paramMap := meta.InputParams{LangWithCli: &meta.InputParam{Value: util.LangCn, HasParsed: true}}
	c.setLangByInputParam(paramMap)
	assert.Equal(t, util.LangCn, c.Language)
	assert.Len(t, paramMap, 0)
	c = &configuration{}
	c.setLangByInputParam(paramMap)
	assert.Equal(t, util.NullString, c.Language)
}

func TestSetOfflineByInputParam(t *testing.T) {
	c := &configuration{}
	paramMap := meta.InputParams{Offline: &meta.InputParam{Value: util.FalseStr}}
	c.setOfflineByInputParam(paramMap)
	assert.Equal(t, util.FalseStr, c.Offline)
	assert.Len(t, paramMap, 0)

	c = &configuration{}
	c.setOfflineByInputParam(paramMap)
	assert.Equal(t, util.NullString, c.Offline)
}

func TestSetAgreeByInputParam(t *testing.T) {
	c := &configuration{}
	paramMap := meta.InputParams{AgreePrivacyStatement: &meta.InputParam{Value: util.FalseStr}}
	c.setAgreeByInputParam(paramMap)
	assert.Equal(t, util.FalseStr, c.AgreePrivacy)
	assert.Len(t, paramMap, 0)

	c = &configuration{}
	c.setAgreeByInputParam(paramMap)
	assert.Equal(t, util.NullString, c.AgreePrivacy)
}

func TestSetWarningByInputParam(t *testing.T) {
	c := &configuration{}
	paramMap := meta.InputParams{Warning: &meta.InputParam{Value: util.FalseStr}}
	c.setWarningByInputParam(paramMap)
	assert.Equal(t, util.FalseStr, c.Warning)
	assert.Len(t, paramMap, 0)

	c = &configuration{}
	c.setWarningByInputParam(paramMap)
	assert.Equal(t, util.NullString, c.Warning)
}

func TestSetProfileValue(t *testing.T) {
	config, err := CreateConfiguration()
	assert.Nil(t, err)
	profile := Profile{config: config, AccessKeyId: "ak"}
	err = setProfileValue(meta.InputParams{Mode: &meta.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, Mode, util.BracketJoined(ModeListNoPkiToken))))

	util.Station = "ecloud"
	err = setProfileValue(meta.InputParams{Mode: &meta.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, Mode, util.BracketJoined(ModeList))))
	util.Station = "cn"

	err = setProfileValue(meta.InputParams{AccessKey: &meta.InputParam{Value: "test"}, SecretKey: &meta.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR,
		AccessKeyWithCli, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))))

	err = setProfileValue(meta.InputParams{RetryCount: &meta.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	err = setProfileValue(meta.InputParams{SkipSecureVerify: &meta.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, SkipSecureVerify, util.BracketJoined(BoolValueList))))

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

func TestSetProfileContent(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError("test err")}
	paramMap := meta.InputParams{
		ModeWithCli:   &meta.InputParam{Value: string(meta.Agency), HasParsed: true},
		RegionWithCli: &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		AgDomainId:    &meta.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true},
		AgName:        &meta.InputParam{Value: "testB", HasParsed: true}, SourceProfile: &meta.InputParam{Value: "testC", HasParsed: true},
		SystemProjectIdWithCli: &meta.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}
	err := SetProfileContent(conf, paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, "test err"))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err = SetProfileContent(conf, paramMap)
	assert.Nil(t, err)
}

func TestCreateConfigureByParam(t *testing.T) {
	tempStation := util.Station
	util.Station = "cn"
	c, err := createConfigureByParam(meta.InputParams{})
	assert.Nil(t, err)
	assert.NotNil(t, c)

	inputParam := meta.InputParams{LocalDea: &meta.InputParam{Value: util.UnknownDea.String(), HasParsed: true}}
	c, err = createConfigureByParam(inputParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LocalDea, util.BracketJoined(util.GetDeaList()))))

	inputParam = meta.InputParams{LocalDea: &meta.InputParam{Value: util.IntlDea.String(), HasParsed: true}}
	c, err = createConfigureByParam(inputParam)
	assert.Nil(t, err)
	assert.Equal(t, util.IntlDea, c.LocalDea)

	inputParam = meta.InputParams{LocalDea: &meta.InputParam{Value: util.GMDea.String(), HasParsed: true}}
	c, err = createConfigureByParam(inputParam)
	assert.Nil(t, err)
	assert.Equal(t, util.GMDea, c.LocalDea)

	util.Station = "g42"
	c, err = createConfigureByParam(inputParam)
	assert.Nil(t, err)
	assert.Equal(t, util.IntlDea, c.LocalDea)
	util.Station = tempStation
}

func TestSetDeaByInputParam(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap := meta.InputParams{LocalDea: &meta.InputParam{Value: util.GMDea.String(), HasParsed: true}}
	tempStation := util.Station
	util.Station = "g42"
	err = c.setDeaByInputParam(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, LocalDea))))

	util.Station = "cn"
	err = c.setDeaByInputParam(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, util.GMDea, c.LocalDea)
	assert.Len(t, paramMap, 0)

	err = c.setDeaByInputParam(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, util.GMDea, c.LocalDea)
	util.Station = tempStation
}
