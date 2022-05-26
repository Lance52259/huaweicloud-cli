// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
    "bufio"
    "bytes"
    "fmt"
    "golang.org/x/term"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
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
    Language       string       `json:"language"`
    CurrentProfile string       `json:"current"`
    CustomList     []CustomList `json:"profiles"`
}

type CustomList struct {
    ProfileName string  `json:"name"`
    Customs     Customs `json:"custom"`
}

// 向指定profile中设置用户自定义参数列表
func setCustomParam(userParams meta.UserParams) {
    var configuration Configuration
    configPath := filepath.Join(meta.RootPath, configFile)
    if _, err := os.Stat(configPath); os.IsNotExist(err) {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
        ConfigureOperationHelp(SetOperation, new(bytes.Buffer))
        return
    } else {
        configuration, err = GetConfiguration()
        if err != nil {
            util.CLIDebug("Failed to obtain configuration file to modify.")
            util.Errorln(err.Error())
            ConfigureOperationHelp(SetOperation, new(bytes.Buffer))
            return
        }
    }
    profileKey, profileName := GetReservedParamValue(userParams, ProfileField)
    if profileKey == util.NullString {
        profileName.Value = configuration.CurrentProfile
        util.WarnWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_ADD_CUSTOM_PARAM_TO_CURRENT_PROFILE_TIP, profileName.Value))
        flag, err := ReadUserConfirm()
        if err != nil {
            util.UseError.Errorln(util.GetMessage(util.MSG_INVALID_PARAMETER))
            return
        }
        if !flag {
            util.Warnln(util.GetMessage(util.MSG_CANCELED_CONFIG_CUSTOM_TIP))
            util.CliLogWarning(util.GetMessage(util.MSG_CANCELED_CONFIG_CUSTOM_TIP))
            return
        }
    }
    profile, ok := configuration.GetProfile(profileName.Value)
    if !ok {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIG_CURRENT_PROFILE_NO_SET_ERROR, profileName.Value))
        ConfigureOperationHelp(SetOperation, new(bytes.Buffer))
        return
    }
    configuration.saveCustomParam(profile)
}

// 交互获取用户自定义参数并保存
func (conf *Configuration) saveCustomParam(profile Profile) {
    initProfileCustomParam(&profile)
    var paramKey string
    var override bool
    var valueEncrypt bool
    var originParamValue string
    var paramValue string
    var err error
    for i := 0; i < maxCustomCountPerTime; i++ {
        fmt.Print(util.GetMessage(util.MSG_INPUT_CUSTOM_NAME_TIP))
        if paramKey, err = readCustomParamName(); err != nil {
            HandleEOFErr(err)
            return
        }
        if _, ok := profile.CustomParam[paramKey]; ok {
            // 同名文件询问是否覆盖
            util.WarnWithOutLineWrap(util.GetMessage(util.MSG_CUSTOM_PARAM_HAS_EXIST_IN_PROFILE_TIP))
            if override, err = ReadUserConfirm(); err != nil {
                HandleEOFErr(err)
                return
            }
            if !override {
                continue
            }
        }
        fmt.Print(util.GetMessage(util.MSG_WHETHER_ENCRYPT_CUSTOM_VALUE_TIP))
        if valueEncrypt, err = ReadUserConfirm(); err != nil {
            HandleEOFErr(err)
            return
        }
        fmt.Print(util.GetMessage(util.MSG_INPUT_CUSTOM_VALUE_TIP))
        if valueEncrypt {
            if originParamValue, err = readCustomParamEncryptValue(); err == nil {
                paramValue, err = profile.SetEncryptCustomValue(paramKey, originParamValue)
            }
        } else {
            paramValue, err = ReadPlainTextInput()
        }
        if err != nil {
            HandleEOFErr(err)
            return
        }
        profile.CustomParam[paramKey] = &CustomValue{Value: paramValue, IsEncrypted: valueEncrypt}
        conf.modifyAndSetCurrentProfile(profile)
        if err = saveConfiguration(*conf); err != nil {
            util.Errorln(err.Error())
            return
        }
        util.Infoln(util.GetMessage(util.MSG_LAST_CUSTOM_PARAM_HAS_SAVED_TIP))
    }
}

// 修改profile内容并将该profile设为CurrentProfile
func (conf *Configuration) modifyAndSetCurrentProfile(profile Profile) {
    conf.modifyProfile(profile)
    conf.CurrentProfile = profile.ProfileName
}

// 初始化profile的custom
func initProfileCustomParam(profile *Profile) {
    if profile.CustomParam == nil {
        profile.CustomParam = Customs{}
    }
}

// 处理用户输入字符的错误，屏蔽`Ctrl+C`的报错
func HandleEOFErr(err error) {
    if err != nil {
        if strings.Contains(err.Error(), "Interrupt") || strings.Contains(err.Error(), "EOF") {
            fmt.Println()
        } else {
            util.UseError.Errorln(err.Error())
        }
    }
}

// 读取用户输入的custom参数的名称
func readCustomParamName() (string, error) {
    paramKey, err := ReadPlainTextInput()
    if err != nil {
        return util.NullString, err
    }
    if paramKey == util.NullString {
        return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_CUSTOM_PARAM_NAME_IS_NULL_STRING_ERROR))
    }
    if utf8.RuneCountInString(paramKey) > maxCustomParamKeyLen {
        return util.NullString, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_KEY_LEN_ERROR, strconv.Itoa(maxCustomParamKeyLen)))
    }
    return paramKey, nil
}

// 加密读取用户输入的custom参数的值
func readCustomParamEncryptValue() (string, error) {
    input, err := term.ReadPassword(int(os.Stdin.Fd()))
    if err != nil {
        return util.NullString, err
    }
    inputStr := strings.TrimSpace(string(input))
    if len(inputStr) > maxCustomCommandOutputLen {
        fmt.Println(strings.Repeat(util.Asterisk, maxCustomCommandOutputLen) + Ellipsis)
    } else {
        fmt.Println(strings.Repeat(util.Asterisk, len(inputStr)))
    }
    return inputStr, nil
}

// 读取用户输入的 y/N
func ReadUserConfirm() (bool, error) {
    paramValueEncrypt, err := ReadPlainTextInput()
    if err != nil {
        return false, err
    }

    return strings.EqualFold(paramValueEncrypt, Yes), nil
}

// 非匿名方式读取用户输入内容
func ReadPlainTextInput() (string, error) {
    reader := bufio.NewReaderSize(os.Stdin, maxInputCommandLen)
    input, _, err := reader.ReadLine()
    if err != nil {
        return util.NullString, err
    }
    return strings.TrimSpace(string(input)), nil
}

// 删除profile中的custom参数
func deleteProfileCustomParam(configuration Configuration, profileName, customParam string) {
    profile, ok := configuration.GetProfile(profileName)
    if !ok {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName))
        return
    }
    if customParam != util.NullString {
        if _, ok = profile.CustomParam[customParam]; !ok {
            util.UseError.Errorln(util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_NOT_EXIST_IN_PROFILE_ERROR, profileName, customParam))
            return
        }
        delete(profile.CustomParam, customParam)
    } else {
        profile.CustomParam = nil
    }
    configuration.modifyProfile(profile)
    err := saveConfiguration(configuration)
    if err != nil {
        util.Errorln(err.Error())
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
func GetCustomParamValue(profile Profile, paramKey string, customParam *meta.UserParamValue) error {
    customs := profile.CustomParam
    if customs == nil {
        return util.UseError.FormatError(util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, profile.ProfileName, paramKey, util.CliShortName, profile.ProfileName))
    }
    custom, ok := customs[strings.TrimPrefix(customParam.Value, CustomPrefix)]
    if !ok {
        return util.UseError.FormatError(util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, profile.ProfileName, paramKey, util.CliShortName, profile.ProfileName))
    }
    if custom.IsEncrypted {
        customParam.IsEncrypt = true
        value, err := profile.GetEncryptCustomValue(custom.Value)
        if err != nil {
            return util.CliError.FormatError(util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, paramKey, err.Error()))
        }
        customParam.Value = string(value)
        util.ClearByteMemory(value)
    } else {
        customParam.Value = custom.Value
    }
    return nil
}

// configure show和list时，对加密的custom数据匿名化展示
func processSensitiveCustomValue(profile *Profile) error {
    for _, customValue := range profile.CustomParam {
        if !customValue.IsEncrypted {
            continue
        }
        _, err := profile.GetEncryptCustomValue(customValue.Value)
        if err != nil {
            return err
        }
        customValue.Value = util.AnonymousString
    }
    return nil
}

// 判断当前参数值是否使用custom参数的值
func IsCustom(paramValue string) bool {
    return strings.HasPrefix(paramValue, CustomPrefix)
}

// 执行系统命令时，获取用于解析用户参数的profile
func getSystemCommandCustomProfile(userParams meta.UserParams) (Profile, error) {
    profileKey, profileName := getReservedParamAndDeleteRedundant(userParams, ProfileField)
    if profileKey != util.NullString {
        return GetCustomProfileByProfileName(profileKey, profileName)
    }
    return LoadCurrentProfile()
}

// 当命令中的profile为系统参数时，根据profile的值获取当前的profile
func GetCustomProfileByProfileName(profileKey string, profileName *meta.UserParamValue) (Profile, error) {
    if profileName.Value == util.NullString {
        return Profile{}, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, profileKey))
    }
    if profileName.IsCustom {
        return Profile{}, util.UseError.FormatError(util.GetMessage(util.MSG_PROFILE_VALUE_CAN_NOT_BE_CUSTOM_PARAM_ERROR))
    }
    profileName.HasParsed = true
    return GetProfile(profileName.Value)
}
