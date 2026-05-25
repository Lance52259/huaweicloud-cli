// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"os"
	"strings"
	"testing"
)

var defaultParamMap = common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
	RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
	AccessKeyOldParam: &common.InputParam{Value: "TestAK", HasParsed: true},
	SecretKeyOldParam: &common.InputParam{Value: "TestSK", HasParsed: true}}

func TestGetConfiguration_conf(t *testing.T) {
	conf := &Conf{}
	err := conf.GetConfigurationErr()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Nil(t, conf.Configuration)

	conf.GetErr = errors.New("test error")
	err = conf.GetConfigurationErr()
	util.EqualError(t, err, "test error")
	assert.Nil(t, conf.Configuration)
}

func TestGetProfileByConf(t *testing.T) {
	conf := &Conf{}
	err := conf.GetProfileByConf("test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	err = conf.GetProfileByConf("test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	c, err := createConfigurationForTest(util.TrueStr, defaultParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{Configuration: c}
	err = conf.GetProfileByConf(DefaultStr)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, DefaultStr)))

	err = conf.GetProfileByConf(util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, "test", conf.CustomProfile.ProfileName)
	util.RemovePath(common.ConfigPath, common.RootFolderPath, common.CipherFilePath)
}

func TestLoadCurrentProfile(t *testing.T) {
	conf := &Conf{}
	err := conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	newConfig, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.Configuration = newConfig
	conf.GetErr = nil
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))

	newConfig.CurrentProfile = "test"
	newProfile := Profile{ProfileName: "test", XAuthToken: "1", AuthMode: common.XAuthToken}
	newConfig.Profiles = append(newConfig.Profiles, newProfile)

	err = conf.LoadCurrentProfile()
	assert.Nil(t, err)

	conf.Configuration.CurrentProfile = DefaultStr
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, DefaultStr, util.CliShortName)))
}

func TestGetSsoProfile(t *testing.T) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, util.CliShortName))}
	p, err := conf.BuildSsoProfile(paramMap, Login)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Nil(t, p)

	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	p, err = conf.BuildSsoProfile(paramMap, Login)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))
	assert.Nil(t, p)

	paramMap = common.InputParams{}
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	p, err = conf.BuildSsoProfile(paramMap, Login)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "EOF")
	}
	assert.Nil(t, p)

	conf.GetErr = nil
	p, err = conf.BuildSsoProfile(paramMap, Login)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "EOF")
	}
	assert.Nil(t, p)
}

func TestSetConfigure(t *testing.T) {
	profileName := "testSetConfigure"
	paramMap := common.InputParams{
		ProfileOldParam:   &common.InputParam{Value: profileName, HasParsed: true},
		ModeOldParam:      &common.InputParam{Value: string(common.AkSk), HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TestAK", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "TestSK", HasParsed: true},
		RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
		ProjectIdOldParam: &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	conf.SetConfigure(paramMap)
	profile, isProfileExist := conf.Configuration.GetProfile(profileName)
	assert.Equal(t, profileName, profile.ProfileName)
	assert.True(t, isProfileExist)
	util.RemovePath(common.RootFolderPath, common.CipherFilePath, common.ConfigPath)
}

func TestSetConfigure_CustomParam(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	paramMap := common.InputParams{CustomOldParam: &common.InputParam{Value: util.TrueStr, HasParsed: true}}
	conf.SetConfigure(paramMap)
	assert.False(t, util.IsPathExist(common.ConfigPath))
}

func TestSetConfigure_InteractiveModeTrue(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	util.InteractiveMode = true
	paramMap := common.InputParams{CustomOldParam: &common.InputParam{Value: util.TrueStr, HasParsed: true}}
	conf.SetConfigure(paramMap)
	assert.False(t, util.IsPathExist(common.ConfigPath))
	util.InteractiveMode = false
}

func TestSetProfileContent_Agency(t *testing.T) {
	paramMap := common.InputParams{
		ModeParam:   &common.InputParam{Value: string(common.Agency), HasParsed: true},
		RegionParam: &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AgDomainId:  &common.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true},
		AgName:      &common.InputParam{Value: "testB", HasParsed: true}, SourceProfile: &common.InputParam{Value: "testC", HasParsed: true},
		ProjectIdParam: &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}

	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err := conf.setProfileContent(paramMap)
	assert.Nil(t, err)
	util.RemovePath(common.RootFolderPath, common.CipherFilePath, common.ConfigPath)
}

func TestSetProfileContent(t *testing.T) {
	if util.CheckCloudShell() {
		util.IsMutual = true
	}
	conf := &Conf{GetErr: util.UseTagError("test err")}
	err := conf.setProfileContent(nil)
	util.EqualError(t, err, fmt.Sprint(util.UseError, "test err"))

	akSkParamMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: DefaultStr, HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "testSecretAccessKeyValueOfNormalLength01", HasParsed: true}}
	newC, p, err := getConfigurationAndOriginProfileForTest(akSkParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	// 创建一个含有default profile的configuration
	err = conf.setProfileContent(akSkParamMap)
	assert.Nil(t, err)
	conf = &Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	newC.CryptKey = conf.Configuration.CryptKey
	newC.Crypter = conf.Configuration.Crypter
	newC.Nonce = conf.Configuration.Nonce
	newC.AgreePrivacy = util.FalseStr
	cryptData, _ := util.GetDeaEncryptor(conf.Configuration.LocalDea).Encrypt([]byte(p.AccessKeyId),
		[]byte(conf.Configuration.Crypter), []byte(conf.Configuration.Nonce))
	p.AccessKeyId = base64Encode(cryptData)
	cryptData, _ = util.GetDeaEncryptor(conf.Configuration.LocalDea).Encrypt([]byte(p.SecretAccessKey),
		[]byte(conf.Configuration.Crypter), []byte(conf.Configuration.Nonce))
	p.SecretAccessKey = base64Encode(cryptData)
	p.SkipSecureVerify = util.TrueStr
	newC.addProfile(p)
	assert.Equal(t, newC, conf.Configuration)
	assert.False(t, util.IsMutual)

	// 新增一个test profile
	akSkParamMap[ProfileOldParam].Value = "test"
	err = conf.setProfileContent(akSkParamMap)
	assert.Nil(t, err)
	conf.GetLocalConfiguration()
	assert.Nil(t, err)
	if !assert.Len(t, conf.Configuration.Profiles, 2) {
		return
	}
	assert.Equal(t, conf.Configuration.Profiles[0].AccessKeyId, conf.Configuration.Profiles[1].AccessKeyId)
	assert.Equal(t, conf.Configuration.Profiles[0].SecretAccessKey, conf.Configuration.Profiles[1].SecretAccessKey)
	util.RemovePath(common.ConfigPath, common.RootFolderPath, common.CipherFilePath)
}

func TestDeleteConfigure_OneProfile(t *testing.T) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: DefaultStr, HasParsed: true},
		XAuthTokenParam: &common.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err := conf.setProfileContent(paramMap)
	assert.Nil(t, err)
	conf.GetErr = util.UseTagError("test")
	deleteMap := common.InputParams{}
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(common.ConfigPath))
	conf.GetErr = nil
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(common.ConfigPath))
	deleteMap = common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true}}
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(common.ConfigPath))

	deleteMap[ProfileOldParam].Value = DefaultStr
	err = os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(common.ConfigPath))
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)

	deleteMap[CustomKeyOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(common.ConfigPath))

	delete(deleteMap, CustomKeyOldParam)
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(common.ConfigPath))
	assert.Equal(t, util.NullString, conf.Configuration.CurrentProfile)
	assert.Len(t, conf.Configuration.Profiles, 0)
	util.RemovePath(common.ConfigPath, common.RootFolderPath, common.CipherFilePath)
}

func TestDeleteConfigure_MultipleProfiles(t *testing.T) {
	akSkParamMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: DefaultStr, HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "testSecretAccessKeyValueOfNormalLength01", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err := conf.setProfileContent(akSkParamMap)
	assert.Nil(t, err)
	inputParams := buildConfigParamMap()
	err = conf.setProfileContent(inputParams)
	assert.Nil(t, err)
	_, testProfile, err := getConfigurationAndOriginProfileForTest(inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	deleteMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: DefaultStr, HasParsed: true}}
	conf.DeleteConfigure(deleteMap)
	conf = &Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	cryptData, _ := util.GetDeaEncryptor(conf.Configuration.LocalDea).Encrypt([]byte(testProfile.AccessKeyId),
		[]byte(conf.Configuration.Crypter), []byte(conf.Configuration.Nonce))
	testProfile.AccessKeyId = base64Encode(cryptData)
	cryptData, _ = util.GetDeaEncryptor(conf.Configuration.LocalDea).Encrypt([]byte(testProfile.SecretAccessKey),
		[]byte(conf.Configuration.Crypter), []byte(conf.Configuration.Nonce))
	testProfile.SecretAccessKey = base64Encode(cryptData)
	testProfile.ConnectTimeout = 5
	testProfile.ReadTimeout = 10
	testProfile.SkipSecureVerify = util.TrueStr
	if assert.Len(t, conf.Configuration.Profiles, 1) {
		assert.Equal(t, conf.Configuration.Profiles[0], testProfile)
	}
	util.RemovePath(common.ConfigPath, common.RootFolderPath, common.CipherFilePath)
}

func TestShowConfigure(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	params := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true}}
	conf.ShowConfigure(params, write)
	assert.Equal(t, util.NullString, write.String())

	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{Configuration: c}
	conf.ShowConfigure(params, write)
	assert.Equal(t, util.NullString, write.String())

	err = ModifyProfile(c, "test", defaultParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{Configuration: c}
	conf.ShowConfigure(params, write)
	except := `{
  "name": "test",
  "mode": "AKSK",
  "accessKeyId": "T****K",
  "secretAccessKey": "****",
  "securityToken": "",
  "region": "cn-north-7",
  "projectId": "",
  "domainId": "",
  "skipSecureVerify": "true",
  "readTimeout": 10,
  "connectTimeout": 5,
  "retryCount": 0
}
`
	assert.Equal(t, except, write.String())
	write.Reset()
}

func TestListConfigure_NotExist(t *testing.T) {
	listParam := common.InputParams{}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	conf.ListConfigure(listParam, write)
	assert.Equal(t, util.NullString, write.String())
}

func TestListConfigure_Custom(t *testing.T) {
	c, err := createConfigurationAndAddCustomParamForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: c}
	listParam := common.InputParams{CustomOldParam: &common.InputParam{Value: util.TrueStr, HasParsed: true}}
	conf.ListConfigure(listParam, write)
	except := `{
  "current": "testCustom",
  "profiles": [
    {
      "name": "testCustom",
      "custom": {
        "aa": {
          "value": "****",
          "isEncrypted": true
        },
        "bb": {
          "value": "testB",
          "isEncrypted": false
        }
      }
    }
  ]
}
`
	assert.Equal(t, except, write.String())
	write.Reset()
}

func TestListConfigure_Cn(t *testing.T) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
		RegionOldParam: &common.InputParam{Value: "cn-north-7", HasParsed: true}, XAuthTokenParam: &common.InputParam{Value: "TestTK", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TestAK", HasParsed: true}, SecretKeyOldParam: &common.InputParam{Value: "TestSK", HasParsed: true}}
	c, err := createConfigurationForTest(util.TrueStr, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: c}
	conf.ListConfigure(common.InputParams{}, write)
	except := `{
  "localDea": "intl",
  "authEncrypt": "true",
  "language": "` + util.GetOsLang() + `",
  "offline": "false",
  "agreePrivacy": "false",
  "warning": "true",
  "current": "test",
  "profiles": [
    {
      "name": "test",
      "mode": "AKSK",
      "accessKeyId": "T****K",
      "secretAccessKey": "****",
      "securityToken": "",
      "xAuthToken": "****",
      "region": "cn-north-7",
      "projectId": "",
      "domainId": "",
      "skipSecureVerify": "true",
      "readTimeout": 10,
      "connectTimeout": 5,
      "retryCount": 0
    }
  ]
}
`
	assert.Equal(t, except, write.String())
	write.Reset()
	util.Station = "g42"
	conf.Configuration, err = createConfigurationForTest(util.TrueStr, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.ListConfigure(common.InputParams{}, write)
	assert.Equal(t, strings.ReplaceAll(except, `"localDea": "intl",`+util.NewlineSeparator+util.SpaceStr, util.NullString), write.String())
	write.Reset()
	util.Station = "cn"
}

func TestCheckConfigureFormat(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	conf.CheckConfigureFormat()
	assert.True(t, true)
	configuration, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.GetErr = nil
	conf.Configuration = configuration
	conf.CheckConfigureFormat()
	util.RemovePath(common.ConfigPath, common.CipherFilePath, common.RootFolderPath)
}

func TestGetConfigurationByFile(t *testing.T) {
	util.RemovePath(common.ConfigPath)
	conf := &Conf{}
	conf.GetLocalConfiguration()
	util.EqualError(t, conf.GetErr, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Equal(t, &configuration{}, conf.Configuration)
	conf.CreateConfiguration()
	if conf.GetErr != nil {
		return
	}
	conf.Configuration.Warning = util.NullString
	paramMap := common.InputParams{RegionOldParam: &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TestAK", HasParsed: true}, SecretKeyOldParam: &common.InputParam{Value: "TestSK", HasParsed: true}}
	err := ModifyAndSaveConfiguration(conf.Configuration, "test", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.Station = "test"
	conf = &Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	assert.Equal(t, "test", conf.Configuration.CurrentProfile)
	util.Station = "cn"
	util.RemovePath(common.CipherFilePath, common.ConfigPath, common.RootFolderPath)
}

func TestCreateConfiguration(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	exceptConfiguration := &configuration{
		LocalDea:     util.IntlDea,
		Language:     util.GetOsLang(),
		Offline:      util.FalseStr,
		AgreePrivacy: util.FalseStr,
		AuthEncrypt:  util.TrueStr,
		Warning:      util.TrueStr,
	}
	exceptConfiguration.CryptKey = c.CryptKey
	exceptConfiguration.Crypter = c.Crypter
	exceptConfiguration.Nonce = c.Nonce
	assert.Equal(t, exceptConfiguration, c)
}
