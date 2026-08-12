// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"

	"hwcloudcli/common"
	"hwcloudcli/crypto/v2"
	"hwcloudcli/securekey"
	"hwcloudcli/util"
)

// InitConfigure 交互式初始化配置
func InitConfigure() {
	if util.InteractiveMode {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_COMMAND_CAN_NOT_EXECUTE_IN_INTERACTIVE_MODE_ERROR)))
		return
	}
	var err error
	var allCleared bool
	if util.IsPathExist(common.CipherFilePath, common.ConfigPath, common.RootFolderPath, common.ConfigExtPath) {
		if !util.IsMutual && !isNeedInit() {
			return
		}
		allCleared, err = removeAllConfigFiles()
		if err != nil {
			util.Errorln(err)
			return
		}
		if !allCleared {
			util.Infoln(util.GetMessage(util.MSG_CONFIG_CLEAR_FINISH_RETRY_TIPS))
			return
		}
		if util.IsMutual {
			util.IsMutual = false
		}
	}
	util.CliLogInfoAndInfoln(util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_TIPS, util.GetSupportUrl(util.AuthSupport)))
	configureInitParams := []string{AccessKeyOldParam, SecretKeyOldParam, RegionOldParam}
	paramMap := make(common.InputParams, len(configureInitParams))
	for _, param := range configureInitParams {
		for flag := 0; ; flag++ {
			if err = getInitParam(paramMap, param); err == nil {
				break
			}
			if strings.Contains(err.Error(), "Interrupt") || strings.Contains(err.Error(), "EOF") {
				fmt.Println()
				return
			}
			util.Errorln(err)
			if flag == 1 {
				return
			}
		}
	}
	normalInit(paramMap)
}

// 将初始化信息缓存至本地并给出操作提示
func normalInit(paramMap common.InputParams) {
	err := normalInitV2(paramMap)
	if err == nil {
		showInitSuccess()
		return
	}
	util.CLIDebug("V2 initialization failed, falling back to V1: " + err.Error())
	util.Warnln(util.GetMessageWithOneParam(util.MSG_V2_INIT_FAILED_FALLBACK_V1, util.CliShortName))
	normalInitV1(paramMap)
}

func showInitSuccess() {
	starStr := strings.Repeat(util.Asterisk, 56)
	ms := strings.Repeat(util.Asterisk, 5) + strings.Repeat(util.OneSpaceStr, 46) + strings.Repeat(util.Asterisk, 5)
	tip := util.GetMessage(util.MSG_CONFIG_INIT_SUCCESS)
	util.Infoln(fmt.Sprintf("\n%s\n%s\n%s\n%s\n%s\n", starStr, ms, tip, ms, starStr))
	util.CliLogInfo(tip)
}

func normalInitV2(paramMap common.InputParams) error {
	_, akParam := GetReservedParamValue(paramMap, AccessKeyOldParam)
	_, skParam := GetReservedParamValue(paramMap, SecretKeyOldParam)
	_, regionParam := GetReservedParamValue(paramMap, RegionOldParam)

	mgr := NewV2ConfigManager(common.ConfigPath, common.ConfigExtPath)

	return mgr.Init(InitParams{
		AccessKeyId:     akParam.Value,
		SecretAccessKey: skParam.Value,
		Region:          regionParam.Value,
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
}

func normalInitV1(paramMap common.InputParams) {
	c, err := createConfigurationByDea(util.IntlDea)
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_INIT_ERROR, err.Error())))
		return
	}
	skpValue := util.FalseStr
	if util.IsBetaEnvironment() {
		skpValue = util.TrueStr
	}

	profile := Profile{config: c, AuthMode: common.AkSk, ProfileName: DefaultStr, SkipSecureVerify: skpValue}
	if err = setProfileValue(paramMap, &profile); err != nil {
		util.Errorln(err)
		return
	}

	c.addProfile(profile)
	c.setCurrentProfile(DefaultStr)
	if err = saveConfiguration(c); err != nil {
		removeConfigFiles()
		util.Errorln(err)
		return
	}

	showInitSuccess()
}

func getInitParam(paramMap common.InputParams, paramKey string) error {
	var input []byte
	var err error
	initParamKey, ok := AKSKConfigureParamMessage[paramKey]
	if !ok {
		return nil
	}
	fmt.Print(initParamKey)
	if paramKey == SecretKeyOldParam {
		input, err = readInitSk(paramKey, initParamKey)
	} else {
		input, _, err = bufio.NewReader(os.Stdin).ReadLine()
	}
	if err != nil {
		return util.UseTagError(err)
	}
	inputByte := bytes.TrimSpace(input)
	if err = checkInitParamValid(inputByte, paramKey, initParamKey); err == nil {
		paramMap[paramKey] = &common.InputParam{Value: string(inputByte)}
	}
	return err
}

// 读取用户输入的SK,并二次确认
func readInitSk(paramKey, initParamKey string) ([]byte, error) {
	skValue, err := readAnonymousInputValue()
	if err != nil {
		return skValue, util.UseTagError(err)
	}
	return skValue, checkInitSk(skValue, paramKey, initParamKey)
}

func checkInitSk(sk1stValue []byte, paramKey, initParamKey string) error {
	err := checkInitParamValid(sk1stValue, paramKey, initParamKey)
	if err != nil {
		return util.UseTagError(err)
	}
	return reConfirmSk(sk1stValue)
}

func reConfirmSk(sk1stValue []byte) error {
	fmt.Print("Secret Access Key (again): ")
	sk2ndValue, err := readAnonymousInputValue()
	if err != nil {
		return util.UseTagError(err)
	}
	return checkReConfirmValue(sk1stValue, sk2ndValue)
}

// 二次确认值比较
func checkReConfirmValue(firstTimeValue, secondTimeValue []byte) error {
	if bytes.Equal(firstTimeValue, secondTimeValue) {
		return nil
	}
	return util.UseTagError(util.GetMessage(util.MSG_DIFFERENT_VALUE_IN_TWO_TIMES_ERROR))
}

func checkInitParamValid(inputByte []byte, paramKey, initParamKey string) error {
	paramKeys := strings.Split(initParamKey, " [required]")
	if len(paramKeys) < 2 {
		return nil
	}
	actualParamKey := paramKeys[0]
	if len(inputByte) == 0 {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, actualParamKey))
	}
	return CheckParamLen(paramKey, actualParamKey, inputByte)
}

func isNeedInit() bool {
	if util.CheckCloudShell() {
		util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE_CLOUDSHELL))
	} else {
		util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE))
	}
	flag, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(err)
		return false
	}
	if !flag {
		util.Infoln(util.GetMessage(util.MSG_CANCELED_INITIALIZE))
		return false
	}
	return true
}

// 删除已有配置信息，失败时报错
func removeAllConfigFiles() (bool, error) {
	var err error
	allCleared := true
	for _, path := range []string{common.ConfigPath, common.ConfigExtPath, common.CipherFilePath, common.RootFolderPath} {
		if path == common.ConfigPath || path == common.ConfigExtPath {
			writeContentToFile(fixedContentWriter{content: "0"}, path)
			writeContentToFile(fixedContentWriter{content: "1"}, path)
			writeContentToFile(randomContentWriter{}, path)
		}
		if err = os.RemoveAll(path); err != nil {
			allCleared = false
			if path == common.ConfigPath {
				return allCleared, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CLEAR_ERROR, handleClearConfigureError(err, path)))
			}
			util.Errorln(handleClearConfigureError(err, path))
		}
	}
	cleanupV2Keychain()
	return allCleared, nil
}

// 处理删除配置文件的错误
func handleClearConfigureError(err error, path string) string {
	if os.IsPermission(err) {
		if path == common.RootFolderPath {
			return util.GetMessageWithTwoParam(util.MSG_DELETE_FOLDER_IN_ROOT_PATH_ERROR, common.RootFolderPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
		} else if path == common.ConfigPath {
			return util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, common.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
		} else if path == common.ConfigExtPath {
			return util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, common.ConfigExtPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
		}
		return util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, common.CipherFilePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
	}
	return err.Error()
}
