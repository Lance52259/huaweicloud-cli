// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"os"
	"strings"
	"testing"
)

var defaultParamMap = meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
	Region:    &meta.InputParam{Value: "cn-north-7", HasParsed: true},
	AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true},
	SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}

func TestGetConfiguration_conf(t *testing.T) {
	conf := &Conf{}
	c, err := conf.GetConfiguration()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Nil(t, c)

	conf.GetErr = errors.New("test error")
	c, err = conf.GetConfiguration()
	util.EqualError(t, err, "test error")
	assert.Nil(t, c)
}

func TestGetProfileByConf(t *testing.T) {
	conf := &Conf{}
	err := conf.GetProfileByConf("test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	err = conf.GetProfileByConf("test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	c, err := createConfigurationForTest(defaultParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{Configuration: c}
	err = conf.GetProfileByConf(DefaultProfile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, DefaultProfile)))

	err = conf.GetProfileByConf(util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, "test", conf.CustomProfile.ProfileName)
	util.RemovePath(meta.ConfigPath, meta.RootFolderPath, meta.CipherFilePath)
}

func TestLoadCurrentProfile(t *testing.T) {
	conf := &Conf{}
	err := conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	newConfig, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.Configuration = newConfig
	conf.GetErr = nil
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))

	newConfig.CurrentProfile = "test"
	newProfile := Profile{ProfileName: "test", XAuthToken: "1", AuthMode: meta.XAuthToken}
	newConfig.Profiles = append(newConfig.Profiles, newProfile)

	err = conf.LoadCurrentProfile()
	assert.Nil(t, err)

	conf.Configuration.CurrentProfile = DefaultProfile
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, DefaultProfile, util.CliShortName)))
}

func TestGetSsoProfile(t *testing.T) {
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, util.CliShortName))}
	p, err := conf.BuildSsoProfile(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Nil(t, p)

	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	p, err = conf.BuildSsoProfile(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))
	assert.Nil(t, p)

	paramMap = meta.InputParams{}
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	p, err = conf.BuildSsoProfile(paramMap)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "EOF")
	}
	assert.Nil(t, p)

	conf.GetErr = nil
	p, err = conf.BuildSsoProfile(paramMap)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "EOF")
	}
	assert.Nil(t, p)
}

func TestSetConfigure(t *testing.T) {
	profileName := "testSetConfigure"
	paramMap := meta.InputParams{
		ProfileField:    &meta.InputParam{Value: profileName, HasParsed: true},
		Mode:            &meta.InputParam{Value: string(meta.AkSk), HasParsed: true},
		AccessKey:       &meta.InputParam{Value: "TestAK", HasParsed: true},
		SecretKey:       &meta.InputParam{Value: "TestSK", HasParsed: true},
		Region:          &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		SystemProjectId: &meta.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	conf.SetConfigure(paramMap)
	profile, isProfileExist := conf.Configuration.GetProfile(profileName)
	assert.Equal(t, profileName, profile.ProfileName)
	assert.True(t, isProfileExist)
	conf.Configuration.deleteProfile(profileName)

	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	util.RemovePath(meta.RootFolderPath, meta.CipherFilePath, meta.ConfigPath)
	paramMap[CustomFlag] = &meta.InputParam{Value: util.TrueStr, HasParsed: true}
	conf.SetConfigure(paramMap)
	assert.False(t, util.IsPathExist(meta.ConfigPath))

	temp := util.InteractiveMode
	util.InteractiveMode = true
	conf.SetConfigure(paramMap)
	assert.False(t, util.IsPathExist(meta.ConfigPath))
	util.InteractiveMode = temp
}

func TestSetProfileContent_Agency(t *testing.T) {
	paramMap := meta.InputParams{
		ModeWithCli:   &meta.InputParam{Value: string(meta.Agency), HasParsed: true},
		RegionWithCli: &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		AgDomainId:    &meta.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true},
		AgName:        &meta.InputParam{Value: "testB", HasParsed: true}, SourceProfile: &meta.InputParam{Value: "testC", HasParsed: true},
		SystemProjectIdWithCli: &meta.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}

	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err := conf.setProfileContent(paramMap)
	assert.Nil(t, err)
}

func TestSetProfileContent(t *testing.T) {
	if util.CheckCloudShell() {
		util.IsMutual = true
	}
	conf := &Conf{GetErr: util.UseTagError("test err")}
	err := conf.setProfileContent(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, "test err"))

	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: DefaultProfile, HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "testSecretAccessKeyValueOfNormalLength01", HasParsed: true}}
	newC, p, err := getConfigurationAndOriginProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	// 创建一个含有default profile的configuration
	err = conf.setProfileContent(paramMap)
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
	assert.False(t, util.IsMutual)

	// 新增一个test profile
	paramMap[ProfileField].Value = "test"
	err = conf.setProfileContent(paramMap)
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

func TestDeleteConfigure_OneProfile(t *testing.T) {
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: DefaultProfile, HasParsed: true},
		XAuthTokenWithCli: &meta.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err := conf.setProfileContent(paramMap)
	assert.Nil(t, err)
	conf.GetErr = util.UseTagError("test")
	deleteMap := meta.InputParams{}
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	conf.GetErr = nil
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	deleteMap = meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true}}
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))

	deleteMap[ProfileField].Value = DefaultProfile
	err = os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)

	deleteMap[CustomKey] = &meta.InputParam{Value: "test", HasParsed: true}
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))

	delete(deleteMap, CustomKey)
	conf.DeleteConfigure(deleteMap)
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	assert.Equal(t, util.NullString, conf.Configuration.CurrentProfile)
	assert.Len(t, conf.Configuration.Profiles, 0)
}

func TestDeleteConfigure_MultipleProfiles(t *testing.T) {
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: DefaultProfile, HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "testSecretAccessKeyValueOfNormalLength01", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err := conf.setProfileContent(paramMap)
	assert.Nil(t, err)
	paramMap[ProfileField].Value = "test"
	err = conf.setProfileContent(paramMap)
	assert.Nil(t, err)
	_, testProfile, err := getConfigurationAndOriginProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	deleteMap := meta.InputParams{ProfileField: &meta.InputParam{Value: DefaultProfile, HasParsed: true}}
	conf.DeleteConfigure(deleteMap)
	c, err := GetConfiguration()
	assert.Nil(t, err)
	cryptData, _ := util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte(testProfile.AccessKeyId), []byte(c.Crypter), []byte(c.Nonce))
	testProfile.AccessKeyId = base64Encode(cryptData)
	cryptData, _ = util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte(testProfile.SecretAccessKey), []byte(c.Crypter), []byte(c.Nonce))
	testProfile.SecretAccessKey = base64Encode(cryptData)
	testProfile.ConnectTimeout = 5
	testProfile.ReadTimeout = 10
	testProfile.SkipSecureVerify = util.TrueStr
	if assert.Len(t, c.Profiles, 1) {
		assert.Equal(t, c.Profiles[0], testProfile)
	}
	util.RemovePath(meta.ConfigPath, meta.RootFolderPath, meta.CipherFilePath)
}

func TestShowConfigure(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	params := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true}}
	conf.ShowConfigure(params, write)
	assert.Equal(t, util.NullString, write.String())

	c, err := CreateConfiguration()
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
	listParam := meta.InputParams{}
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
	listParam := meta.InputParams{CustomFlag: &meta.InputParam{Value: util.TrueStr, HasParsed: true}}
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
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		Region: &meta.InputParam{Value: "cn-north-7", HasParsed: true}, XAuthTokenWithCli: &meta.InputParam{Value: "TestTK", HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true}, SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}
	c, err := createConfigurationForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: c}
	conf.ListConfigure(meta.InputParams{}, write)
	except := `{
  "localDea": "intl",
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
	conf.Configuration, err = createConfigurationForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.ListConfigure(meta.InputParams{}, write)
	assert.Equal(t, strings.ReplaceAll(except, "\"localDea\": \"intl\",\n  ", util.NullString), write.String())
	write.Reset()
	util.Station = "cn"
}

func TestCheckConfigureFormat(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	conf.CheckConfigureFormat()
	assert.True(t, true)
	configuration, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.GetErr = nil
	conf.Configuration = configuration
	conf.CheckConfigureFormat()
	util.RemovePath(meta.ConfigPath, meta.CipherFilePath, meta.RootFolderPath)
}
