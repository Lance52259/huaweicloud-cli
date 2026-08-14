// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

var defaultParamMap = common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true},
	RegionOldParam:    &common.InputParam{Value: "cn-north-7", HasParsed: true},
	AccessKeyOldParam: &common.InputParam{Value: "TestAK", HasParsed: true},
	SecretKeyOldParam: &common.InputParam{Value: "TestSK", HasParsed: true}}

// TestGetConfiguration_conf 验证 GetConfigurationErr 在配置不存在和自定义错误时的返回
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

// TestGetProfileByConf 验证 GetProfileByConf 在配置不存在、profile 不存在和空 profile 名时的行为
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
	util.RemovePath(common.ConfigPath)
}

// TestLoadCurrentProfile 验证 LoadCurrentProfile 在配置不存在、无 profile、正常加载和 default profile 缺失时的行为
func TestLoadCurrentProfile(t *testing.T) {
	conf := &Conf{}
	err := conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	newConfig, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.Configuration = newConfig
	conf.GetErr = nil
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))

	newConfig.CurrentProfile = "test"
	newProfile := Profile{ProfileName: "test", XAuthToken: SecureBytes("1"), AuthMode: common.XAuthToken}
	newConfig.Profiles = append(newConfig.Profiles, newProfile)

	err = conf.LoadCurrentProfile()
	assert.Nil(t, err)

	conf.Configuration.CurrentProfile = DefaultStr
	err = conf.LoadCurrentProfile()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, DefaultStr, util.CliShortName)))
}

// TestGetSsoProfile 验证 BuildSsoProfile 在各种错误条件下返回正确错误和 nil profile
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

// TestSetConfigure 验证 SetConfigure 创建新配置并设置 AKSK 模式 profile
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
	util.RemovePath(common.ConfigPath)
}

// TestSetConfigure_CustomParam 验证 SetConfigure 在仅传入 custom 参数时不创建配置文件
func TestSetConfigure_CustomParam(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	paramMap := common.InputParams{CustomOldParam: &common.InputParam{Value: util.TrueStr, HasParsed: true}}
	conf.SetConfigure(paramMap)
	assert.False(t, util.IsPathExist(common.ConfigPath))
}

// TestSetConfigure_InteractiveModeTrue 验证 SetConfigure 在交互模式下仅传入 custom 参数时不创建配置文件
func TestSetConfigure_InteractiveModeTrue(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	util.InteractiveMode = true
	paramMap := common.InputParams{CustomOldParam: &common.InputParam{Value: util.TrueStr, HasParsed: true}}
	conf.SetConfigure(paramMap)
	assert.False(t, util.IsPathExist(common.ConfigPath))
	util.InteractiveMode = false
}

// TestSetProfileContent_Agency 验证 setProfileContent 设置 agency 模式 profile 的参数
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
	util.RemovePath(common.ConfigPath)
}

// TestSetProfileContent 验证 setProfileContent 创建 V2 加密 profile 并追加第二个 profile 后 AK/SK 一致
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
	newC.Crypter = conf.Configuration.Crypter
	newC.v2CryptKey = conf.Configuration.v2CryptKey
	newC.v2Algorithm = conf.Configuration.v2Algorithm
	newC.ConfigVersion = conf.Configuration.ConfigVersion
	newC.MasterKeySource = conf.Configuration.MasterKeySource
	newC.EncryptAlgorithm = conf.Configuration.EncryptAlgorithm
	newC.AgreePrivacy = util.FalseStr
	p.SetConfiguration(conf.Configuration)
	err = p.SetAkAndSk(AccessKeyOldParam, SecretKeyOldParam, []byte(p.AccessKeyId), []byte(p.SecretAccessKey))
	assert.Nil(t, err)
	p.SkipSecureVerify = util.TrueStr
	newC.addProfile(p)
	assert.Equal(t, newC.CurrentProfile, conf.Configuration.CurrentProfile)
	assert.Equal(t, newC.AuthEncrypt, conf.Configuration.AuthEncrypt)
	assert.Equal(t, newC.Language, conf.Configuration.Language)
	assert.Equal(t, newC.Offline, conf.Configuration.Offline)
	assert.Equal(t, newC.AgreePrivacy, conf.Configuration.AgreePrivacy)
	assert.Equal(t, newC.Warning, conf.Configuration.Warning)
	assert.Equal(t, newC.ConfigVersion, conf.Configuration.ConfigVersion)
	assert.Equal(t, newC.MasterKeySource, conf.Configuration.MasterKeySource)
	assert.Equal(t, newC.EncryptAlgorithm, conf.Configuration.EncryptAlgorithm)
	assert.Len(t, conf.Configuration.Profiles, 1)
	assert.Equal(t, newC.Profiles[0].ProfileName, conf.Configuration.Profiles[0].ProfileName)
	assert.Equal(t, newC.Profiles[0].AuthMode, conf.Configuration.Profiles[0].AuthMode)
	assert.Equal(t, newC.Profiles[0].Region, conf.Configuration.Profiles[0].Region)
	assert.Equal(t, newC.Profiles[0].SkipSecureVerify, conf.Configuration.Profiles[0].SkipSecureVerify)
	assert.Equal(t, newC.Profiles[0].ReadTimeout, conf.Configuration.Profiles[0].ReadTimeout)
	assert.Equal(t, newC.Profiles[0].ConnectTimeout, conf.Configuration.Profiles[0].ConnectTimeout)
	akExp, skExp, _, _ := p.GetAKSKSecToken()
	actualProfile, _ := conf.Configuration.GetProfile(DefaultStr)
	akAct, skAct, _, _ := actualProfile.GetAKSKSecToken()
	assert.Equal(t, akExp, akAct)
	assert.Equal(t, skExp, skAct)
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
	ak0, sk0, _, akErr0 := conf.Configuration.Profiles[0].GetAKSKSecToken()
	ak1, sk1, _, akErr1 := conf.Configuration.Profiles[1].GetAKSKSecToken()
	assert.Nil(t, akErr0)
	assert.Nil(t, akErr1)
	assert.Equal(t, ak0, ak1)
	assert.Equal(t, sk0, sk1)
	util.RemovePath(common.ConfigPath)
	util.RemovePath(common.ConfigExtPath)
}

// TestDeleteConfigure_OneProfile 验证 DeleteConfigure 在多种条件下（GetErr、空 profile 名、CloudShell、custom 参数）删除单个 profile 的行为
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
	util.RemovePath(common.ConfigPath)
}

// TestDeleteConfigure_MultipleProfiles 验证 DeleteConfigure 从多 profile 配置中删除指定 profile 后剩余 profile 的 AK/SK 正确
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
	testProfile, got := conf.Configuration.GetProfile("test")
	assert.True(t, got)
	if !got {
		return
	}
	err = testProfile.decryptAuthParams()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testProfile.SetConfiguration(nil)
	deleteMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: DefaultStr, HasParsed: true}}
	conf.DeleteConfigure(deleteMap)
	conf = &Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	testProfile.SetConfiguration(conf.Configuration)
	err = testProfile.SetAkAndSk(AccessKeyOldParam, SecretKeyOldParam, []byte(testProfile.AccessKeyId), []byte(testProfile.SecretAccessKey))
	assert.Nil(t, err)
	testProfile.ConnectTimeout = 5
	testProfile.ReadTimeout = 10
	testProfile.SkipSecureVerify = util.TrueStr
	if assert.Len(t, conf.Configuration.Profiles, 1) {
		actualP := conf.Configuration.Profiles[0]
		assert.Equal(t, testProfile.ProfileName, actualP.ProfileName)
		assert.Equal(t, testProfile.AuthMode, actualP.AuthMode)
		assert.Equal(t, testProfile.Region, actualP.Region)
		assert.Equal(t, testProfile.ProjectId, actualP.ProjectId)
		assert.Equal(t, testProfile.SkipSecureVerify, actualP.SkipSecureVerify)
		assert.Equal(t, testProfile.ReadTimeout, actualP.ReadTimeout)
		assert.Equal(t, testProfile.ConnectTimeout, actualP.ConnectTimeout)
		akExp, skExp, _, _ := testProfile.GetAKSKSecToken()
		akAct, skAct, _, _ := actualP.GetAKSKSecToken()
		assert.Equal(t, akExp, akAct)
		assert.Equal(t, skExp, skAct)
	}
	util.RemovePath(common.ConfigPath)
	util.RemovePath(common.ConfigExtPath)
}

// TestShowConfigure 验证 ShowConfigure 在配置不存在和正常 V2 配置下的格式化输出
func TestShowConfigure(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	params := common.InputParams{ProfileOldParam: &common.InputParam{Value: "test", HasParsed: true}}
	conf.ShowConfigure(params, write)
	assert.Equal(t, util.NullString, write.String())

	c, err := createTestV2Configuration()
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

// TestListConfigure_NotExist 验证 ListConfigure 在配置不存在时输出空字符串
func TestListConfigure_NotExist(t *testing.T) {
	listParam := common.InputParams{}
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	conf.ListConfigure(listParam, write)
	assert.Equal(t, util.NullString, write.String())
}

// TestListConfigure_Custom 验证 ListConfigure 输出含自定义参数的 profile 信息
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

// TestListConfigure_Cn 验证 ListConfigure 在 cn 和 g42 station 下输出完整的 V2 配置 JSON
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
	assert.Equal(t, except, write.String())
	write.Reset()
	util.Station = "cn"
}

// TestCheckConfigureFormat 验证 CheckConfigureFormat 在配置不存在和正常 V2 配置下不报错
func TestCheckConfigureFormat(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	conf.CheckConfigureFormat()
	assert.True(t, true)
	configuration, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.GetErr = nil
	conf.Configuration = configuration
	conf.CheckConfigureFormat()
	util.RemovePath(common.ConfigPath)
}

// TestGetConfigurationByFile 验证从文件加载 V2 配置的完整流程，包括配置不存在、创建保存、重新加载
func TestGetConfigurationByFile(t *testing.T) {
	util.RemovePath(common.ConfigPath)
	util.RemovePath(common.ConfigExtPath)
	conf := &Conf{}
	conf.GetLocalConfiguration()
	util.EqualError(t, conf.GetErr, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Equal(t, &configuration{}, conf.Configuration)
	var err error
	conf.Configuration, err = createConfigureByParam(common.InputParams{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.Configuration.Warning = util.NullString
	paramMap := common.InputParams{RegionOldParam: &common.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TestAK", HasParsed: true}, SecretKeyOldParam: &common.InputParam{Value: "TestSK", HasParsed: true}}
	err = ModifyAndSaveConfiguration(conf.Configuration, "test", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.Station = "test"
	conf = &Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		util.Station = "cn"
		util.RemovePath(common.ConfigPath)
		util.RemovePath(common.ConfigExtPath)
		return
	}
	assert.Equal(t, "test", conf.Configuration.CurrentProfile)
	util.Station = "cn"
	util.RemovePath(common.ConfigPath)
	util.RemovePath(common.ConfigExtPath)
}

// TestCreateConfiguration 验证 createTestV2Configuration 创建的配置字段（V2 密钥、算法、默认值）正确
func TestCreateConfiguration(t *testing.T) {
	c, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	exceptConfiguration := &configuration{
		Language:     util.GetOsLang(),
		Offline:      util.FalseStr,
		AgreePrivacy: util.FalseStr,
		AuthEncrypt:  util.TrueStr,
		Warning:      util.TrueStr,
	}
	exceptConfiguration.Crypter = c.Crypter
	exceptConfiguration.v2CryptKey = c.v2CryptKey
	exceptConfiguration.v2Algorithm = c.v2Algorithm
	assert.Equal(t, exceptConfiguration, c)
}
