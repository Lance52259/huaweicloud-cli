// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"io"
	"os"
	"testing"
)

func TestInitConfigure(t *testing.T) {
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
	isPathExist := util.IsPathExist(common.CipherFilePath, common.ConfigPath, common.RootFolderPath)
	if isPathExist {
		util.RemovePath(common.CipherFilePath, common.ConfigPath, common.RootFolderPath)
	}
	// 初始化一个含有default profile的configuration
	normalInit(paramMap)
	defer util.RemovePath(common.ConfigPath, common.RootFolderPath, common.CipherFilePath)

	conf := &Conf{}
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	if err != nil {
		return
	}
	newC.CryptKey = conf.Configuration.CryptKey
	newC.Crypter = conf.Configuration.Crypter
	newC.Nonce = conf.Configuration.Nonce
	cryptData, _ := util.GetDeaEncryptor(conf.Configuration.LocalDea).Encrypt([]byte(p.AccessKeyId),
		[]byte(conf.Configuration.Crypter), []byte(conf.Configuration.Nonce))
	p.AccessKeyId = base64Encode(cryptData)
	cryptData, _ = util.GetDeaEncryptor(conf.Configuration.LocalDea).Encrypt([]byte(p.SecretAccessKey),
		[]byte(conf.Configuration.Crypter), []byte(conf.Configuration.Nonce))
	p.SecretAccessKey = base64Encode(cryptData)
	p.SkipSecureVerify = util.TrueStr
	newC.modifyProfile(p)
	assert.Equal(t, newC, conf.Configuration)

	pf, got := conf.Configuration.GetProfile(DefaultStr)
	assert.True(t, got)
	pf.SetConfiguration(nil)
	assert.Equal(t, p, pf)
}

func TestGetInitParam(t *testing.T) {
	profile := Profile{ProfileName: DefaultStr}
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	profile.SetConfiguration(c)
	err = profile.SetAkAndSk(AccessKeyOldParam, SecretKeyOldParam, []byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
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
	err := checkInitSk(skValue, SecretKeyOldParam, AKSKConfigureParamMessage[SecretKeyOldParam])
	assert.NotNil(t, err)
	err = checkInitSk([]byte(util.NullString), SecretKeyOldParam, AKSKConfigureParamMessage[SecretKeyOldParam])
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, "Secret Access Key")))
}

func TestHandleClearConfigureError(t *testing.T) {
	errMsg := handleClearConfigureError(os.ErrPermission, common.RootFolderPath)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_DELETE_FOLDER_IN_ROOT_PATH_ERROR, common.RootFolderPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleClearConfigureError(os.ErrPermission, common.CipherFilePath)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, common.CipherFilePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleClearConfigureError(os.ErrPermission, common.ConfigPath)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, common.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleClearConfigureError(errors.New("test"), common.ConfigPath)
	assert.Equal(t, "test", errMsg)
}
