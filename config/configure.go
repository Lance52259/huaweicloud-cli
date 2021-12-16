// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package config

import (
    "bufio"
    "encoding/json"
    "fmt"
    "golang.org/x/term"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "os"
    "path/filepath"
    "regexp"
    "strconv"
    "strings"
)

type Configuration struct {
    CryptKey       string    `json:"cryptKey,omitempty"`
    Crypter        string    `json:"crypter,omitempty"`
    Nonce          string    `json:"nonce,omitempty"`
    Language       string    `json:"language"`
    CurrentProfile string    `json:"current"`
    Profiles       []Profile `json:"profiles"`
}

var (
    formatWithOutParam   = "%s\n\n%s\n%s\n"
    FormatWithOperations = "%s\n%s\n\n%s\n%s\n\n%s\n"
    FormatWithParams     = "%s\n\n%s\n%s\n\n%s\n"
)

// 创建Configuration对象
func CreateConfiguration() (Configuration, error) {
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate key when creating configuration file.")
        return Configuration{}, err
    }

    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate nonce when creating configuration file.")
        return Configuration{}, err
    }

    return Configuration{
        Crypter:  key,
        Nonce:    nonceStr,
        Language: util.Language,
    }, nil
}

// 获取指定的Profile
func (conf *Configuration) GetProfile(name string) (Profile, bool) {
    for _, pf := range conf.Profiles {
        if pf.ProfileName == name {
            pf.config = conf
            return pf, true
        }
    }
    skipValue := FalseStr
    if util.InnerFlag {
        skipValue = TrueStr
    }
    return Profile{ProfileName: name, SkipSecureVerify: skipValue, config: conf}, false
}

func (conf *Configuration) getProfileIndex(name string) (idx int) {
    for index, pf := range conf.Profiles {
        if pf.ProfileName == name {
            idx = index
            return
        }
    }

    return IndexInitValue
}

func (conf *Configuration) modifyProfile(profile Profile) {
    profileIdx := conf.getProfileIndex(profile.ProfileName)
    if profileIdx < 0 {
        conf.Profiles = append(conf.Profiles, profile)
        return
    }

    conf.Profiles[profileIdx] = profile
}

func (conf *Configuration) deleteProfile(profileName string) {
    profileIdx := conf.getProfileIndex(profileName)
    if profileIdx < 0 {
        return
    }

    conf.Profiles = append(conf.Profiles[:profileIdx], conf.Profiles[profileIdx+1:]...)
}

func (conf *Configuration) isEmpty() bool {
    return len(conf.Profiles) == 0
}

// 切换nonce
func changeNonce(configuration *Configuration) error {
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate nonce when changing the nonce.")
        return fmt.Errorf(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR))
    }

    if configuration.Profiles == nil {
        configuration.Nonce = nonceStr
        return nil
    }
    newProfiles, err := changeProfiles(configuration)
    if err != nil {
        return err
    }
    configuration.Nonce = nonceStr
    configuration.Profiles = []Profile{}
    for _, profile := range newProfiles {
        profile.config = configuration
        if err := profile.SetEncryptAkAndSk(AccessKeyWithCli, profile.AccessKeyId, SecretKeyWithCli, profile.SecretAccessKey); err != nil {
            return err
        }
        if err := profile.SetEncryptToken(XAuthTokenWithCli, profile.XAuthToken); err != nil {
            return err
        }
        if err := profile.SetEncryptSecurityToken(SecurityTokenWithCli, profile.SecurityToken); err != nil {
            return err
        }
        configuration.Profiles = append(configuration.Profiles, profile)
    }
    return nil
}

func changeProfiles(configuration *Configuration) (newProfiles []Profile, err error) {
    for _, profile := range configuration.Profiles {
        profile.config = configuration
        newProfile := Profile{
            config:         configuration,
            AuthMode:       profile.AuthMode,
            ProfileName:    profile.ProfileName,
            ExpiresAt:      profile.ExpiresAt,
            Region:         profile.Region,
            ProjectId:      profile.ProjectId,
            DomainId:       profile.DomainId,
            ReadTimeout:    profile.ReadTimeout,
            ConnectTimeout: profile.ConnectTimeout,
            RetryCount:     profile.RetryCount}
        newProfile.AccessKeyId, err = profile.GetEncryptAccessKeyId()
        if err != nil {
            util.CLIDebug("Failed to decrypt AK when changing nonce.")
            return nil, err
        }
        newProfile.SecretAccessKey, err = profile.GetEncryptSecretAccessKey()
        if err != nil {
            util.CLIDebug("Failed to decrypt SK when changing nonce.")
            return nil, err
        }
        newProfile.XAuthToken, err = profile.GetEncryptToken()
        if err != nil {
            util.CLIDebug("Failed to decrypt token when changing nonce.")
            return nil, err
        }
        newProfile.SecurityToken, err = profile.GetEncryptSecurityToken()
        if err != nil {
            util.CLIDebug("Failed to decrypt security token when changing nonce.")
            return nil, err
        }
        newProfiles = append(newProfiles, newProfile)
    }
    return newProfiles, nil
}

// 获取Crypter字段的密文信息
func getEncryptCryptKey(workCryptKey, rootCryptKey, nonceStr string) (string, error) {
    cryptData, err := util.AesEncrypt([]byte(workCryptKey), util.GCM, rootCryptKey, nonceStr)
    if err != nil {
        return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }
    return util.Base64Encode(cryptData), nil
}

// 获取Crypter字段的明文信息
func getDecryptCryptKey(encryptCryptKey, rootCryptKey, nonceStr string) (string, error) {
    decode, err := util.Base64Decode(encryptCryptKey)
    if err != nil {
        return util.NullString, err
    }
    plainText, err := util.AesDecrypt(decode, util.GCM, rootCryptKey, nonceStr)
    if err != nil {
        return util.NullString, err
    }

    return string(plainText), nil
}

func deleteConfiguration() {
    cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    rootPath := filepath.Join(meta.GetRootPath(), cipherRoot)
    util.RemovePath(cipherPath, configPath, rootPath)
}

func NoConfigExistError(errMess string) bool {
    return errMess == fmt.Sprint(util.UseError, util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR))
}

// 获取指定profile信息
func GetProfile(name string) (Profile, error) {
    var profile Profile
    configuration, err := GetConfiguration()
    if err != nil {
        return profile, err
    }

    if name == util.NullString {
        name = configuration.CurrentProfile
    }

    profile, ok := configuration.GetProfile(name)
    if !ok {
        return profile, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, name))
    }
    return profile, nil
}

// 加载当前的profile信息
func LoadCurrentProfile() (Profile, error) {
    var profile Profile
    configuration, err := GetConfiguration()
    if err != nil {
        return profile, err
    }
    profile, ok := configuration.GetProfile(configuration.CurrentProfile)
    if !ok {
        return profile, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, configuration.CurrentProfile))
    }
    return profile, nil
}

// 将初始化信息缓存至本地并给出操作提示
func NormalInit(paramMap meta.UserParams) {
    configuration, err := CreateConfiguration()
    if err != nil {
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_INIT_ERROR, err.Error()))
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_INIT_ERROR, err.Error())))
        return
    }
    skipValue := FalseStr
    if util.InnerFlag {
        skipValue = TrueStr
    }

    profile := Profile{config: &configuration, AuthMode: meta.AkSk, ProfileName: DefaultProfile, SkipSecureVerify: skipValue}
    if err := setProfileValue(paramMap, &profile); err != nil {
        util.Errorln(err.Error())
        return
    }

    configuration.modifyProfile(profile)
    configuration.CurrentProfile = DefaultProfile
    if err = saveConfiguration(configuration); err != nil {
        configPath := filepath.Join(meta.GetRootPath(), configFile)
        cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)
        cipherRootPath := filepath.Join(meta.GetRootPath(), cipherRoot)
        util.Errorln(err.Error())
        util.RemovePath(configPath, cipherPath, cipherRootPath)
        return
    }

    starStr := strings.Repeat(util.Asterisk, 56)
    ms := strings.Repeat(util.Asterisk, 5) + strings.Repeat(util.OneSpaceStr, 46) + strings.Repeat(util.Asterisk, 5)
    tip := util.GetMessage(util.MSG_CONFIG_INIT_SUCCESS)
    util.Infoln(fmt.Sprintf("\n%s\n%s\n%s\n%s\n%s\n", starStr, ms, tip, ms, starStr))
    util.CliLogInfo(tip)
}

// 从根路径获取config文件内容
func GetConfiguration() (Configuration, error) {
    var configuration Configuration
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    err := readConfigureFile(configPath, &configuration)
    if err != nil {
        return configuration, util.UseError.FormatError(err)
    }
    saveFlag := assignDefaultValue(&configuration)

    cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)

    _, err = os.Stat(cipherPath)

    // 给盐值赋值安全随机数
    nonceStr := configuration.Nonce
    if nonceStr == util.NullString {
        configuration.Nonce = util.Nonce
        saveFlag = true
    }

    // 如果字段CryptKey长度为WorkCrypterLen，并且不存在密钥组件，则证明配置文件为升级前旧版本，需要使用根密钥对CryptKey字段进行加密,重新保存配置文件
    if len(configuration.CryptKey) == util.WorkCrypterLen && os.IsNotExist(err) {
        return upgradeOldConf(configuration, configPath)
    }

    cipherKey, err := getCipherKey()
    if err != nil {
        return configuration, err
    }

    rootCryptKey := util.CreateCryptKey(cipherKey.roots, configuration.Nonce)
    cryptKey, err := getDecryptCryptKey(configuration.Crypter, rootCryptKey, configuration.Nonce)
    if err != nil {
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_CONTENT_PARSE_FAILED_ERROR)))
        return configuration, util.CliError.FormatError(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_CONTENT_PARSE_FAILED_ERROR))
    }
    // 给configuration的CryptKey字段赋值明文
    configuration.Crypter = cryptKey
    if saveFlag {
        if err = saveConfiguration(configuration); err != nil {
            return configuration, err
        }
    }
    return configuration, nil
}

func assignDefaultValue(configuration *Configuration) bool {
    var saveFlag bool
    for i, v := range configuration.Profiles {
        if v.ConnectTimeout == 0 {
            configuration.Profiles[i].ConnectTimeout = DefaultConnectTimeout
            saveFlag = true
        }
        if v.ReadTimeout == 0 {
            configuration.Profiles[i].ReadTimeout = DefaultReadTimeout
            saveFlag = true
        }
        if v.SkipSecureVerify == util.NullString {
            if util.InnerFlag {
                configuration.Profiles[i].SkipSecureVerify = TrueStr
            } else {
                configuration.Profiles[i].SkipSecureVerify = FalseStr
            }
            saveFlag = true
        }
    }
    return saveFlag
}

func upgradeOldConf(configuration Configuration, configPath string) (Configuration, error) {
    // 将旧的config.json备份
    configPathBak := filepath.Join(meta.GetRootPath(), configFileBak)
    err := util.CopyFile(configPath, configPathBak)
    if err != nil {
        util.CLIDebug("Failed to copy file. Cause: " + err.Error())
        return configuration, util.UseError.FormatError(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_CONTENT_PARSE_FAILED_ERROR))
    }
    defer util.RemovePath(configPathBak)

    configuration.Crypter = configuration.CryptKey
    configuration.CryptKey = util.NullString
    // 将projectId转换为明文存储
    err = decryptProfileProjectId(&configuration)
    if err != nil {
        util.CLIDebug("Failed to obtain project ID. Cause: " + err.Error())
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
        return configuration, util.CliError.FormatError(err)
    }
    if err = saveConfiguration(configuration); err != nil {
        util.RemovePath(filepath.Join(meta.GetRootPath(), cipherFile), filepath.Join(meta.GetRootPath(), cipherRoot))
        util.RenamePath(configPathBak, configPath)
    }
    return configuration, err
}

func decryptProfileProjectId(conf *Configuration) error {
    if len(conf.Profiles) > 0 {
        var profilesNew []Profile
        for _, profile := range conf.Profiles {
            profile.config = conf
            projectId, err := profile.GetProjectId()
            if err != nil {
                return err
            }
            profile.ProjectId = projectId
            profilesNew = append(profilesNew, profile)
        }
        conf.Profiles = profilesNew
    }
    return nil
}

func getInitParam(paramMap meta.UserParams, paramKey string) error {
    var inputStr string
    var input []byte
    var err error

    if value, ok := AKSKConfigureParamMessage[paramKey]; ok {
        fmt.Print(value)
    }
    if paramKey == SecretKey {
        input, err = term.ReadPassword(int(os.Stdin.Fd()))
    } else {
        reader := bufio.NewReader(os.Stdin)
        input, _, err = reader.ReadLine()
    }
    if err != nil {
        return util.UseError.FormatError(err)
    }
    inputStr = strings.TrimSpace(string(input))
    if paramKey == Region && inputStr != util.NullString {
        isMatch, err := regexp.MatchString(ConfigureInitRegExp[paramKey], inputStr)
        if err != nil || !isMatch {
            return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, "Region Name", SupportAuthUrl))
        }
    }
    if util.IsElemInSlice(paramKey, []string{AccessKey, SecretKey}) {
        if inputStr == util.NullString {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, paramKey))
        }
        if err := checkAKSKLen(paramKey, inputStr); err != nil {
            return util.UseError.FormatError(err)
        }
    }
    paramMap[paramKey] = &meta.UserParamValue{Value: inputStr}
    if paramKey == SecretKey {
        fmt.Println(strings.Repeat(util.Asterisk, len(inputStr)))
    }
    return nil
}

func checkAKSKLen(key string, inputStr string) error {
    if key == AccessKey && len(inputStr) > configureParamsLen[AccessKey] {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, key, strconv.Itoa(configureParamsLen[AccessKey])))
    }
    if key == SecretKey && len(inputStr) > configureParamsLen[SecretKey] {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, key, strconv.Itoa(configureParamsLen[SecretKey])))
    }
    return nil
}

// 交互式初始化配置
func InteractiveInitConfig(params meta.UserParams) {
    if util.InteractiveMode {
        util.Warnln(util.GetMessage(util.MSG_INTER_COMMAND_CAN_NOT_EXECUTE_IN_INTER_MODE_ERROR))
        return
    }
    cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    rootPath := filepath.Join(meta.GetRootPath(), cipherRoot)

    if IsPathExist(cipherPath, configPath, rootPath) {
        if !IsMutual {
            if !isNeedInit(cipherPath, configPath, rootPath) {
                return
            }
        } else {
            util.RemovePath(cipherPath, configPath, rootPath)
            IsMutual = false
        }
    }

    util.Warnln(util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_TIP, SupportAuthUrl))
    util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_TIP, SupportAuthUrl))
    key := configureInitParams
    length := len(key)
    paramMap := make(meta.UserParams, length)
    for index := 0; index < length; index++ {
        for flag := 0; ; flag++ {
            err := getInitParam(paramMap, key[index])
            if err == nil {
                break
            }
            if key[index] == SecretKey {
                fmt.Println()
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
    NormalInit(paramMap)
}

func isNeedInit(cipherPath, configPath, rootPath string) bool {
    if util.CheckCloudShell() {
        util.WarnWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE_CLOUDSHELL))
    } else {
        util.WarnWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE))
    }
    flag, err := ReadUserConfirm()
    if err != nil {
        util.UseError.Errorln(util.GetMessage(util.MSG_INVALID_PARAMETER))
        return false
    }
    if !flag {
        util.Warnln(util.GetMessage(util.MSG_CANCELED_INITIALIZE))
        return false
    }
    util.RemovePath(cipherPath, configPath, rootPath)
    return true
}

// 校验系统命令的入参的value值是否规范
func CheckSystemParamValue(userParams meta.UserParams, sysParam []string, isSetOperate bool) error {
    if isSetOperate && len(sysParam) > 0 && len(userParams) == 0 {
        return util.UseError.FormatError(util.GetMessage(util.MSG_PARAM_NO_ERROR))
    }
    if err := checkParams(userParams, sysParam); err != nil {
        return err
    }
    customFlagKey, flagValue := GetReservedParamValue(userParams, CustomFlag)
    if isSetOperate && flagValue.Value == TrueStr {
        // 当已输入--custom=true时，不能传入除profile之外的参数
        profileFieldKey, _ := GetReservedParamValue(userParams, ProfileField)
        if profileFieldKey != util.NullString {
            if len(userParams) > 2 {
                return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, customFlagKey, profileFieldKey))
            }
        } else if len(userParams) > 1 {
            return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, customFlagKey, ProfileField))
        }
    } else if flagValue.Value == FalseStr {
        // 当命令中有--custom-key=xx时，--custom的取值必须为true
        customParamKey, _ := GetReservedParamValue(userParams, customKey)
        if customParamKey != util.NullString {
            return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CUSTOM_MUST_BE_TRUE_WHEN_CUSTOM_KEY_INPUTED_ERROR, customParamKey, customFlagKey))
        }
    }
    // AK/SK必须同时传入
    if AnyTargetParamExist(AkSkAuthentication, userParams) {
        if err := AllParamForAkSkExist(userParams); err != nil {
            return util.UseError.FormatError(err)
        }
    }
    if AnyTargetParamExist(DelegatingAuthentication, userParams) {
        if err := AllParamForAgencyExist(userParams); err != nil {
            return util.UseError.FormatError(err)
        }
    }
    sourceProfileKey, sourceProfileName := GetReservedParamValue(userParams, SourceProfile)
    if sourceProfileKey != util.NullString {
        _, err := SourceProfileValid(userParams, sourceProfileName.Value)
        return err
    }
    return nil
}

// 校验cli-source-profile的配置项是否存在,是否与命令中或默认配置项同名
func SourceProfileValid(paramMap meta.UserParams, sourceProfileName string) (Profile, error) {
    var sourceProfile Profile
    configuration, err := GetConfiguration()
    if err != nil {
        if NoConfigExistError(err.Error()) {
            return sourceProfile, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, sourceProfileName))
        }
        return sourceProfile, err
    }

    profileFieldKey, profileFieldName := GetReservedParamValue(paramMap, ProfileField)
    if profileFieldKey == util.NullString {
        profileFieldName.Value = configuration.CurrentProfile
    }
    if profileFieldName.Value == sourceProfileName {
        return sourceProfile, util.UseError.FormatError(util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_ITSELF_ERROR))
    }
    var ok bool
    sourceProfile, ok = configuration.GetProfile(sourceProfileName)
    if !ok {
        return sourceProfile, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, sourceProfileName))
    }
    if sourceProfile.AuthMode == meta.Agency {
        return sourceProfile, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AGENCY_MODE_ERROR, sourceProfileName))
    }
    // 生产环境暂不支持使用AKSK或ecsAgency模式的配置项作为cli-source-profile来获取委托方的token
    if !util.InnerFlag && (sourceProfile.AuthMode == meta.AkSk || sourceProfile.AuthMode == meta.EcsAgency) {
        return sourceProfile, util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AK_OR_ECSAG_MODE_ERROR, string(sourceProfile.AuthMode), sourceProfileName))
    }
    if err := sourceProfile.IsValid(); err != nil {
        return sourceProfile, util.UseError.FormatError(err)
    }
    return sourceProfile, nil
}

// 已知存在AKSK相关认证参数的情况下,检查与AKSK认证模式相关的参数是否输入完整
func AllParamForAkSkExist(paramMap meta.UserParams) error {
    accessKeyName, _ := GetReservedParamValue(paramMap, AccessKey)
    secretKeyName, _ := GetReservedParamValue(paramMap, SecretKey)
    if accessKeyName == util.NullString || secretKeyName == util.NullString {
        if accessKeyName == util.NullString {
            accessKeyName = AccessKeyWithCli
        }
        if secretKeyName == util.NullString {
            secretKeyName = SecretKeyWithCli
        }
        if securityTokenKey, _ := GetReservedParamValue(paramMap, SecurityToken); securityTokenKey != util.NullString {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, accessKeyName+util.Comma+secretKeyName+util.Comma+securityTokenKey))
        }
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, accessKeyName+util.Comma+secretKeyName))
    }
    return nil
}

// 已知存在agency相关认证参数的情况下,检查与agency认证模式相关的参数是否输入完整
func AllParamForAgencyExist(paramMap meta.UserParams) error {
    agencyDomainIdKey, _ := GetReservedParamValue(paramMap, AgencyDomainId)
    agencyDomainNameKey, _ := GetReservedParamValue(paramMap, AgencyDomainName)
    agencyNameKey, _ := GetReservedParamValue(paramMap, AgencyName)
    if (agencyDomainIdKey == util.NullString && agencyDomainNameKey == util.NullString) || agencyNameKey == util.NullString {
        if sourceProfileName, _ := GetReservedParamValue(paramMap, SourceProfile); sourceProfileName != util.NullString {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName+util.Comma+SourceProfile))
        }
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName))
    }
    return nil
}

func checkParams(userParams meta.UserParams, sysParam []string) error {
    var profile *Profile
    var err error
    for _, standardParam := range sysParam {
        paramKey, userParamValue := getReservedParamAndDeleteRedundant(userParams, standardParam)
        if paramKey == util.NullString {
            continue
        }
        if !userParamValue.IsCustom {
            err = checkSysParamValueValid(standardParam, paramKey, userParamValue)
            if err != nil {
                return util.UseError.FormatError(err.Error())
            }
            continue
        }
        if profile == nil {
            customProfile, err := getSystemCommandCustomProfile(userParams)
            if err != nil {
                return InjectTwoMessageForExistError(err.Error(), util.MSG_CUSTOM_PARAM_PARSE_ERROR, paramKey)
            }
            profile = &customProfile
        }
        err = GetCustomParamValue(*profile, paramKey, userParamValue)
        if err != nil {
            return err
        }
        userParams[paramKey] = userParamValue
        err = checkSysParamValueValid(standardParam, paramKey, userParamValue)
        if err != nil {
            return util.UseError.FormatError(err.Error())
        }
    }
    return nil
}

// 对于已存在的err,向其错误分类标志和内容之间插入新的信息,新的信息格式为xxx%sxxx:%s,并返回新的error
func InjectTwoMessageForExistError(errMessage, injectMess, injectWord string) error {
    if strings.Contains(errMessage, string(util.OpenApiError)) {
        return util.OpenApiError.FormatError(util.GetMessageWithTwoParam(injectMess, injectWord, strings.ReplaceAll(errMessage, string(util.OpenApiError), util.NullString)))
    }
    if strings.Contains(errMessage, string(util.UseError)) {
        return util.UseError.FormatError(util.GetMessageWithTwoParam(injectMess, injectWord, strings.ReplaceAll(errMessage, string(util.UseError), util.NullString)))
    }
    if strings.Contains(errMessage, string(util.CliError)) {
        return util.CliError.FormatError(util.GetMessageWithTwoParam(injectMess, injectWord, strings.ReplaceAll(errMessage, string(util.CliError), util.NullString)))
    }
    return util.UseError.FormatError(util.GetMessageWithTwoParam(injectMess, injectWord, errMessage))
}

// 校验系统参数的值是否合法
func checkSysParamValueValid(standardParam, paramKey string, userParamValue *meta.UserParamValue) error {
    if valueSlice, ok := SystemParamValue[standardParam]; ok {
        if !util.IsElemInSlice(userParamValue.Value, valueSlice) {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, paramKey, BracketSliceToString(valueSlice)))
        }
    }
    if keyLen, ok := configureParamsLen[standardParam]; ok {
        if len(userParamValue.Value) > keyLen {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, paramKey, strconv.Itoa(keyLen)))
        }
    }
    if err := checkTimeout(standardParam, paramKey, userParamValue); err != nil {
        return err
    }

    if standardParam == RetryCount {
        if _, err := CheckRetryCount(paramKey, userParamValue); err != nil {
            return err
        }
    }
    if operationFunc, ok := LogCheckOperations[standardParam]; ok {
        err := operationFunc(paramKey, userParamValue)
        if err != nil {
            return err
        }
    }
    if regExp, ok := ConfigureInitRegExp[standardParam]; ok {
        if isMatch, err := regexp.MatchString(regExp, userParamValue.Value); err != nil || !isMatch {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, paramKey, SupportAuthUrl))
        }
    }
    return nil
}

func checkTimeout(standardParam, paramKey string, userParamValue *meta.UserParamValue) error {
    if standardParam == ReadTimeout || standardParam == ConnectTimeout {
        timeout, err := strconv.Atoi(userParamValue.Value)
        if err != nil || timeout <= 0 {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d", MinTimeout)))
        }
        userParamValue.IntValue = timeout
    }
    return nil
}

// 校验retryCount参数是否合法
func CheckRetryCount(paramKey string, userParamValue *meta.UserParamValue) (int, error) {
    retryCount, err := strconv.Atoi(userParamValue.Value)
    if err != nil || retryCount < MinRetryCount || retryCount > MaxRetryCount {
        return retryCount, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d; max.: %d", MinRetryCount, MaxRetryCount)))
    }
    userParamValue.IntValue = retryCount
    return retryCount, nil
}

// 查看配置项
func Show(paramMap meta.UserParams) {
    configuration, err := GetConfiguration()
    if err != nil {
        util.Errorln(err)
        return
    }
    var getCurrentProfile bool
    profileKey, profileName := GetReservedParamValue(paramMap, ProfileField)
    if profileKey == util.NullString {
        getCurrentProfile = true
        profileName.Value = configuration.CurrentProfile
    }
    profile, ok := configuration.GetProfile(profileName.Value)
    if !ok {
        if getCurrentProfile {
            util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, profileName.Value))
        } else {
            util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value))
        }
        return
    }
    _, customFlagValue := GetReservedParamValue(paramMap, CustomFlag)
    if customFlagValue.Value == TrueStr {
        err = processSensitiveCustomValue(&profile)
    } else {
        profile.CustomParam = nil
        err = processSensitiveValue(&profile)
    }
    if err != nil {
        util.CliError.Errorln(err)
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
        return
    }
    var jsonStr []byte
    if customFlagValue.Value == TrueStr {
        jsonStr, err = getJsonByte(profile.CustomParam)
    } else {
        jsonStr, err = getJsonByte(profile)
    }
    if err != nil {
        util.CLIDebug("Failed to marshal profile. Cause: " + err.Error())
        util.CliError.Errorln(err.Error())
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
    }
    printResultByOutPutParams(paramMap, jsonStr, nil)
}

// 根据输出参数打印结果：表格化输出 或 对json结构体的内容进行JMESPath查询过滤
func printResultByOutPutParams(paramMap meta.UserParams, jsonStr []byte, write io.Writer) {
    outputInfo := BuildInitOutputInfo()
    outputValues := GetOutPutParamsFromMap(outputInfo, paramMap)
    OutputInFormat(outputValues, jsonStr, outputInfo, write)
}

func OutputInFormat(outputValues map[string]string, jsonStr []byte, outputInfo *util.OutputInfo, write io.Writer) {
    if outputValues[util.QueryWithCli] != util.NullString && outputValues[util.OutputWithCli] == util.NullString {
        outputValues[util.OutputWithCli] = util.JsonFormat
    }
    if outputValues[util.OutputWithCli] != util.NullString {
        if err := CheckOutputFormatParams(outputValues, outputInfo); err != nil {
            util.UseError.Errorln(err.Error())
            return
        }
        Output := &util.Output{Format: outputValues[util.OutputWithCli], Query: outputValues[util.QueryWithCli], RowNumber: outputValues[OutputNum]}
        util.FormatOutput(Output, string(jsonStr), write)
    } else {
        if outputValues[OutputRows] == util.NullString && outputValues[OutputCols] == util.NullString {
            // 对json结果进行JMESPath查询过滤并输出
            outputInfo.FilterExpression = outputValues[JsonFilter]
            JMESPathAndPrintln(jsonStr, outputInfo, write)
        } else {
            if outputValues[JsonFilter] != util.NullString {
                util.UseError.Errorln(util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR))
                return
            }
            // 表格化输出
            if outputValues[OutputNum] != util.NullString && !util.IsElemInSlice(outputValues[OutputNum], BoolValueList) {
                util.UseError.Errorln(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, outputInfo.TableNumKey, util.LeftBracket+strings.Join(BoolValueList, util.VerticalLine)+util.RightBracket))
                return
            }
            buildTableParamAndOutput(outputInfo, outputValues, string(jsonStr))
        }
    }
}

func CheckOutputFormatParams(outputValues map[string]string, outputInfo *util.OutputInfo) error {
    if len(outputValues[OutputRows]) != 0 || len(outputValues[OutputCols]) != 0 {
        if len(outputValues[JsonFilter]) == 0 {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIP, outputInfo.TableRowsKey+util.RefSeparator+outputInfo.TableColsKey))
        } else {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIP, outputInfo.JsonFilterKey+util.RefSeparator+outputInfo.TableRowsKey+util.RefSeparator+outputInfo.TableColsKey))
        }
    } else {
        if len(outputValues[JsonFilter]) != 0 {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIP, outputInfo.JsonFilterKey))
        }
    }

    if !util.IsElemInSlice(outputValues[util.OutputWithCli], OutputFormatList) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, BracketSliceToString(OutputFormatList)))
    }
    if len(outputValues[OutputNum]) != 0 {
        if outputValues[util.OutputWithCli] != util.TableFormat {
            return fmt.Errorf(util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR))
        }
        if !util.IsElemInSlice(outputValues[OutputNum], BoolValueList) {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, outputInfo.TableNumKey, util.LeftBracket+strings.Join(BoolValueList, util.VerticalLine)+util.RightBracket))
        }
    }
    return nil
}

// 构造初始的outputInfo对象
func BuildInitOutputInfo() *util.OutputInfo {
    return &util.OutputInfo{OutputFormat: util.RawFormat, TableColsKey: OutputColsWithCli, TableRowsKey: OutputRowsWithCli, JsonFilterKey: JsonFilterWithCli}
}

// 对结果进行JMESPath查询过滤
func JMESPathAndPrintln(jsonStr []byte, outputInfo *util.OutputInfo, write io.Writer) {
    if outputInfo.FilterExpression == util.NullString {
        util.FormatPrintJsonResult(string(jsonStr), write)
        return
    }
    var dateMap interface{}
    err := json.Unmarshal(jsonStr, &dateMap)
    if err != nil {
        util.Warnln(util.GetMessageWithOneParam(util.MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, err.Error()))
        util.FormatPrintJsonResult(string(jsonStr), write)
        return
    }
    filteredJsonResult := util.GetFilteredJsonResult(dateMap, string(jsonStr), outputInfo)
    util.FormatPrintJsonResult(filteredJsonResult, write)
}

func processSensitiveValue(profile *Profile) error {
    if profile.AccessKeyId != util.NullString {
        accessKey, err := profile.GetEncryptAccessKeyId()
        if err != nil {
            return err
        }
        profile.AccessKeyId = util.Anonymize(accessKey)
    }
    if profile.SecretAccessKey != util.NullString {
        profile.SecretAccessKey = util.AnonymousString
    }
    if profile.XAuthToken != util.NullString {
        profile.XAuthToken = util.AnonymousString
    }
    if profile.SecurityToken != util.NullString {
        profile.SecurityToken = util.AnonymousString
    }
    return nil
}

func getJsonByte(config interface{}) ([]byte, error) {
    jsonByte, err := json.Marshal(config) // 转换成JSON返回的是byte[]
    if err != nil {
        util.CLIDebug("Failed to marshal profile. Cause: " + err.Error())
        return nil, err
    }
    return jsonByte, nil
}

// 配置项列表查询
func List(paramMap meta.UserParams) {
    configuration, err := GetConfiguration()
    if err != nil {
        util.Errorln(err)
        return
    }

    profiles := configuration.Profiles
    var customsConfig CustomsConfig
    _, customFlagValue := GetReservedParamValue(paramMap, CustomFlag)
    if customFlagValue.Value == TrueStr {
        customsConfig = CustomsConfig{Language: configuration.Language, CurrentProfile: configuration.CurrentProfile, CustomList: []CustomList{}}
        for i := range profiles {
            profiles[i].config = &configuration
            err = processSensitiveCustomValue(&profiles[i])
            if err != nil {
                util.CliError.Errorln(err)
                util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
                return
            }
            customsConfig.CustomList = append(customsConfig.CustomList, CustomList{ProfileName: profiles[i].ProfileName,
                Customs: profiles[i].CustomParam})
        }
    } else {
        for i := range profiles {
            profiles[i].config = &configuration
            profiles[i].CustomParam = nil
            err = processSensitiveValue(&profiles[i])
            if err != nil {
                util.CliError.Errorln(err)
                util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
                return
            }
        }
    }
    var jsonStr []byte
    if customFlagValue.Value == TrueStr {
        jsonStr, err = getJsonByte(customsConfig)
    } else {
        configuration.Crypter = util.NullString
        configuration.Nonce = util.NullString
        jsonStr, err = getJsonByte(configuration)
    }
    if err != nil {
        util.CLIDebug("Failed to marshal the configuration: " + err.Error())
        util.CliError.Errorln(err.Error())
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
    }
    printResultByOutPutParams(paramMap, jsonStr, nil)
}

func buildTableParamAndOutput(outputInfo *util.OutputInfo, outputValues map[string]string, body string) {
    outputInfo.OutputFormat = util.TableFormat
    cols, rows := GetColAndRowValues(outputValues)
    outputInfo.FilterExpression = rows
    outputInfo.Fields = cols
    util.TableOutput(body, outputInfo)
}

// 删除指定配置项或其custom参数
func Delete(paramMap meta.UserParams) {
    configuration, err := GetConfiguration()
    if err != nil {
        util.Errorln(err)
        return
    }
    profileKey, profileName := GetReservedParamValue(paramMap, ProfileField)
    if profileKey == util.NullString {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, ProfileFieldWithCli))
        return
    }
    // 若该profile不存在，直接返回，并且输出提示信息，该profile不存在
    if configuration.getProfileIndex(profileName.Value) == IndexInitValue {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value))
        return
    }
    _, customFlag := GetReservedParamValue(paramMap, CustomFlag)
    customParamKey, customParamValue := GetReservedParamValue(paramMap, customKey)
    if customFlag.Value == TrueStr || customParamKey != util.NullString {
        deleteProfileCustomParam(configuration, profileName.Value, customParamValue.Value)
        return
    }
    // cloushell场景下删除'default'配置项时进行确认
    if !IsMutual && profileName.Value == DefaultProfile && util.CheckCloudShell() {
        util.WarnWithOutLineWrap(util.GetMessage(util.MSG_DELETE_DEFAULT_PROFILE_IN_CLOUDSHELL_TIP))
        flag, err := ReadUserConfirm()
        if err != nil {
            util.UseError.Errorln(util.GetMessage(util.MSG_INVALID_PARAMETER))
            return
        }
        if !flag {
            util.Warnln(util.GetMessage(util.MSG_CANCELED_DELETE_DEFAULT_PROFILE))
            util.CliLogWarning(util.GetMessage(util.MSG_CANCELED_DELETE_DEFAULT_PROFILE))
            return
        }
    }
    IsMutual = false
    deleteProfile(configuration, profileName.Value)
}

func deleteProfile(configuration Configuration, profileName string) {
    configuration.deleteProfile(profileName)
    if configuration.isEmpty() {
        deleteConfiguration()
        util.Infoln(util.GetMessage(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS))
        util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS))
    } else {
        if profileName == configuration.CurrentProfile {
            // 将第一个profile设为当前的
            configuration.CurrentProfile = configuration.Profiles[0].ProfileName
        }
        err := saveConfiguration(configuration)
        if err != nil {
            util.Errorln(err.Error())
            return
        }
        util.Infoln(util.GetMessageWithTwoParam(util.MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, profileName, configuration.CurrentProfile))
        util.CliLogInfo(util.GetMessageWithTwoParam(util.MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, profileName, configuration.CurrentProfile))
    }
}

// 删除所有配置项及其custom参数
func clearAllConfigure(paramMap meta.UserParams) {
    cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    rootPath := filepath.Join(meta.GetRootPath(), cipherRoot)
    var needRemovePath []string
    var notExistPathNum int
    for _, path := range []string{cipherPath, configPath, rootPath} {
        _, err := os.Stat(path)
        if err != nil && os.IsNotExist(err) {
            notExistPathNum++
            continue
        }
        needRemovePath = append(needRemovePath, path)
    }
    if notExistPathNum == configFileOrDirPathNub {
        util.Warnln(util.GetMessage(util.MSG_NO_CONFIGURE_TO_CLEAR_TIP))
        return
    }
    util.WarnWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_CLEAR_CONFIGURE))
    deleteAll, err := ReadUserConfirm()
    if err != nil {
        util.UseError.Errorln(util.GetMessage(util.MSG_INVALID_PARAMETER))
        return
    }
    if !deleteAll {
        util.Warnln(util.GetMessage(util.MSG_CANCELED_DELETE_ALL_PROFILES))
        return
    }
    for _, path := range needRemovePath {
        err := os.RemoveAll(path)
        if err == nil {
            continue
        }
        if os.IsPermission(err) {
            if path == rootPath {
                util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIGURE_CLEAR_ROOT_DIR_FAILED_BY_PERMISSION_ERROR, path))
            } else if path == configPath {
                util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIGURE_CLEAR_CONFIG_FAILED_BY_PERMISSION_ERROR, path))
            } else {
                util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIGURE_CLEAR_CIPHER_FAILED_BY_PERMISSION_ERROR, meta.GetRootPath()))
            }
        } else {
            util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIGURE_CLEAR_FAILED_ERROR, err.Error()))
        }
        return
    }
    util.Infoln(util.GetMessage(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS))
    util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS))
}

// 检查配置文件格式是否正确
func CheckConfigureFormat(paramMap meta.UserParams) {
    _, err := GetConfiguration()
    if err != nil {
        util.Errorln(err)
        return
    }
    util.Infoln(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
    util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
}

// 从map中获取目标预留的OutPut相关CLI系统参数的值，有cli-xx时取cli-xx的值，没有cli-xx时取原预留系统参数的值，两者都有时提示用户cli-xx优先识别
func GetOutPutParamsFromMap(outputInfo *util.OutputInfo, paramMap meta.UserParams) map[string]string {
    targetValue := make(map[string]string)
    if len(paramMap) == 0 {
        return targetValue
    }

    for _, outputFormatParam := range OutputFormatParams {
        paramKey, paramValue := getReservedParamAndDeleteRedundant(paramMap, outputFormatParam)
        SetOutputParamKey(outputInfo, paramKey)
        targetValue[outputFormatParam] = paramValue.Value
    }
    return targetValue
}

func SetOutputParamKey(outputInfo *util.OutputInfo, paramKey string) {
    if paramKey == OutputColsWithCli || paramKey == OutputCols {
        outputInfo.TableColsKey = paramKey
    } else if paramKey == OutputRowsWithCli || paramKey == OutputRows {
        outputInfo.TableRowsKey = paramKey
    } else if paramKey == OutputNumWithCli || paramKey == OutputNum {
        outputInfo.TableNumKey = paramKey
    } else if paramKey == JsonFilterWithCli || paramKey == JsonFilter {
        outputInfo.JsonFilterKey = paramKey
    }
}

// 读取文件，根据文件类型封装
func readConfigureFile(filePath string, configuration *Configuration) error {
    info, err := os.Stat(filePath)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR, filePath))
        } else if os.IsNotExist(err) {
            return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR))
        }
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_READ_CONFIG_CONFIGURATION_ERROR, err.Error(), filePath))
    }
    if info.Size() > util.MaxMetadataFileSize {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_OVERSIZE_ERROR, filePath))
    }
    configBytes, err := ioutil.ReadFile(filePath)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_PERMISSION_ERROR, filePath))
        }
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_READ_CONFIG_CONFIGURATION_ERROR, err.Error(), filePath))
    }
    if err = json.Unmarshal(configBytes, configuration); err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_FORMAT_ERROR, filePath))
    }
    return nil
}

// 从入参中获取表格打印的字段和层级数据
func GetColAndRowValues(tableParam map[string]string) ([]string, string) {
    var cols []string
    if !strings.EqualFold(tableParam[OutputNum], FalseStr) {
        cols = append(cols, util.TableNum)
    }
    if len(tableParam[OutputCols]) > 0 {
        colParamSlice := strings.Split(tableParam[OutputCols], util.Comma)
        cols = append(cols, colParamSlice...)
    }
    var rows string
    if len(tableParam[OutputRows]) > 0 {
        rows = strings.ReplaceAll(tableParam[OutputRows], util.OneSpaceStr, util.NullString)
    }
    return cols, rows
}

// 跟用户确认是否跳过认证
func AskSkipSecureVerify(isConfig bool) (bool, error) {
    if isConfig {
        util.WarnWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_CONFIG_SKIP_SECURE_VERIFY))
    } else {
        util.WarnWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_SKIP_SECURE_VERIFY))
    }
    skipValue, err := ReadUserConfirm()
    if err != nil {
        return skipValue, fmt.Errorf(util.GetMessage(util.MSG_INVALID_PARAMETER))
    }
    if !skipValue {
        util.Warnln(util.GetMessage(util.MSG_CANCELED_SKIP_SECURE_VERIFY))
    }
    return skipValue, nil
}
