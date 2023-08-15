// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"bufio"
	"bytes"
	"fmt"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"os"
	"strings"
)

// 交互式初始化配置
func InitConfigure() {
	if util.InteractiveMode {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_COMMAND_CAN_NOT_EXECUTE_IN_INTERACTIVE_MODE_ERROR)))
		return
	}
	var err error
	var allCleared bool
	if util.IsPathExist(meta.CipherFilePath, meta.ConfigPath, meta.RootFolderPath) {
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
	util.Infoln(util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_TIPS, util.GetSupportUrl(util.AuthSupport)))
	util.CliLogInfo(util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_TIPS, util.GetSupportUrl(util.AuthSupport)))
	configureInitParams := []string{AccessKey, SecretKey, Region}
	paramMap := make(meta.InputParams, len(configureInitParams))
	for _, param := range configureInitParams {
		for flag := 0; ; flag++ {
			err = getInitParam(paramMap, param)
			if err == nil {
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
func normalInit(paramMap meta.InputParams) {
	c, err := CreateConfiguration()
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_INIT_ERROR, err.Error())))
		return
	}
	skpValue := util.FalseStr
	if util.IsBetaEnvironment() {
		skpValue = util.TrueStr
	}

	profile := Profile{config: c, AuthMode: meta.AkSk, ProfileName: DefaultProfile, SkipSecureVerify: skpValue}
	if err := setProfileValue(paramMap, &profile); err != nil {
		util.Errorln(err)
		return
	}

	c.modifyProfile(profile)
	c.setCurrentProfile(DefaultProfile)
	if err = saveConfiguration(c); err != nil {
		removeConfigFiles()
		util.Errorln(err)
		return
	}

	starStr := strings.Repeat(util.Asterisk, 56)
	ms := strings.Repeat(util.Asterisk, 5) + strings.Repeat(util.OneSpaceStr, 46) + strings.Repeat(util.Asterisk, 5)
	tip := util.GetMessage(util.MSG_CONFIG_INIT_SUCCESS)
	util.Infoln(fmt.Sprintf("\n%s\n%s\n%s\n%s\n%s\n", starStr, ms, tip, ms, starStr))
	util.CliLogInfo(tip)
}

func getInitParam(paramMap meta.InputParams, paramKey string) error {
	var input []byte
	var err error
	initParamKey, ok := AKSKConfigureParamMessage[paramKey]
	if !ok {
		return nil
	}
	fmt.Print(initParamKey)
	if paramKey == SecretKey {
		input, err = readInitSk(paramKey, initParamKey)
	} else {
		input, _, err = bufio.NewReader(os.Stdin).ReadLine()
	}
	if err != nil {
		return util.UseTagError(err)
	}
	inputByte := bytes.TrimSpace(input)
	if err = checkInitParamValid(inputByte, paramKey, initParamKey); err == nil {
		paramMap[paramKey] = &meta.InputParam{Value: string(inputByte)}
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
		util.InteractWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE_CLOUDSHELL))
	} else {
		util.InteractWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE))
	}
	flag, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER)))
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
	for _, path := range []string{meta.ConfigPath, meta.CipherFilePath, meta.RootFolderPath} {
		if path == meta.ConfigPath {
			writeContentToFile(fixedContentWriter{content: "0"}, path)
			writeContentToFile(fixedContentWriter{content: "1"}, path)
			writeContentToFile(randomContentWriter{}, path)
		}
		if err = os.RemoveAll(path); err != nil {
			allCleared = false
			if path == meta.ConfigPath {
				return allCleared, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CLEAR_ERROR, handleClearConfigureError(err, path)))
			}
			util.Errorln(handleClearConfigureError(err, path))
		}
	}
	return allCleared, nil
}

// 处理删除配置文件的错误
func handleClearConfigureError(err error, path string) string {
	if os.IsPermission(err) {
		if path == meta.RootFolderPath {
			return util.GetMessageWithTwoParam(util.MSG_DELETE_FOLDER_IN_ROOT_PATH_ERROR, meta.RootFolderPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
		} else if path == meta.ConfigPath {
			return util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, meta.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
		}
		return util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, meta.CipherFilePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
	}
	return err.Error()
}
