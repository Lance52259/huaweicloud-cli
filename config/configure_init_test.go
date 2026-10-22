// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

// TestInitConfigure 验证 InitConfigure 在交互模式、非交互模式、CloudShell 环境及 mutual 模式下的初始化行为
func TestInitConfigure(t *testing.T) {
	util.RemovePath(common.ConfigPath)
	defer util.RemovePath(common.ConfigPath)

	util.InteractiveMode = true
	InitConfigure()
	assert.False(t, util.IsPathExist(common.ConfigPath))
	util.InteractiveMode = false

	err := createAndSaveConfigureForTest(defaultParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	InitConfigure()
	assert.True(t, util.IsPathExist(common.ConfigPath))

	err = os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	InitConfigure()
	assert.True(t, util.IsPathExist(common.ConfigPath))
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)

	util.IsMutual = true
	InitConfigure()
	assert.False(t, util.IsPathExist(common.ConfigPath))
	assert.False(t, util.IsMutual)
}

// TestNormalInit 验证 normalInit 创建含 default profile 的配置并持久化到文件
func TestNormalInit(t *testing.T) {
	util.SetCliLoggerFormat("configure", InitOperation)
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: DefaultStr, HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "testSecretAccessKeyValueOfNormalLength01", HasParsed: true}}
	newC, p, err := getConfigurationAndOriginProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	isPathExist := util.IsPathExist(common.ConfigPath)
	if isPathExist {
		util.RemovePath(common.ConfigPath)
	}
	// 初始化一个含有default profile的configuration
	normalInit(paramMap)
	defer util.RemovePath(common.ConfigPath)

	conf := &Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	newC.AgreePrivacy = util.FalseStr
	p.SetConfiguration(conf.Configuration)
	err = p.SetAkAndSk(AccessKeyOldParam, SecretKeyOldParam, []byte(p.AccessKeyId), []byte(p.SecretAccessKey))
	assert.Nil(t, err)
	p.SkipSecureVerify = util.TrueStr
	newC.addProfile(p)
	assert.Equal(t, newC.CurrentProfile, conf.Configuration.CurrentProfile)
	assert.Equal(t, newC.Language, conf.Configuration.Language)
	assert.Equal(t, newC.AgreePrivacy, conf.Configuration.AgreePrivacy)
	assert.Equal(t, newC.Warning, conf.Configuration.Warning)
	assert.Len(t, conf.Configuration.Profiles, 1)
	assert.Equal(t, newC.Profiles[0].ProfileName, conf.Configuration.Profiles[0].ProfileName)
	assert.Equal(t, newC.Profiles[0].AuthMode, conf.Configuration.Profiles[0].AuthMode)
	assert.Equal(t, newC.Profiles[0].ReadTimeout, conf.Configuration.Profiles[0].ReadTimeout)
	assert.Equal(t, newC.Profiles[0].ConnectTimeout, conf.Configuration.Profiles[0].ConnectTimeout)

	pf, got := conf.Configuration.GetProfile(DefaultStr)
	assert.True(t, got)
	pf.SetConfiguration(conf.Configuration)
	akExp, skExp, _, _ := p.GetAKSKSecToken()
	akAct, skAct, _, _ := pf.GetAKSKSecToken()
	assert.Equal(t, akExp, akAct)
	assert.Equal(t, skExp, skAct)
}

// TestNormalInitFailToWrite 验证 normalInit 写入失败时进入错误分支且不创建配置文件
func TestNormalInitFailToWrite(t *testing.T) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: DefaultStr, HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "testSecretAccessKeyValueOfNormalLength01", HasParsed: true}}
	originalConfigPath := common.ConfigPath
	// 指向不存在目录, os.CreateTemp 将失败使 normalInitV2 返回错误
	testConfigDir := filepath.Join(originalConfigPath, "not_exist_dir")
	common.ConfigPath = filepath.Join(testConfigDir, "config.json")
	defer func() {
		// 优先清理测试构造的临时路径, 再恢复全局变量
		util.RemovePath(testConfigDir)
		common.ConfigPath = originalConfigPath
	}()

	util.RemovePath(testConfigDir)
	assert.False(t, util.IsPathExist(common.ConfigPath))
	assert.NotPanics(t, func() {
		normalInit(paramMap)
	})
	assert.False(t, util.IsPathExist(common.ConfigPath))
}

// TestGetInitParam 验证 getInitParam 在缺少 AK/SK 输入时返回 EOF 等正确错误
func TestGetInitParam(t *testing.T) {
	profile := Profile{ProfileName: DefaultStr}
	c := createTestConfiguration()
	profile.SetConfiguration(c)
	err := profile.SetAkAndSk(AccessKeyOldParam, SecretKeyOldParam, []byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	paramMap := common.InputParams{}
	assert.Nil(t, getInitParam(paramMap, XAuthTokenOldParam))
	util.EqualError(t, getInitParam(paramMap, AccessKeyOldParam), fmt.Sprint(util.UseError, io.EOF.Error()))
	if util.IsWindows() {
		util.EqualError(t, getInitParam(paramMap, SecretKeyOldParam), fmt.Sprint(util.UseError, "The handle is invalid."))
	} else {
		util.EqualError(t, getInitParam(paramMap, SecretKeyOldParam), fmt.Sprint(util.UseError, "inappropriate ioctl for device"))
	}
}

// TestCheckInitParamValid 验证 checkInitParamValid 对参数空值和非空值的校验逻辑
func TestCheckInitParamValid(t *testing.T) {
	paramValue := []byte("test")
	err := checkInitParamValid(paramValue, RegionOldParam, AKSKConfigureParamMessage[RegionOldParam])
	assert.Nil(t, err)
	err = checkInitParamValid(paramValue, SecretKeyOldParam, AKSKConfigureParamMessage[SecretKeyOldParam])
	assert.Nil(t, err)
	paramValue = []byte(util.NullString)
	err = checkInitParamValid(paramValue, SecretKeyOldParam, AKSKConfigureParamMessage[SecretKeyOldParam])
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, "Secret Access Key")))
}

// TestReConfirmSk 验证 reConfirmSk 在非交互模式下返回错误
func TestReConfirmSk(t *testing.T) {
	skValue := []byte("test")
	assert.NotNil(t, reConfirmSk(skValue))
}

// TestCheckReConfirmValue 验证 checkReConfirmValue 对两次输入值一致性的校验
func TestCheckReConfirmValue(t *testing.T) {
	skValue := []byte("test")
	err := checkReConfirmValue(skValue, skValue)
	assert.Nil(t, err)
	err = checkReConfirmValue(skValue, []byte("test "))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_DIFFERENT_VALUE_IN_TWO_TIMES_ERROR)))
}

// TestCheckInitSk 验证 checkInitSk 对 SK 格式不合规和空值的错误返回
func TestCheckInitSk(t *testing.T) {
	skValue := []byte("test")
	err := checkInitSk(skValue, SecretKeyOldParam, AKSKConfigureParamMessage[SecretKeyOldParam])
	assert.NotNil(t, err)
	err = checkInitSk([]byte(util.NullString), SecretKeyOldParam, AKSKConfigureParamMessage[SecretKeyOldParam])
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, "Secret Access Key")))
}

// TestHandleClearConfigureError 验证 handleClearConfigureError 对权限错误和通用错误的错误消息生成
func TestHandleClearConfigureError(t *testing.T) {
	errMsg := handleClearConfigureError(os.ErrPermission, common.ConfigPath)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, common.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleClearConfigureError(errors.New("test"), common.ConfigPath)
	assert.Equal(t, "test", errMsg)
}
