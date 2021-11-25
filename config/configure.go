// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package config

import (
    "bufio"
    "bytes"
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
    "time"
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
    if util.InnerRequestFlag {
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

func (conf *Configuration) setLanguage(language string) {
    conf.Language = language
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
    cryptKey, err := getEncryptCryptKey(decryptCryptKey, rootCryptKey, nonceStr)
    if err != nil {
        util.CLIDebug("Failed to obtain message when saving configuration file.")
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR)))
        return util.CliError.FormatError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR))
    }
    configuration.Crypter = cryptKey
    configBytes, err := json.MarshalIndent(configuration, util.NullString, util.Tabs)
    if err != nil {
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_FORMAT_ERROR)))
        return util.CliError.FormatError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_FORMAT_ERROR))
    }
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    if err = ioutil.WriteFile(configPath, configBytes, 0600); err != nil {
        if os.IsPermission(err) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR, configPath))
        }
        if os.IsNotExist(err) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR, configPath))
        }
        if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR, configPath))
        }
        return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR, err.Error()))
    }
    return nil
}

// 写入配置文件到本地，并根据异常返回相应信息
func writeConfigureFileToLocal(filename string, data []byte, perm os.FileMode) error {
    err := ioutil.WriteFile(filename, data, perm)
    if err != nil {
        if os.IsPermission(err) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_OTHER_FILE_DIR_PERMISSION_ERROR, meta.GetRootPath()))
        }
        if os.IsNotExist(err) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR, meta.GetRootPath()))
        }
        if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR, meta.GetRootPath()))
        }
        return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR, err.Error()))
    }
    return nil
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
        if err := profile.SetEncryptAkAndSk(AccessKey, profile.AccessKeyId, SecretKey, profile.SecretAccessKey); err != nil {
            return err
        }
        if err := profile.SetEncryptToken(XAuthToken, profile.XAuthToken); err != nil {
            return err
        }
        if err := profile.SetEncryptSecurityToken(SecurityToken, profile.SecurityToken); err != nil {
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
    if util.InnerRequestFlag {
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
            if util.InnerRequestFlag {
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
    key := configureInitParamForCheck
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

// 判断是否存在该路径
func IsPathExist(paths ...string) bool {
    for _, path := range paths {
        if _, err := os.Stat(path); !os.IsNotExist(err) {
            if err != nil {
                util.CLIDebug("Failed to check whether the file path exists.")
            }
            return true
        }
    }
    return false
}

// 判断map中某个key是否存在及它的值是否为空
func IsKeyEmpty(paramMap map[string]string, key string) bool {
    paramValue, ok := paramMap[key]
    return !ok || paramValue == util.NullString
}

func getMode(isAkSkEmpty bool) string {
    if isAkSkEmpty {
        return string(meta.XAuthToken)
    }
    return string(meta.AkSk)
}

func checkNewSet(paramMap meta.UserParams) error {
    accessKeyName, accessKeyValue := GetReservedParamValue(paramMap, AccessKey)
    secretKeyName, secretKeyValue := GetReservedParamValue(paramMap, SecretKey)
    xAuthTokenKey, xAuthTokenValue := GetReservedParamValue(paramMap, XAuthToken)
    if (accessKeyName == util.NullString || secretKeyName == util.NullString) && xAuthTokenKey == util.NullString {
        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR))
    }
    modeKey, modeValue := GetReservedParamValue(paramMap, Mode)
    if modeKey == util.NullString {
        modeValue.Value = getMode(accessKeyName == util.NullString && secretKeyName == util.NullString)
        paramMap[Mode] = modeValue
        return nil
    }
    if (len(accessKeyValue.Value) == 0 || len(secretKeyValue.Value) == 0) && modeValue.Value == string(meta.AkSk) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli))
    }

    if len(xAuthTokenValue.Value) == 0 && modeValue.Value == string(meta.XAuthToken) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, string(meta.XAuthToken), XAuthTokenWithCli))
    }
    return nil
}

// 如果要修改AK/SK,需要校验之前的AK/SK参数
func checkOldAkSk(accessParamValue, secretParamValue string, profile *Profile) error {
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
    if accessKeyId == accessParamValue && secretAccessKey == secretParamValue {
        return nil
    }

    accessKey := util.Anonymize(accessKeyId)
    util.Warnln(util.GetMessageWithOneParam(util.MSG_AKSK_OVERWRITE_TIP, accessKey))
    return nil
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
    if _, regionValue := GetReservedParamValue(paramMap, Region); regionValue.Value != util.NullString {
        profile.Region = regionValue.Value
    }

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
    accessParamKey, accessParamValue := GetReservedParamValue(paramMap, AccessKey)
    secretParamKey, secretParamValue := GetReservedParamValue(paramMap, SecretKey)
    if accessParamKey != util.NullString && secretParamKey != util.NullString {
        if err := checkOldAkSk(accessParamValue.Value, secretParamValue.Value, profile); err != nil {
            util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
            return util.CliError.FormatError(err)
        }
        if err := profile.SetEncryptAkAndSk(accessParamKey, accessParamValue.Value, secretParamKey, secretParamValue.Value); err != nil {
            util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
            return util.CliError.FormatError(err)
        }
    }

    xAuthTokenKey, xAuthTokenValue := GetReservedParamValue(paramMap, XAuthToken)
    if err := profile.SetEncryptToken(xAuthTokenKey, xAuthTokenValue.Value); err != nil {
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
        return util.CliError.FormatError(err)
    }

    securityTokenKey, securityTokenValue := GetReservedParamValue(paramMap, SecurityToken)
    if err := profile.SetEncryptSecurityToken(securityTokenKey, securityTokenValue.Value); err != nil {
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
        return util.CliError.FormatError(err)
    }
    return nil
}

// 从map中获取cli系统参数的值,带cli-前缀的优先
func GetReservedParamValueAndWarning(paramMap meta.UserParams, param string, isAutoComplete bool) (string, *meta.UserParamValue) {
    userParamValue, hasParam := paramMap[param]
    paramWithCli, ok := ReservedParamLib[param]
    if ok {
        cliUserParamValue, hasCliParam := paramMap[paramWithCli]
        if hasCliParam {
            if !hasParam {
                return paramWithCli, cliUserParamValue
            }

            if !isAutoComplete && userParamValue.ParamType != meta.ApiTypeParam {
                util.Warnln(util.GetMessageWithThreeParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP, paramWithCli, param, paramWithCli))
            }
            userParamValue.ParamType = meta.ApiTypeParam
            return paramWithCli, cliUserParamValue
        }
    }
    if hasParam {
        return param, userParamValue
    }
    return util.NullString, &meta.UserParamValue{}
}

// 从map中获取cli系统参数的值,带cli-前缀的优先
func GetReservedParamValue(paramMap meta.UserParams, param string) (string, *meta.UserParamValue) {
    reservedParamKey, ok := ReservedParamLib[param]
    if ok {
        paramValue, ok := paramMap[reservedParamKey]
        if ok {
            return reservedParamKey, paramValue
        }
    }
    if paramValue, ok := paramMap[param]; ok {
        return param, paramValue
    }
    return util.NullString, &meta.UserParamValue{}
}

// 获取入参中的目标系统参数值和其对应的key,带cli-前缀的优先;cli-xx和xx同时存在时,提示cli-xx优先使用,同时从map中删除xx
func getReservedParamAndDeleteRedundant(paramMap meta.UserParams, param string) (string, *meta.UserParamValue) {
    userParamValue, hasParam := paramMap[param]
    paramWithCli, ok := ReservedParamLib[param]
    if ok {
        cliUserParamValue, hasCliParam := paramMap[paramWithCli]
        if hasCliParam {
            if hasParam && userParamValue.ParamType != meta.ApiTypeParam {
                userParamValue.ParamType = meta.ApiTypeParam
                util.Warnln(util.GetMessageWithThreeParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP, paramWithCli, param, paramWithCli))
                delete(paramMap, param)
            }
            return paramWithCli, cliUserParamValue
        }
    }
    if hasParam {
        return param, userParamValue
    }
    return util.NullString, &meta.UserParamValue{}
}

// 修改配置文件
func ModifyConfiguration(configuration Configuration, profileName string, paramMap meta.UserParams) error {
    if profileName == util.NullString {
        profileName = configuration.CurrentProfile
    }
    _, langValue := GetReservedParamValue(paramMap, Lang)
    if len(langValue.Value) > 0 {
        configuration.setLanguage(langValue.Value)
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

// 增加或修改配置信息
func SetConfigure(paramMap meta.UserParams) {
    if _, customFlagValue := GetReservedParamValue(paramMap, CustomFlag); customFlagValue.Value == TrueStr {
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
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    if _, err := os.Stat(configPath); os.IsNotExist(err) {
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
        if len(profileFieldKey) != 0 {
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
    accessParamKey, _ := GetReservedParamValue(userParams, AccessKey)
    secretParamKey, _ := GetReservedParamValue(userParams, SecretKey)
    if len(accessParamKey) == 0 && len(secretParamKey) != 0 {
        return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AccessKeyWithCli, secretParamKey))
    }
    if len(accessParamKey) != 0 && len(secretParamKey) == 0 {
        return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_AKSK_MUST_ERROR, accessParamKey, SecretKeyWithCli))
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
                return err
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

// 校验系统参数的值是否合法
func checkSysParamValueValid(standardParam, paramKey string, userParamValue *meta.UserParamValue) error {
    if valueSlice, ok := SystemParamValue[standardParam]; ok {
        if !util.IsElemInSlice(userParamValue.Value, valueSlice) {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, paramKey, util.LeftBracket+strings.Join(valueSlice, util.VerticalLine)+util.RightBracket))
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
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("min=%d", MinTimeout)))
        }
        userParamValue.IntValue = timeout
    }
    return nil
}

// 校验retryCount参数是否合法
func CheckRetryCount(paramKey string, userParamValue *meta.UserParamValue) (int, error) {
    retryCount, err := strconv.Atoi(userParamValue.Value)
    if err != nil || retryCount < minRetryCount || retryCount > maxRetryCount {
        return retryCount, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("min=%d,max=%d", minRetryCount, maxRetryCount)))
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
    if len(outputValues[util.OutputWithCli]) != 0 {
        if err := CheckOutputFormatParams(outputValues, outputInfo); err != nil {
            util.UseError.Errorln(err.Error())
            return
        }
        Output := &util.Output{Format: outputValues[util.OutputWithCli], Query: outputValues[util.QueryWithCli], RowNumber: outputValues[OutputNum]}
        util.FormatOutput(Output, string(jsonStr), write)
    } else {
        if len(outputValues[OutputRows]) == 0 && len(outputValues[OutputCols]) == 0 {
            // 对json结果进行JMESPath查询过滤并输出
            outputInfo.FilterExpression = outputValues[JsonFilter]
            JMESPathAndPrintln(jsonStr, outputInfo, write)
        } else {
            if len(outputValues[JsonFilter]) != 0 {
                util.UseError.Errorln(util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR))
                return
            }
            // 表格化输出
            if len(outputValues[OutputNum]) > 0 && !util.IsElemInSlice(outputValues[OutputNum], BoolValueList) {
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
            util.Warnln(util.GetMessageWithOneParam(util.MAG_CLI_OUTPUT_FIRST_TIP, outputInfo.TableRowsKey+util.RefSeparator+outputInfo.TableColsKey))
        } else {
            util.Warnln(util.GetMessageWithOneParam(util.MAG_CLI_OUTPUT_FIRST_TIP, outputInfo.JsonFilterKey+util.RefSeparator+outputInfo.TableRowsKey+util.RefSeparator+outputInfo.TableColsKey))
        }
    } else {
        if len(outputValues[JsonFilter]) != 0 {
            util.Warnln(util.GetMessageWithOneParam(util.MAG_CLI_OUTPUT_FIRST_TIP, outputInfo.JsonFilterKey))
        }
    }

    if !util.IsElemInSlice(outputValues[util.OutputWithCli], OutputFormatList) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, util.LeftBracket+strings.Join(OutputFormatList, util.VerticalLine)+util.RightBracket))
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

func FormatPrintWithOutParam(tip, command string) string {
    return fmt.Sprintf(formatWithOutParam, util.SpaceStr+tip, Usage+Colon, util.SpaceStr+command)
}

func FormatPrint(format, tip, command, prompt string) string {
    if strings.EqualFold(prompt, Params) {
        return fmt.Sprintf(format, util.SpaceStr+tip, Usage+Colon, util.SpaceStr+command, prompt+Colon)
    }
    return fmt.Sprintf(format, Description+Colon, util.SpaceStr+tip, Usage+Colon, util.SpaceStr+command, AvailableOperation+Colon)

}

func configureInitHelp(write io.Writer) {
    configureInitTip := util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)
    configureInitCommand := "hcloud configure init"
    fmt.Fprint(write, FormatPrintWithOutParam(configureInitTip, configureInitCommand))
}

func configureSetHelp(write io.Writer) {
    configureSetTip := util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)
    configureSetCommand := "hcloud configure set --cli-profile=profileName --param1=value1 ..."
    util.WritePrint(write, FormatPrint(FormatWithParams, configureSetTip, configureSetCommand, Params))
    configureHelpParamPrint(configureSetParamForCheck, write)
}

func configureListHelp(write io.Writer) {
    configureListTip := util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)
    configureListCommand := "hcloud configure list [--cli-output=table --cli-query=profiles]"
    util.WritePrint(write, FormatPrint(FormatWithParams, configureListTip, configureListCommand, Params))
    configureHelpParamPrint(ConfigureListParamForHelp, write)
}

func configureTestHelp(write io.Writer) {
    configureTestTip := util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP)
    configureTestCommand := "hcloud configure test"
    fmt.Fprint(write, FormatPrintWithOutParam(configureTestTip, configureTestCommand))
}

func configureClearHelp(write io.Writer) {
    configureDeleteAllTip := util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIP)
    configureDeleteAllCommand := "hcloud configure clear"
    fmt.Fprint(write, FormatPrintWithOutParam(configureDeleteAllTip, configureDeleteAllCommand))
}

func configureShowHelp(write io.Writer) {
    configureShowTip := util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)
    configureShowCommand := "hcloud configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]"
    fmt.Fprint(write, FormatPrint(FormatWithParams, configureShowTip, configureShowCommand, Params))
    configureHelpParamPrint(configureShowParamForHelp, write)
}

func configureHelpParamPrint(params []string, write io.Writer) {
    for _, param := range params {
        if standardParamWithCli, ok := ReservedParamLib[param]; ok {
            param = standardParamWithCli
        }
        if util.IsElemInSlice(param, IntTypeParamForHelp) {
            util.WritePrint(write, "  --%v\n    optional    int       %v\n", param, util.GetMessage(ReservedParamOptions[param]))
        } else if util.IsElemInSlice(param, BooleanTypeParamForHelp) {
            util.WritePrint(write, "  --%v\n    optional    bool      %v\n", param, util.GetMessage(ReservedParamOptions[param]))
        } else {
            util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, util.GetMessage(ReservedParamOptions[param]))
        }
    }
}

func configureDeleteHelp(write io.Writer) {
    configureDeleteTip := util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP)
    configureDeleteCommand := "hcloud configure delete --cli-profile=profileName"
    fmt.Fprint(write, FormatPrint(FormatWithParams, configureDeleteTip, configureDeleteCommand, Params))
    for _, param := range configureDeleteParamForCheck {
        if standardParamWithCli, ok := ReservedParamLib[param]; ok {
            param = standardParamWithCli
        }
        if param == ProfileFieldWithCli {
            util.WritePrint(write, "  --%v\n    required    string    %v\n", param, util.GetMessage(util.MSG_PROFILE_USAGE_TIP))
        } else if util.IsElemInSlice(param, BooleanTypeParamForHelp) {
            util.WritePrint(write, "  --%v\n    optional    bool      %v\n", param, util.GetMessage(ReservedParamOptions[param]))
        } else {
            util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, util.GetMessage(ReservedParamOptions[param]))
        }
    }
}

// configure级命令的帮助信息
func ConfigureOperationHelp(operation string, write io.Writer) {
    ShowCliInfo(write)
    util.WritePrint(write, "%s%s\n", Description, Colon)
    if operationFunc, ok := ConfigureOperationHelpMap[operation]; ok {
        operationFunc(write)
        return
    }
}

// configure帮助信息
func ConfigureHelp(write io.Writer) {
    ShowCliInfo(write)
    configureTip := util.GetMessage(util.MSG_CONFIG_HELP_TIP)
    configureCommand := "hcloud configure <operation> --param1=value1 ..."
    fmt.Fprint(write, FormatPrint(FormatWithOperations, configureTip, configureCommand, AvailableOperation))
    for _, cmd := range ConfigureCmd {
        util.NoteWrite(write, util.SpaceStr+cmd)
    }

}

// 配置语言
func SetLanguage() {
    c, err := GetConfiguration()
    if err == nil && len(c.Language) > 0 && util.IsElemInSlice(c.Language, langList) {
        util.Language = c.Language
    } else {
        // 根据时区设置默认Lang
        localTime := time.Now().Local().String()
        if strings.HasSuffix(localTime, "+0800 CST") {
            util.Language = util.LangCn
        } else {
            util.Language = util.LangEn
        }
    }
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
