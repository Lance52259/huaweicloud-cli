// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
    "bytes"
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "os"
    "strings"
    "time"
)

// 设置语言,元数据使用模式
func SetLanguageAndMetaMode() {
    c, err := GetConfiguration()
    if err != nil {
        // 根据时区设置默认Lang
        localTime := time.Now().Local().String()
        if strings.HasSuffix(localTime, "+0800 CST") {
            util.Language = util.LangCn
        } else {
            util.Language = util.LangEn
        }
        // 根据当前站点设置默认MetaMode:国际站默认离线模式
        if IsInternational() {
            util.Offline = util.TrueStr
        } else {
            util.Offline = util.FalseStr
        }
        return
    }
    if len(c.Language) > 0 && util.IsElemInSlice(c.Language, LangList) {
        util.Language = c.Language
    }
    if len(c.Offline) > 0 && util.IsElemInSlice(c.Offline, OfflineList) {
        util.Offline = c.Offline
    }
}

// 返回是否为国际站环境（需要屏蔽template、initializr命令，避免上报用户信息）
func IsInternational() bool {
    return meta.Environment == meta.InternationalEnvironment || IsG42Environment()
}

// 设置用户数据目录,语言,元数据使用模式
func SetDefaultPathLanguageMataMode() error {
    if err := meta.SetDefaultPath(); err != nil {
        return err
    }
    SetLanguageAndMetaMode()
    meta.SetMetadataPath()
    return nil
}

func (conf *Configuration) setLanguage(language string) {
    conf.Language = language
}

func (conf *Configuration) setOffline(offline string) {
    conf.Offline = offline
}

// 新增配置项时，若原参数中未指定cli-mode，则根据入参判断mode值
func autoSetMode(paramMap meta.UserParams, authMode meta.AuthMode) {
    modeKey, modeValue := GetReservedParamValue(paramMap, Mode)
    if modeKey == util.NullString {
        modeValue.Value = string(authMode)
        modeValue.HasParsed = true
        paramMap[ModeWithCli] = modeValue
    }
}

func setProfileValue(paramMap meta.UserParams, profile *Profile) error {
    _, profileName := GetReservedParamValue(paramMap, ProfileField)
    profile.setProfileName(profileName.Value)
    modeKey, modeValue := GetReservedParamValue(paramMap, Mode)
    if err := profile.SetAuthMode(modeKey, modeValue.Value); err != nil {
        return err
    }
    if err := setAuthParam(paramMap, profile); err != nil {
        return err
    }
    _, regionValue := GetReservedParamValue(paramMap, Region)
    profile.setRegion(regionValue.Value)

    retryCountParamKey, retryCountParamValue := GetReservedParamValue(paramMap, RetryCount)
    if err := profile.SetRetryCount(retryCountParamKey, retryCountParamValue); err != nil {
        return util.UseError.FormatError(err)
    }

    skipSecureVerifyParamKey, skipSecureVerifyParamValue := GetReservedParamValue(paramMap, SkipSecureVerify)
    if err := profile.SetSkipSecureVerify(skipSecureVerifyParamKey, skipSecureVerifyParamValue.Value); err != nil {
        return util.UseError.FormatError(err)
    }

    _, expiresAtParamValue := GetReservedParamValue(paramMap, expiresAt)
    profile.setExpiredTime(expiresAtParamValue.Value)

    readTimeoutKey, readTimeoutValue := GetReservedParamValue(paramMap, ReadTimeout)
    if err := profile.setReadTimeout(readTimeoutKey, readTimeoutValue.Value); err != nil {
        return util.UseError.FormatError(err)
    }
    connectTimeoutKey, connectTimeoutValue := GetReservedParamValue(paramMap, ConnectTimeout)
    if err := profile.setConnectTimeout(connectTimeoutKey, connectTimeoutValue.Value); err != nil {
        return util.UseError.FormatError(err)
    }

    systemProjectIdKey, systemProjectIdValue := GetReservedParamValue(paramMap, SystemProjectId)
    if err := profile.SetProjectId(systemProjectIdKey, systemProjectIdValue.Value); err != nil {
        return util.UseError.FormatError(err)
    }

    if domainIdKey, domainIdValue := GetReservedParamValue(paramMap, DomainId); domainIdValue.Value != util.NullString {
        if profile.AuthMode != meta.AkSk {
            return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_NOT_AKSK_DOMAINID_ERROR, domainIdKey, string(profile.AuthMode)))
        }
        if err := profile.SetDomainId(domainIdKey, domainIdValue.Value); err != nil {
            return util.UseError.FormatError(err)
        }
    }

    return nil
}

func setAuthParam(paramMap meta.UserParams, profile *Profile) error {
    setAgencyAuthParam(paramMap, profile)
    err := SetAKSKAuthParam(paramMap, profile)
    if err != nil {
        util.CliLogError(err)
        return err
    }
    xAuthTokenKey, xAuthTokenValue := GetReservedParamValue(paramMap, XAuthToken)
    err = profile.SetEncryptToken(xAuthTokenKey, []byte(xAuthTokenValue.Value))
    if err != nil {
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
        return util.CliError.FormatError(err)
    }
    return nil
}

// 向配置项中设置agency模式相关认证参数
func setAgencyAuthParam(paramMap meta.UserParams, profile *Profile) {
    _, agencyDomainIdValue := GetReservedParamValue(paramMap, AgencyDomainId)
    _, agencyDomainNameValue := GetReservedParamValue(paramMap, AgencyDomainName)
    _, agencyNameValue := GetReservedParamValue(paramMap, AgencyName)
    _, sourceProfileValue := GetReservedParamValue(paramMap, SourceProfile)
    profile.setAgencyDelegating(agencyDomainIdValue.Value, agencyDomainNameValue.Value, agencyNameValue.Value)
    profile.setSourceProfile(sourceProfileValue.Value)
}

// 向配置项中设置AKSK模式相关认证参数
func SetAKSKAuthParam(paramMap meta.UserParams, profile *Profile) error {
    accessParamKey, accessParamValue := GetReservedParamValue(paramMap, AccessKey)
    secretParamKey, secretParamValue := GetReservedParamValue(paramMap, SecretKey)
    if accessParamKey != util.NullString && secretParamKey != util.NullString {
        if err := checkOldAkSk([]byte(accessParamValue.Value), []byte(secretParamValue.Value), profile); err != nil {
            return util.CliError.FormatError(err)
        }
        if err := profile.SetEncryptAkAndSk(accessParamKey, secretParamKey, []byte(accessParamValue.Value), []byte(secretParamValue.Value)); err != nil {
            return util.CliError.FormatError(err)
        }
        securityTokenKey, securityTokenValue := GetReservedParamValue(paramMap, SecurityToken)
        if err := profile.SetEncryptSecurityToken(securityTokenKey, []byte(securityTokenValue.Value)); err != nil {
            return util.CliError.FormatError(err)
        }
    }
    return nil
}

// 如果要修改AK/SK,需要校验之前的AK/SK参数
func checkOldAkSk(accessParamValue, secretParamValue []byte, profile *Profile) error {
    if len(profile.AccessKeyId) == 0 {
        return nil
    }
    accessKeyId, err := profile.GetEncryptAccessKeyId()
    if err != nil {
        return err
    }
    secretAccessKey, err := profile.GetEncryptSecretAccessKey()
    if err != nil {
        return err
    }
    if string(accessKeyId) == string(accessParamValue) && string(secretAccessKey) == string(secretParamValue) {
        return nil
    }

    accessKey := util.Anonymize(accessKeyId)
    util.ClearByteMemory(accessKeyId, secretAccessKey)
    util.Warnln(util.GetMessageWithOneParam(util.MSG_AKSK_OVERWRITE_TIP, accessKey))
    return nil
}

// 写入配置文件到本地，并根据异常返回相应信息
func writeConfigureFileToLocal(filename string, data []byte, perm os.FileMode) error {
    err := ioutil.WriteFile(filename, data, perm)
    if err != nil {
        if os.IsPermission(err) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_OTHER_FILE_DIR_PERMISSION_ERROR, meta.RootPath))
        }
        if os.IsNotExist(err) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR, meta.RootPath))
        }
        if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR, meta.RootPath))
        }
        return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR, err.Error()))
    }
    return nil
}

func saveConfiguration(configuration Configuration) error {
    // 修改明文字段为密文
    cipherKey, err := LoadCipherKey()
    if err != nil {
        return err
    }
    nonceStr := configuration.Nonce
    if nonceStr == util.NullString || nonceStr == util.Nonce {
        // 使用新的盐值加密AK、SK、Token信息
        if err := changeNonce(&configuration); err != nil {
            util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
            return util.CliError.FormatError(err)
        }
    }

    // 获取用于加密的根密钥
    nonceStr = configuration.Nonce
    rootCryptKey := util.CreateCryptKey(cipherKey.roots, nonceStr)
    decryptCryptKey := configuration.Crypter
    cryptKey, err := getEncryptCryptKey([]byte(decryptCryptKey), []byte(rootCryptKey), []byte(nonceStr))
    if err != nil {
        util.CLIDebug("Failed to obtain message when saving configuration file.")
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR)))
        return util.CliError.FormatError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR))
    }
    configuration.Crypter = cryptKey
    configBytes, err := util.ToDefaultStyleByte(configuration)
    if err != nil {
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_FORMAT_ERROR)))
        return util.CliError.FormatError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_FORMAT_ERROR))
    }
    if err = ioutil.WriteFile(meta.ConfigPath, configBytes, 0600); err != nil {
        if os.IsPermission(err) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR, meta.ConfigPath))
        }
        if os.IsNotExist(err) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR, meta.ConfigPath))
        }
        if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR, meta.ConfigPath))
        }
        return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR, err.Error()))
    }
    return nil
}

// 增加或修改配置信息
func SetConfigure(paramMap meta.UserParams) {
    if _, customFlagValue := GetReservedParamValue(paramMap, CustomFlag); customFlagValue.Value == util.TrueStr {
        if util.InteractiveMode {
            util.Warnln(util.GetMessage(util.MSG_INTER_COMMAND_CAN_NOT_EXECUTE_IN_INTER_MODE_ERROR))
            return
        }
        setCustomParam(paramMap)
        return
    }
    isSetErr, err := Set(paramMap)
    if err != nil {
        util.Errorln(err)
        if isSetErr {
            ConfigureOperationHelp(SetOperation, new(bytes.Buffer))
        }
    }
}

// set分为新建profile和修改profile
func Set(paramMap meta.UserParams) (bool, error) {
    _, profileName := GetReservedParamValue(paramMap, ProfileField)
    var configuration Configuration
    if _, err := os.Stat(meta.ConfigPath); os.IsNotExist(err) {
        configuration, err = CreateConfiguration()
        if err != nil {
            util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
            return true, util.CliError.FormatError(err)
        }
        if profileName.Value != util.NullString {
            configuration.CurrentProfile = profileName.Value
        } else {
            configuration.CurrentProfile = DefaultProfile
        }
    } else {
        configuration, err = GetConfiguration()
        if err != nil {
            util.CLIDebug("Failed to obtain configuration file to modify.")
            return true, err
        }
        // cloudshell场景下：①配置文件中有default配置项，命令中有profile或cli-profile且值为"default"；②配置文件中有default配置项，命令中无profile和cli-profile但是current profile是default
        hasDefaultProfileInCloudShell := util.CheckCloudShell() && configuration.getProfileIndex(DefaultProfile) != IndexInitValue
        isModifyDefaultProfile := profileName.Value == DefaultProfile || (configuration.CurrentProfile == DefaultProfile && profileName.Value == util.NullString)
        if hasDefaultProfileInCloudShell && isModifyDefaultProfile {
            if !IsMutual {
                return processUserConfirmation(configuration, profileName.Value, paramMap)
            }
            IsMutual = false
        }

    }
    if err := ModifyConfiguration(configuration, profileName.Value, paramMap); err != nil {
        return true, err
    }
    util.Infoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
    util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
    return false, nil
}

// CloudShell环境下询问用户,确认后修改配置项default
func processUserConfirmation(configuration Configuration, profileName string, paramMap meta.UserParams) (bool, error) {
    util.WarnWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_SET_CLOUDSHELL))
    flag, err := ReadUserConfirm()
    if err != nil {
        return false, util.UseError.FormatError(util.GetMessage(util.MSG_INVALID_PARAMETER))
    }
    if !flag {
        util.Warnln(util.GetMessage(util.MSG_CANCELED_SET_DEFAULT_PROFILE))
        util.CliLogWarning(util.GetMessage(util.MSG_CANCELED_SET_DEFAULT_PROFILE))
    } else {
        if err := ModifyConfiguration(configuration, profileName, paramMap); err != nil {
            return true, err
        }
        util.Infoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
        util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
    }
    return false, nil
}

// 修改配置文件
func ModifyConfiguration(configuration Configuration, profileName string, paramMap meta.UserParams) error {
    if profileName == util.NullString {
        profileName = configuration.CurrentProfile
    }
    _, langValue := GetReservedParamValue(paramMap, Lang)
    if langValue.Value != util.NullString {
        configuration.setLanguage(langValue.Value)
    }
    _, offlineValue := GetReservedParamValue(paramMap, Offline)
    if offlineValue.Value != util.NullString {
        configuration.setOffline(offlineValue.Value)
    }

    profile, isExist := configuration.GetProfile(profileName)
    if !isExist {
        if err := checkNewSet(paramMap); err != nil {
            return util.UseError.FormatError(err)
        }
    }

    if err := setProfileValue(paramMap, &profile); err != nil {
        return err
    }
    configuration.modifyAndSetCurrentProfile(profile)
    return saveConfiguration(configuration)
}

// 新增配置项时，校验输入的认证参数是否完整；是否符合指定的cli-mode的要求
func checkNewSet(paramMap meta.UserParams) error {
    _, modeValue := GetReservedParamValue(paramMap, Mode)
    agencyExist := AnyTargetParamExist(AgencyAuthentication, paramMap)
    akSkExist := AnyTargetParamExist(AkSkAuthentication, paramMap)
    tokenExist := AnyTargetParamExist(TokenAuthentication, paramMap)
    if agencyExist {
        agencyDomainIdKey, _ := GetReservedParamValue(paramMap, AgencyDomainId)
        agencyDomainNameKey, _ := GetReservedParamValue(paramMap, AgencyDomainName)
        agencyNameKey, _ := GetReservedParamValue(paramMap, AgencyName)
        sourceProfileName, _ := GetReservedParamValue(paramMap, SourceProfile)
        if (agencyDomainIdKey == util.NullString && agencyDomainNameKey == util.NullString) || agencyNameKey == util.NullString || sourceProfileName == util.NullString {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName+util.Comma+SourceProfile))
        }
        autoSetMode(paramMap, meta.Agency)
    } else if modeValue.Value == string(meta.Agency) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.Agency), AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName+util.Comma+SourceProfile))
    }
    if akSkExist {
        if err := AllParamForAkSkExist(paramMap); err != nil {
            return err
        }
        autoSetMode(paramMap, meta.AkSk)
    } else if modeValue.Value == string(meta.AkSk) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli))
    }
    if tokenExist {
        autoSetMode(paramMap, meta.XAuthToken)
    } else if modeValue.Value == string(meta.XAuthToken) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), XAuthTokenWithCli))
    }
    if !agencyExist && !akSkExist && !tokenExist && modeValue.Value != string(meta.EcsAgency) {
        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR))
    }
    return nil
}

func SetConfigKeyAndNonce(tempProfile *Profile) error {
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate key.")
        return fmt.Errorf(util.GetMessage(util.MSG_AUTH_FAILED_PARAM_SET_ERROR))
    }
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate nonce.")
        return fmt.Errorf(util.GetMessage(util.MSG_AUTH_FAILED_PARAM_SET_ERROR))
    }
    tempProfile.SetConfiguration(&Configuration{Crypter: key, Nonce: nonceStr})
    return nil
}
