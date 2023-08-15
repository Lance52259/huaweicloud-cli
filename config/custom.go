// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"golang.org/x/term"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Customs map[string]*CustomValue

type CustomValue struct {
	Value       string `json:"value"`
	IsEncrypted bool   `json:"isEncrypted"`
}

type CustomsConfig struct {
	CurrentProfile string       `json:"current"`
	CustomList     []CustomList `json:"profiles"`
}

type CustomList struct {
	ProfileName string  `json:"name"`
	Customs     Customs `json:"custom"`
}

// 向指定profile中设置用户自定义参数列表
func setCustomParam(conf *Conf, inputParams meta.InputParams) {
	if conf.GetErr != nil {
		if NoConfigExistError(conf.GetErr.Error()) {
			util.Errorln(conf.GetErr)
			ConfigureOperationHelp(SetOperation, new(bytes.Buffer))
			return
		}
		util.CLIDebug("Failed to obtain configuration file to modify.")
		util.Errorln(conf.GetErr)
		ConfigureOperationHelp(SetOperation, new(bytes.Buffer))
		return
	}
	profileKey, profileName := GetReservedParamValue(inputParams, ProfileField)
	if profileKey == util.NullString {
		profileName.Value = conf.Configuration.CurrentProfile
		util.InteractWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_ADD_CUSTOM_PARAM_TO_CURRENT_PROFILE_TIPS, profileName.Value))
		flag, err := util.ReadUserConfirm()
		if err != nil {
			util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER)))
			return
		}
		if !flag {
			util.Infoln(util.GetMessage(util.MSG_CANCELED_CONFIG_CUSTOM_TIPS))
			util.CliLogInfo(util.GetMessage(util.MSG_CANCELED_CONFIG_CUSTOM_TIPS))
			return
		}
	}
	profile, ok := conf.Configuration.GetProfile(profileName.Value)
	if !ok {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CURRENT_PROFILE_NO_SET_ERROR, profileName.Value)))
		ConfigureOperationHelp(SetOperation, new(bytes.Buffer))
		return
	}
	conf.Configuration.saveCustomParam(profile)
}

// 交互获取用户自定义参数并保存
func (c *configuration) saveCustomParam(profile Profile) {
	initProfileCustomParam(&profile)
	var paramKey string
	var override bool
	var valueEncrypt bool
	var originParamValue []byte
	var paramValue string
	var err error
	for i := 0; i < maxCustomCountPerTime; i++ {
		fmt.Print(util.GetMessage(util.MSG_INPUT_CUSTOM_NAME_TIPS))
		if paramKey, err = readCustomParamName(); err != nil {
			HandleEOFErr(err)
			return
		}
		if _, ok := profile.CustomParam[paramKey]; ok {
			// 同名文件询问是否覆盖
			util.InteractWithOutLineWrap(util.GetMessage(util.MSG_CUSTOM_PARAM_HAS_EXIST_IN_PROFILE_TIPS))
			if override, err = util.ReadUserConfirm(); err != nil {
				HandleEOFErr(err)
				return
			}
			if !override {
				continue
			}
		}
		fmt.Print(util.GetMessage(util.MSG_WHETHER_ENCRYPT_CUSTOM_VALUE_TIPS))
		if valueEncrypt, err = util.ReadUserConfirm(); err != nil {
			HandleEOFErr(err)
			return
		}
		fmt.Print(util.GetMessage(util.MSG_INPUT_CUSTOM_VALUE_TIPS))
		if valueEncrypt {
			if originParamValue, err = readAnonymousInputValue(); err == nil {
				paramValue, err = profile.SetEncryptCustomValue(paramKey, originParamValue)
			}
		} else {
			paramValue, err = util.ReadPlainTextInput()
		}
		if err != nil {
			HandleEOFErr(err)
			return
		}
		profile.CustomParam[paramKey] = &CustomValue{Value: paramValue, IsEncrypted: valueEncrypt}
		c.modifyAndSetCurrentProfile(profile)
		if err = saveConfiguration(c); err != nil {
			util.Errorln(err)
			return
		}
		util.Infoln(util.GetMessage(util.MSG_LAST_CUSTOM_PARAM_HAS_SAVED_TIPS))
	}
}

// 修改profile内容并将该profile设为CurrentProfile
func (c *configuration) modifyAndSetCurrentProfile(profile Profile) {
	c.modifyProfile(profile)
	c.setCurrentProfile(profile.ProfileName)
}

// 初始化profile的custom
func initProfileCustomParam(profile *Profile) {
	if profile.CustomParam == nil {
		profile.CustomParam = Customs{}
	}
}

// 处理用户输入字符的错误，屏蔽手动退出的报错
func HandleEOFErr(err error) {
	if err != nil {
		if strings.Contains(err.Error(), "Interrupt") || strings.Contains(err.Error(), "EOF") {
			fmt.Println()
		} else {
			util.Errorln(util.UseTagError(err))
		}
	}
}

// 读取用户输入的custom参数的名称
func readCustomParamName() (string, error) {
	paramKey, err := util.ReadPlainTextInput()
	if err != nil {
		return util.NullString, err
	}
	if paramKey == util.NullString {
		return util.NullString, errors.New(util.GetMessage(util.MSG_CUSTOM_PARAM_NAME_IS_NULL_STRING_ERROR))
	}
	if utf8.RuneCountInString(paramKey) > maxCustomParamKeyLen {
		return util.NullString, errors.New(util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_KEY_LEN_ERROR, strconv.Itoa(maxCustomParamKeyLen)))
	}
	return paramKey, nil
}

// 加密读取用户输入的custom参数的值
func readAnonymousInputValue() ([]byte, error) {
	input, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Println()
		return []byte(util.NullString), err
	}
	fmt.Println(util.AnonymizeAll())
	return bytes.TrimSpace(input), nil
}

// 删除profile中的custom参数
func deleteProfileCustomParam(c *configuration, profileName, customParam string) {
	profile, ok := c.GetProfile(profileName)
	if !ok {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName)))
		return
	}
	if customParam != util.NullString {
		if _, ok = profile.CustomParam[customParam]; !ok {
			util.Errorln(util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_NOT_EXIST_IN_PROFILE_ERROR, profileName, customParam)))
			return
		}
		delete(profile.CustomParam, customParam)
	} else {
		profile.CustomParam = nil
	}
	c.modifyProfile(profile)
	err := saveConfiguration(c)
	if err != nil {
		util.Errorln(err)
		return
	}
	if customParam == util.NullString {
		util.Infoln(util.GetMessageWithOneParam(util.MSG_DELETE_ALL_CUSTOM_PARAM_IN_PROFILE_SUCCESS, profileName))
		util.CliLogInfo(util.GetMessageWithOneParam(util.MSG_DELETE_ALL_CUSTOM_PARAM_IN_PROFILE_SUCCESS, profileName))
	} else {
		util.Infoln(util.GetMessageWithTwoParam(util.MSG_DELETE_SPECIFY_CUSTOM_PARAM_IN_PROFILE_SUCCESS, profileName, customParam))
		util.CliLogInfo(util.GetMessageWithTwoParam(util.MSG_DELETE_SPECIFY_CUSTOM_PARAM_IN_PROFILE_SUCCESS, profileName, customParam))
	}
}

// 根据profile名称和用户自定义参数名获取参数值
func GetCustomParamValue(p Profile, paramKey string, customParam *meta.InputParam) error {
	customs := p.CustomParam
	if customs == nil {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, p.ProfileName, paramKey, util.CliShortName, p.ProfileName))
	}
	custom, ok := customs[strings.TrimPrefix(customParam.Value, CustomPrefix)]
	if !ok {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, p.ProfileName, paramKey, util.CliShortName, p.ProfileName))
	}
	if custom.IsEncrypted {
		customParam.IsEncrypt = true
		value, err := p.GetEncryptCustomValue(custom.Value)
		if err != nil {
			return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, paramKey, err.Error()))
		}
		customParam.Value = string(value)
		util.ClearByteMemory(value)
	} else {
		customParam.Value = custom.Value
	}
	return nil
}

// configure show和list时，对加密的custom数据匿名化展示
func processSensitiveCustomValue(p *Profile) error {
	for _, customValue := range p.CustomParam {
		if !customValue.IsEncrypted {
			continue
		}
		_, err := p.GetEncryptCustomValue(customValue.Value)
		if err != nil {
			return err
		}
		customValue.Value = util.AnonymizeAll()
	}
	return nil
}

// 判断当前参数值是否使用custom参数的值
func IsCustom(paramValue string) bool {
	return strings.HasPrefix(paramValue, CustomPrefix)
}

// 当命令中的profile为系统参数时，根据profile的值获取当前的profile
func GetCustomProfileByProfileName(conf *Conf, profileName *meta.InputParam, profileKey string) error {
	if profileName.Value == util.NullString {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, profileKey))
	}
	if profileName.IsCustom {
		return util.UseTagError(util.GetMessage(util.MSG_PROFILE_VALUE_CAN_NOT_BE_CUSTOM_PARAM_ERROR))
	}
	profileName.HasParsed = true
	return conf.GetProfileByConf(profileName.Value)
}

// 解密profile中的custom参数
func (p *Profile) decryptCustoms() error {
	var value []byte
	var err error
	for paramKey, custom := range p.CustomParam {
		if !custom.IsEncrypted {
			continue
		}
		value, err = p.GetEncryptCustomValue(custom.Value)
		if err != nil {
			return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, paramKey, err.Error()))
		}
		custom.Value = string(value)
		util.ClearByteMemory(value)
	}
	return nil
}

// 重新加密profile中的custom参数
func (p *Profile) reEncryptCustoms() error {
	var err error
	for paramKey, custom := range p.CustomParam {
		if !custom.IsEncrypted {
			continue
		}
		custom.Value, err = p.SetEncryptCustomValue(paramKey, []byte(custom.Value))
		if err != nil {
			return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, paramKey, err.Error()))
		}
	}
	return nil
}
