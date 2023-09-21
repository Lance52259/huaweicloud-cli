// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
	"os"
	"testing"
)

func TestInitConfigure(t *testing.T) {
	util.InteractiveMode = true
	InitConfigure()
	assert.False(t, util.IsPathExist(meta.ConfigPath))
	util.InteractiveMode = false

	err := createAndSaveConfigureForTest(defaultParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	InitConfigure()
	assert.True(t, util.IsPathExist(meta.ConfigPath))

	err = os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	InitConfigure()
	assert.True(t, util.IsPathExist(meta.ConfigPath))
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)

	util.IsMutual = true
	InitConfigure()
	assert.False(t, util.IsPathExist(meta.ConfigPath))
	assert.False(t, util.IsMutual)
}

func TestNormalInit(t *testing.T) {
	util.SetCliLoggerFormat("configure", InitOperation)
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: DefaultStr, HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "testSecretAccessKeyValueOfNormalLength01", HasParsed: true}}
	newC, p, err := getConfigurationAndOriginProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	isPathExist := util.IsPathExist(meta.CipherFilePath, meta.ConfigPath, meta.RootFolderPath)
	if isPathExist {
		util.RemovePath(meta.CipherFilePath, meta.ConfigPath, meta.RootFolderPath)
	}
	// 初始化一个含有default profile的configuration
	normalInit(paramMap)
	defer util.RemovePath(meta.ConfigPath, meta.RootFolderPath, meta.CipherFilePath)

	conf := &Conf{}
	conf.GetConfigurationByFile()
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
	err = profile.SetAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	paramMap := meta.InputParams{}
	assert.Nil(t, getInitParam(paramMap, XAuthToken))
	util.EqualError(t, getInitParam(paramMap, AccessKey), fmt.Sprint(util.UseError, io.EOF.Error()))
	if util.IsWindows() {
		util.EqualError(t, getInitParam(paramMap, SecretKey), fmt.Sprint(util.UseError, "The handle is invalid."))
	} else {
		util.EqualError(t, getInitParam(paramMap, SecretKey), fmt.Sprint(util.UseError, "inappropriate ioctl for device"))
	}
}

func TestCheckInitParamValid(t *testing.T) {
	paramValue := []byte("test")
	err := checkInitParamValid(paramValue, Region, AKSKConfigureParamMessage[Region])
	assert.Nil(t, err)
	err = checkInitParamValid(paramValue, SecretKey, AKSKConfigureParamMessage[SecretKey])
	assert.Nil(t, err)
	paramValue = []byte(util.NullString)
	err = checkInitParamValid(paramValue, SecretKey, AKSKConfigureParamMessage[SecretKey])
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
	err := checkInitSk(skValue, SecretKey, AKSKConfigureParamMessage[SecretKey])
	assert.NotNil(t, err)
	err = checkInitSk([]byte(util.NullString), SecretKey, AKSKConfigureParamMessage[SecretKey])
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, "Secret Access Key")))
}

func TestHandleClearConfigureError(t *testing.T) {
	errMsg := handleClearConfigureError(os.ErrPermission, meta.RootFolderPath)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_DELETE_FOLDER_IN_ROOT_PATH_ERROR, meta.RootFolderPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleClearConfigureError(os.ErrPermission, meta.CipherFilePath)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, meta.CipherFilePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleClearConfigureError(os.ErrPermission, meta.ConfigPath)
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, meta.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)), errMsg)
	errMsg = handleClearConfigureError(errors.New("test"), meta.ConfigPath)
	assert.Equal(t, "test", errMsg)
}
