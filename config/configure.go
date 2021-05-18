// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package config

import (
    "bufio"
    "bytes"
    "encoding/json"
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "os"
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
    formatWithOperations = "%s\n%s\n\n%s\n%s\n\n%s\n"
    formatWithParams     = "%s\n\n%s\n%s\n\n%s\n"
)

var timeout = map[string]int{
    ReadTimeout:    MaxReadTimeout,
    ConnectTimeout: MaxConnectTimeout,
}

// 创建Configuration对象
func CreateConfiguration() (Configuration, error) {
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate a key when creating the configuration.")
        return Configuration{}, err
    }

    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate a nonce when creating the configuration.")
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

    return Profile{ProfileName: name, config: conf}, false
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

func (conf *Configuration) setLanguage(lang string) {
    conf.Language = lang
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
            return util.CliError.FomatError(err)
        }
    }

    // 获取用于加密的根密钥
    nonceStr = configuration.Nonce
    rootCryptKey := util.CreateCryptKey(cipherKey.roots, nonceStr)
    decryptCryptKey := configuration.Crypter
    cryptKey, err := getEncryptCryptKey(decryptCryptKey, rootCryptKey, nonceStr)
    if err != nil {
        util.CLIDebug("Failed to obtain the message when saving the configuration.")
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR)))
        return util.CliError.FomatError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR))
    }
    configuration.Crypter = cryptKey
    configBytes, err := json.MarshalIndent(configuration, util.NullString, util.Tabs)
    if err != nil {
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_FORMAT_ERROR)))
        return util.CliError.FomatError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_FORMAT_ERROR))
    }
    configPath := meta.GetRootPath() + configFile
    if err = ioutil.WriteFile(configPath, configBytes, 0600); err != nil {
        if os.IsPermission(err) {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR, configPath))
        }
        if os.IsNotExist(err) {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR, configPath))
        }
        if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR, configPath))
        }
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR, err.Error()))
    }
    return nil
}

// 写入配置文件到本地，并根据异常返回相应信息
func writeConfigureFileToLocal(filename string, data []byte, perm os.FileMode) error {
    err := ioutil.WriteFile(filename, data, perm)
    if err != nil {
        if os.IsPermission(err) {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_OTHER_FILE_DIR_PERMISSION_ERROR, meta.GetRootPath()))
        }
        if os.IsNotExist(err) {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_NOT_EXIST_ERROR, meta.GetRootPath()))
        }
        if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_NO_SPACE_ERROR, meta.GetRootPath()))
        }
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_WRITE_FILE_ERROR, err.Error()))
    }
    return nil
}

// 切换nonce
func changeNonce(configuration *Configuration) error {
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate a nonce when changing the nonce.")
        return fmt.Errorf(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR))
    }

    if &configuration.Profiles == nil {
        configuration.Nonce = nonceStr
        return nil
    }
    var newProfiles []Profile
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
            util.CLIDebug("Failed to decrypt the AK when changing the nonce.")
            return err
        }
        newProfile.SecretAccessKey, err = profile.GetEncryptSecretAccessKey()
        if err != nil {
            util.CLIDebug("Failed to decrypt the SK when changing the nonce.")
            return err
        }
        newProfile.XAuthToken, err = profile.GetEncryptToken()
        if err != nil {
            util.CLIDebug("Failed to decrypt the token when changing the nonce.")
            return err
        }
        newProfile.SecurityToken, err = profile.GetEncryptSecurityToken()
        if err != nil {
            util.CLIDebug("Failed to decrypt the security token when changing the nonce.")
            return err
        }
        newProfiles = append(newProfiles, newProfile)
    }
    configuration.Nonce = nonceStr
    configuration.Profiles = []Profile{}
    for _, profile := range newProfiles {
        profile.config = configuration
        if err := profile.SetEncryptAkAndSk(profile.AccessKeyId, profile.SecretAccessKey); err != nil {
            return err
        }
        if err := profile.SetEncryptToken(profile.XAuthToken); err != nil {
            return err
        }
        if err := profile.setEncryptSecurityToken(profile.SecurityToken); err != nil {
            return err
        }
        configuration.Profiles = append(configuration.Profiles, profile)
    }
    return nil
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
    cipherPath := meta.GetRootPath() + cipherFile
    configPath := meta.GetRootPath() + configFile
    rootPath := meta.GetRootPath() + cipherRoot
    util.RemovePath(cipherPath, configPath, rootPath)
}

// 获取指定profile信息
func GetProfile(name, paramKey string) (Profile, error) {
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
        return profile, util.UseError.FomatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_PROFILE_UNKNOWN_ERROR, paramKey, name))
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
        return profile, util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_CONFIG_CURRENT_PROFILE_NO_SET_ERROR, configuration.CurrentProfile))
    }
    return profile, nil
}

// 校验configure级命令的参数
func CheckConfigureParam(paramMap map[string]string, operation string) error {
    var flag bool
    for k := range paramMap {
        flag = false
        for _, param := range ConfigureParams[operation] {
            // 若参数等于系统参数或带cli-前缀的系统参数
            if k == param || k == ReservedParamLib[param] {
                flag = true
                break
            }
        }
        if !flag {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, k))
        }
    }
    return nil
}

// 将初始化信息缓存至本地并给出操作提示
func NormalInit(paramMap map[string]string) {
    configuration, err := CreateConfiguration()
    if err != nil {
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_INIT_ERROR, err.Error()))
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_INIT_ERROR, err.Error())))
        return
    }

    profile := Profile{config: &configuration, AuthMode: meta.AkSk, ProfileName: DefaultProfile}
    if err := setProfileValue(paramMap, &profile); err != nil {
        util.Errorln(err.Error())
        return
    }

    configuration.modifyProfile(profile)
    configuration.CurrentProfile = DefaultProfile
    if err = saveConfiguration(configuration); err != nil {
        configPath := meta.GetRootPath() + configFile
        cipherPath := meta.GetRootPath() + cipherFile
        cipherRootPath := meta.GetRootPath() + cipherRoot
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
    configPath := meta.GetRootPath() + configFile
    err := readConfigureFile(configPath, &configuration)
    if err != nil {
        return configuration, util.UseError.FomatError(err)
    }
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
    }
    cipherPath := meta.GetRootPath() + cipherFile

    _, err = os.Stat(cipherPath)

    // 给盐值赋值安全随机数
    nonceStr := configuration.Nonce
    if nonceStr == util.NullString {
        configuration.Nonce = util.Nonce
        saveFlag = true
    }

    // 如果字段CryptKey长度为WorkCrypterLen，并且不存在密钥组件，则证明配置文件为升级前旧版本，需要使用根密钥对CryptKey字段进行加密,重新保存配置文件
    if len(configuration.CryptKey) == util.WorkCrypterLen && os.IsNotExist(err) {
        // 将旧的config.json备份
        configPathBak := meta.GetRootPath() + configFileBak
        err = util.CopyFile(configPath, configPathBak)
        if err != nil {
            util.CLIDebug("Failed to copy the file. Reason: " + err.Error())
            return configuration, util.UseError.FomatError(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR))
        }
        defer util.RemovePath(configPathBak)

        configuration.Crypter = configuration.CryptKey
        configuration.CryptKey = util.NullString
        // 将projectId转换为明文存储
        err = decryptProfileProjectId(&configuration)
        if err != nil {
            util.CLIDebug("Failed to obtain the project ID. Reason: " + err.Error())
            util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
            return configuration, util.CliError.FomatError(err)
        }
        if err = saveConfiguration(configuration); err != nil {
            util.RemovePath(meta.GetRootPath()+cipherFile, meta.GetRootPath()+cipherRoot)
            util.RenamePath(configPathBak, configPath)
            return configuration, err
        }
    } else {
        cipherKey, err := getCipherKey()
        if err != nil {
            return configuration, err
        }

        rootCryptKey := util.CreateCryptKey(cipherKey.roots, configuration.Nonce)
        cryptKey, err := getDecryptCryptKey(configuration.Crypter, rootCryptKey, configuration.Nonce)
        if err != nil {
            util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_CONTENT_PARSE_FAILED_ERROR)))
            return configuration, util.CliError.FomatError(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_CONTENT_PARSE_FAILED_ERROR))
        }
        // 给configuration的CryptKey字段赋值明文
        configuration.Crypter = cryptKey
        if saveFlag {
            if err = saveConfiguration(configuration); err != nil {
                return configuration, err
            }
        }
    }
    return configuration, nil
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

func getInitParam(paramMap map[string]string, paramKey string) error {
    var inputStr string
    var input []byte
    var err error
    if value, ok := AKSKConfigureParamMessage[paramKey]; ok {
        fmt.Print(value)
    }
    reader := bufio.NewReader(os.Stdin)
    input, _, err = reader.ReadLine()

    if err != nil {
        util.CliLogError(err)
        return util.CliError.FomatError(err)
    }

    inputStr = strings.TrimSpace(string(input))
    if paramKey == Region && inputStr != util.NullString {
        isMatch, err := regexp.MatchString(ConfigureInitRegExp[paramKey], inputStr)
        if err != nil || !isMatch {
            return util.UseError.FomatError(util.GetMessageWithThreeParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, paramKey, inputStr, SupportAuthUrl))
        }
    }
    if util.IsElemInSlice(paramKey, []string{AccessKey, SecretKey}) {
        if inputStr == util.NullString {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, paramKey))
        }
        if err := checkAKSKLen(paramKey, inputStr); err != nil {
            return util.UseError.FomatError(err)
        }
    }
    paramMap[paramKey] = inputStr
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
func InteractiveInitConfig(params map[string]string) {
    cipherPath := meta.GetRootPath() + cipherFile
    configPath := meta.GetRootPath() + configFile
    rootPath := meta.GetRootPath() + cipherRoot

    isPathExist := IsPathExist(cipherPath, configPath, rootPath)
    if isPathExist {
        if !IsMutual {
            if CheckCloudShell() {
                util.Warnln(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE_CLOUDSHELL))
            } else {
                util.Warnln(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE))
            }
            reader := bufio.NewReader(os.Stdin)
            input, _, err := reader.ReadLine()
            if err != nil {
                util.UseError.Errorln(util.GetMessage(util.MSG_INVALID_PARAMETER))
                return
            }
            flag := string(input)
            if strings.EqualFold(flag, No) {
                util.Warnln(util.GetMessage(util.MSG_CANCELED_INITIALIZE))
                return
            } else if strings.EqualFold(flag, Yes) {
                util.RemovePath(cipherPath, configPath, rootPath)
            } else {
                util.UseError.Errorln(util.GetMessage(util.MSG_INVALID_PARAMETER))
                return
            }
        } else {
            util.RemovePath(cipherPath, configPath, rootPath)
            IsMutual = false
        }
    }

    util.Warnln(util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_TIP, SupportAuthUrl))
    util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_TIP, SupportAuthUrl))
    key := configureInitParam
    length := len(key)
    paramMap := make(map[string]string, length)
    for index := 0; index < length; index++ {
        for flag := 0; ; flag++ {
            err := getInitParam(paramMap, key[index])
            if err == nil {
                break
            } else if strings.Contains(err.Error(), "Interrupt") || strings.Contains(err.Error(), "EOF") {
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

// 判断是否存在该路径
func IsPathExist(paths ...string) bool {
    for _, path := range paths {
        if _, err := os.Stat(path); !os.IsNotExist(err) {
            if err != nil {
                util.CLIDebug("Failed to check the file path.")
            }
            return true
        }
    }
    return false
}

// 判断AK、SK是否为空
func IsAkSkEmpty(ak string, sk string) bool {
    return ak == util.NullString || sk == util.NullString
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

func checkNewSet(paramMap map[string]string) error {

    isAkSkEmpty := isInputKeyEmpty(paramMap, []string{AccessKey, SecretKey})
    isTokenEmpty := isInputKeyEmpty(paramMap, []string{XAuthToken})
    if isAkSkEmpty && isTokenEmpty {
        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR))
    }

    if (len(paramMap[AccessKey]) == 0 || len(paramMap[SecretKey]) == 0) && paramMap[Mode] == string(meta.AkSk) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, string(meta.AkSk), AccessKey+util.Comma+SecretKey))
    }

    if len(paramMap[XAuthToken]) == 0 && paramMap[Mode] == string(meta.XAuthToken) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, string(meta.XAuthToken), XAuthToken))
    }

    if len(paramMap[Mode]) == 0 {
        paramMap[Mode] = getMode(isAkSkEmpty)
    }
    return nil
}

func isInputKeyEmpty(paramMap map[string]string, key []string) bool {
    for index := 0; index < len(key); index++ {
        if IsKeyEmpty(paramMap, key[index]) {
            return true
        }
    }
    return false
}

// 如果要修改AKSK,需要校验之前的AKSK参数
func checkOldAkSk(paramMap map[string]string, profile *Profile) error {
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
    if accessKeyId == paramMap[AccessKey] && secretAccessKey == paramMap[SecretKey] {
        return nil
    }

    accessKey := util.Anonymize(accessKeyId)
    util.Warnln(util.GetMessageWithOneParam(util.MSG_AKSK_OVERWRITE_TIP, accessKey))
    return nil
}

func setProfileValue(paramMap map[string]string, profile *Profile) error {
    profile.setProfileName(paramMap[ProfileField])
    if err := profile.SetAuthMode(Mode, paramMap[Mode]); err != nil {
        return err
    }

    if !IsAkSkEmpty(paramMap[AccessKey], paramMap[SecretKey]) {
        if err := checkOldAkSk(paramMap, profile); err != nil {
            util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
            return util.CliError.FomatError(err)
        }
        if err := profile.SetEncryptAkAndSk(paramMap[AccessKey], paramMap[SecretKey]); err != nil {
            util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
            return util.CliError.FomatError(err)
        }
    }

    if paramMap[Region] != util.NullString {
        profile.Region = paramMap[Region]
    }

    if err := profile.SetEncryptToken(paramMap[XAuthToken]); err != nil {
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
        return util.CliError.FomatError(err)
    }

    if paramMap[RetryCount] != util.NullString {
        retryCountInt, err := strconv.Atoi(paramMap[RetryCount])
        if err != nil {
            return util.CliError.FomatError(fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, strconv.Itoa(minRetryCount), strconv.Itoa(maxRetryCount))))
        }
        profile.SetRetryCount(retryCountInt)
    }

    profile.setExpiredTime(paramMap[expiresAt])

    if err := profile.setReadTimeout(paramMap[ReadTimeout]); err != nil {
        return util.CliError.FomatError(err)
    }

    if err := profile.setConnectTimeout(paramMap[ConnectTimeout]); err != nil {
        return util.CliError.FomatError(err)
    }

    if err := profile.SetProjectId(SystemProjectId+util.RefSeparator+SystemProjectIdWithCli, paramMap[SystemProjectId]); err != nil {
        return util.UseError.FomatError(err)
    }

    if paramMap[DomainId] != util.NullString {
        if profile.AuthMode != meta.AkSk {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_AKSK_DOMAINID_ERROR, string(profile.AuthMode)))
        }
        if err := profile.SetDomainId(DomainId+util.RefSeparator+DomainIdWithCli, paramMap[DomainId]); err != nil {
            return util.UseError.FomatError(err)
        }
    }

    if err := profile.setEncryptSecurityToken(paramMap[SecurityToken]); err != nil {
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
        return util.CliError.FomatError(err)
    }

    return nil
}

// 获取入参中的configure的目标参数值和参数值对应的key,带cli-前缀的优先
func getReservedConfigureParam(paramMap map[string]string, targetKey string) (paramValue, paramKey string) {
    paramKey = ReservedParamLib[targetKey]
    paramValue, hasCliParam := paramMap[paramKey]
    targetParamValue, hasParam := paramMap[targetKey]
    if hasCliParam && hasParam {
        util.Warnln(util.GetMessageWithThreeParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP, paramKey, targetKey, paramKey))
    }
    if !hasCliParam && hasParam {
        paramValue = targetParamValue
        paramKey = targetKey
    }
    return
}

// 修改配置文件
func ModifyConfiguration(paramMap map[string]string) error {
    var configuration Configuration
    configPath := meta.GetRootPath() + configFile
    if _, err := os.Stat(configPath); os.IsNotExist(err) {
        if paramMap[ProfileField] == util.NullString {
            paramMap[ProfileField] = DefaultProfile
        }
        key, err := util.GenerateRandomData(util.WorkCrypterLen)
        if err != nil {
            util.CLIDebug("Failed to generate a key when modifying the configuration.")
            util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
            return util.CliError.FomatError(err)
        }
        nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
        if err != nil {
            util.CLIDebug("Failed to generate a nonce when modifying the configuration.")
            util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
            return util.CliError.FomatError(err)
        }
        configuration = Configuration{
            Crypter:        key,
            Nonce:          nonceStr,
            CurrentProfile: paramMap[ProfileField],
            Language:       util.Language,
        }
    } else {
        configuration, err = GetConfiguration()
        if err != nil {
            util.CLIDebug("Failed to obtain the configuration file when modifying the configuration.")
            return err
        }
        if paramMap[ProfileField] == util.NullString {
            paramMap[ProfileField] = configuration.CurrentProfile
        }
    }

    if len(paramMap[lang]) > 0 {
        configuration.setLanguage(paramMap[lang])
    }

    profile, isExist := configuration.GetProfile(paramMap[ProfileField])
    if !isExist {
        if err := checkNewSet(paramMap); err != nil {
            return util.UseError.FomatError(err)
        }
    }

    if err := setProfileValue(paramMap, &profile); err != nil {
        return err
    }
    configuration.modifyProfile(profile)
    configuration.CurrentProfile = profile.ProfileName
    if err := saveConfiguration(configuration); err != nil {
        return err
    }
    return nil
}

// 增加或修改配置信息
func SetConfigure(paramMap map[string]string) {
    isSetErr, err := Set(paramMap)
    if err != nil {
        util.Errorln(err)
        if isSetErr {
            ConfigureOperationHelp(SetOperation, new(bytes.Buffer))
        }
    }
}

// set分为新建profile和修改profile
func Set(paramMap map[string]string) (bool, error) {
    standardParamMap := make(map[string]string, len(paramMap))
    if err := checkSetParam(paramMap, standardParamMap); err != nil {
        // 因为入参的混乱,即有可能包含cli-xx和xx的任何数据,在此时对入参进行清理和归整
        return true, util.UseError.FomatError(err)
    }

    // 检查是否为cloud shell 环境
    if CheckCloudShell() && standardParamMap[ProfileField] == DefaultProfile {
        if !IsMutual {
            return processUserConfirmation(standardParamMap)

        } else {
            IsMutual = false
        }
    }

    if err := ModifyConfiguration(standardParamMap); err != nil {
        return true, err
    }
    util.Infoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
    util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
    return false, nil
}

func processUserConfirmation(standardParamMap map[string]string) (bool, error) {
    util.Warnln(util.GetMessage(util.MSG_ASK_SURE_SET_CLOUDSHELL))
    reader := bufio.NewReader(os.Stdin)
    input, _, err := reader.ReadLine()
    if err != nil {
        return false, util.UseError.FomatError(util.GetMessage(util.MSG_INVALID_PARAMETER))
    }
    flag := string(input)
    if strings.EqualFold(flag, No) {
        util.Warnln(util.GetMessage(util.MSG_CANCELED_SET))
        util.CliLogWarning(util.GetMessage(util.MSG_CANCELED_SET))
    } else if strings.EqualFold(flag, Yes) {
        if err := ModifyConfiguration(standardParamMap); err != nil {
            return true, err
        }
        util.Infoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
        util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
    } else {
        return false, util.UseError.FomatError(util.GetMessage(util.MSG_INVALID_PARAMETER))
    }
    return false, nil
}

// 规范入参名称,同时完成相关校验
func checkSetParam(paramMap, standardParamMap map[string]string) error {
    if len(paramMap) == 0 {
        return fmt.Errorf(util.GetMessage(util.MSG_PARAM_NO_ERROR))
    }

    if err := checkParams(paramMap, standardParamMap); err != nil {
        return err
    }

    if (len(standardParamMap[AccessKey]) == 0 && len(standardParamMap[SecretKey]) != 0) || (len(standardParamMap[AccessKey]) != 0 && len(standardParamMap[SecretKey]) == 0) {
        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_MUST_ERROR))
    }

    return nil
}

func checkParams(paramMap map[string]string, standardParamMap map[string]string) error {
    for _, v := range configureSetParam {
        paramValue, paramKey := getReservedConfigureParam(paramMap, v)
        if paramValue == util.NullString {
            continue
        }
        // 获取当前系统参数对应的参数值,cli-xx优先于xx
        if v == lang && paramValue != util.LangCn && paramValue != util.LangEn {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, paramKey, paramValue, langOptions))
        }
        if keyLen, ok := configureParamsLen[v]; ok {
            if len(paramValue) > keyLen {
                return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, paramKey, strconv.Itoa(keyLen)))
            }
        }

        if v == Mode && paramValue != string(meta.XAuthToken) && paramValue != string(meta.AkSk) {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, paramKey, paramValue, modeOptions))
        }

        if err := checkTimeoutParams(v, paramValue, paramKey); err != nil {
            return err
        }

        if v == RetryCount {
            if _, err := CheckRetryCount(paramKey, paramValue); err != nil {
                return err
            }
        }

        if RegExp, ok := ConfigureInitRegExp[v]; ok {
            if isMatch, err := regexp.MatchString(RegExp, paramValue); err != nil || !isMatch {
                return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, paramKey, paramValue, SupportAuthUrl))
            }
        }
        standardParamMap[v] = paramValue
    }
    return nil
}

func checkTimeoutParams(v, paramValue, paramKey string) error {
    if maxValue, ok := timeout[v]; ok {
        timeout, err := strconv.Atoi(paramValue)
        if err != nil || timeout <= 0 || timeout > maxValue {
            return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, MinTimeout, strconv.Itoa(maxValue)))
        }
    }
    return nil
}

// 校验retryCount参数是否合法
func CheckRetryCount(paramKey, paramValue string) (int, error) {
    retryCount, err := strconv.Atoi(paramValue)
    if err != nil || retryCount < minRetryCount || retryCount > maxRetryCount {
        return retryCount, fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, strconv.Itoa(minRetryCount), strconv.Itoa(maxRetryCount)))
    }
    return retryCount, nil
}

// 检查是否为cloud shell环境
func CheckCloudShell() bool {
    cloudShell := os.Getenv(cloudShellKey)
    return cloudShell == cloudShellValue
}

// 查看配置项
func Show(paramMap map[string]string) {
    configuration, err := GetConfiguration()
    if err != nil {
        util.Errorln(err)
        return
    }

    profileName, paramKey := getReservedConfigureParam(paramMap, ProfileField)
    if profileName == util.NullString {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, ProfileField))
        return
    }

    profile, ok := configuration.GetProfile(profileName)
    if !ok {
        util.UseError.Errorln(util.GetMessageWithTwoParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, paramKey, profileName))
        return
    }
    err = processSensitiveValue(&profile)
    if err != nil {
        util.CliError.Errorln(err)
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
        return
    }
    jsonStr, err := json.Marshal(profile)
    if err != nil {
        util.CLIDebug("Failed to marshal the profile. Reason: " + err.Error())
        util.CliError.Errorln(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR))
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR)))
        return
    }
    var str bytes.Buffer
    if err = json.Indent(&str, jsonStr, util.NullString, "    "); err != nil {
        util.CLIDebug("Failed to indent the bytes. Reason: " + err.Error())
        util.CliError.Errorln(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR))
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR)))
        return
    }
    body := str.String()

    outputValues := getOutPutParamsFromMap(paramMap)
    if len(outputValues[0]) == 0 && len(outputValues[1]) == 0 {
        fmt.Println(body)
        return
    }
    // 表格化打印
    configTableOutPut(outputValues, body, paramMap)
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
        util.CLIDebug("Failed to marshal the profile. Reason: " + err.Error())
        return nil, err
    }
    return jsonByte, nil
}

// 配置项列表查询
func List(paramMap map[string]string) {
    configuration, err := GetConfiguration()
    if err != nil {
        util.Errorln(err)
        return
    }

    profiles := configuration.Profiles
    for i := 0; i < len(profiles); i++ {
        profiles[i].config = &configuration
        err := processSensitiveValue(&profiles[i])
        if err != nil {
            util.CliError.Errorln(err)
            util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
            return
        }
    }

    configuration.Crypter = util.NullString
    configuration.Nonce = util.NullString
    jsonStr, err := getJsonByte(configuration)
    if err != nil {
        util.CliError.Errorln(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR))
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR)))
    }
    var str bytes.Buffer
    err = json.Indent(&str, jsonStr, util.SpaceStr, util.Tabs)
    if err != nil {
        util.CLIDebug("Failed to indent the bytes. Reason: " + err.Error())
        util.CliError.Errorln(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR))
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR)))
        return
    }
    body := str.String()

    outputValues := getOutPutParamsFromMap(paramMap)
    if len(outputValues[0]) == 0 && len(outputValues[1]) == 0 {
        fmt.Println(body)
        return
    }
    // 表格化打印
    configTableOutPut(outputValues, body, paramMap)
}

func configTableOutPut(outputValues [3]string, body string, paramMap map[string]string) {
    if _, ok := paramMap[OutputColsWithCli]; ok {
        util.ColsParamKey = OutputColsWithCli
    }

    if _, ok := paramMap[OutputRowsWithCli]; ok {
        util.RowParamKey = OutputRowsWithCli
    }

    cols, rows := GetColAndRowValues(outputValues)
    output := &util.TablePrintInfo{
        TablePath: rows,
        Fileds:    cols,
    }
    util.TableOutput(body, output)
}

// 删除配置项
func Delete(paramMap map[string]string) {
    configuration, err := GetConfiguration()
    if err != nil {
        util.Errorln(err)
        return
    }
    profileName, paramKey := getReservedConfigureParam(paramMap, ProfileField)
    if profileName == util.NullString {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, ProfileField))
        return
    }

    // 若该profile不存在，直接返回，并且输出提示信息，该profile不存在
    if configuration.getProfileIndex(profileName) == IndexInitValue {
        util.UseError.Errorln(util.GetMessageWithTwoParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, paramKey, profileName))
        return
    }

    configuration.deleteProfile(profileName)
    if configuration.isEmpty() {
        deleteConfiguration()
    } else {
        // 将第一个profile设为当前的
        configuration.CurrentProfile = configuration.Profiles[0].ProfileName
        err = saveConfiguration(configuration)
        if err != nil {
            util.Errorln(err.Error())
            return
        }
    }
    util.Infoln(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS, profileName))
    util.CliLogInfo(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS, profileName))
}

// 检查配置文件格式是否正确
func CheckConfigureFormat(paramMap map[string]string) {
    _, err := GetConfiguration()
    if err != nil {
        util.Errorln(err)
        return
    }
    util.Infoln(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
    util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
}

func formatPrintWithOutParam(tip, command string) string {
    return fmt.Sprintf(formatWithOutParam, util.SpaceStr+tip, Usage+Colon, util.SpaceStr+command)
}

func formatPrint(format, tip, command, prompt string) string {
    if strings.EqualFold(prompt, Params) {
        return fmt.Sprintf(format, util.SpaceStr+tip, Usage+Colon, util.SpaceStr+command, prompt+Colon)
    }
    return fmt.Sprintf(format, Description+Colon, util.SpaceStr+tip, Usage+Colon, util.SpaceStr+command, AvailableOperation+Colon)

}

func autoCompleteOnHelp(write io.Writer) {
    completeOnTip := util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIP)
    completeOnCommand := "hcloud auto-complete on"
    fmt.Fprint(write, formatPrintWithOutParam(completeOnTip, completeOnCommand))
}

func autoCompleteOffHelp(write io.Writer) {
    completeOffTip := util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIP)
    completeOffCommand := "hcloud auto-complete off"
    fmt.Fprint(write, formatPrintWithOutParam(completeOffTip, completeOffCommand))
}

func configureInitHelp(write io.Writer) {
    configureInitTip := util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)
    configureInitCommand := "hcloud configure init"
    fmt.Fprint(write, formatPrintWithOutParam(configureInitTip, configureInitCommand))
}

func configureSetHelp(write io.Writer) {
    configureSetTip := util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)
    configureSetCommand := "hcloud configure set --profile=profileName --param1=value1 ..."
    fmt.Fprint(write, formatPrint(formatWithParams, configureSetTip, configureSetCommand, Params))
    param := configureSetParam
    for index := 0; index < len(param); index++ {
        if util.IsElemInSlice(param[index], IntTypeParam) {
            fmt.Fprintf(write, "  --%v <%v>\n    optional    int       %v\n", param[index], ReservedParamLib[param[index]], util.GetMessage(ReservedParamOptions[param[index]]))
        } else {
            fmt.Fprintf(write, "  --%v <%v>\n    optional    string    %v\n", param[index], ReservedParamLib[param[index]], util.GetMessage(ReservedParamOptions[param[index]]))
        }
    }
}

func configureListHelp(write io.Writer) {
    configureListTip := util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)
    configureListCommand := "hcloud configure list [--output-rows=profiles]"
    fmt.Fprint(write, formatPrint(formatWithParams, configureListTip, configureListCommand, Params))
    param := ConfigureListParam
    for index := 0; index < len(param); index++ {
        fmt.Fprintf(write, "  --%v <%v>\n    optional    string    %v\n", param[index], ReservedParamLib[param[index]], util.GetMessage(ReservedParamOptions[param[index]]))
    }
}

func configureTestHelp(write io.Writer) {
    configureTestTip := util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP)
    configureTestCommand := "hcloud configure test"
    fmt.Fprint(write, formatPrintWithOutParam(configureTestTip, configureTestCommand))
}

func configureShowHelp(write io.Writer) {
    configureShowTip := util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)
    configureShowCommand := "hcloud configure show --profile=profileName [--output-cols=name,mode,accessKeyId,secretAccessKey]"
    fmt.Fprint(write, formatPrint(formatWithParams, configureShowTip, configureShowCommand, Params))
    param := configureShowParam
    for index := 0; index < len(param); index++ {
        required := optionalStr
        if param[index] == ProfileField {
            required = requiredStr
        }
        fmt.Fprintf(write, "  --%v <%v>\n    %v    string    %v\n", param[index], ReservedParamLib[param[index]], required, util.GetMessage(ReservedParamOptions[param[index]]))
    }
}

func configureDeleteHelp(write io.Writer) {
    configureDeleteTip := util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP)
    configureDeleteCommand := "hcloud configure delete --profile=profileName"
    fmt.Fprint(write, formatPrint(formatWithParams, configureDeleteTip, configureDeleteCommand, Params))
    param := configureDeleteParam
    for index := 0; index < len(param); index++ {
        required := optionalStr
        if ProfileField == param[index] {
            required = requiredStr
        }
        fmt.Fprintf(write, "  --%v <%v>\n    %v    string    %v\n", param[index], ReservedParamLib[param[index]], required, util.GetMessage(ReservedParamOptions[param[index]]))
    }
}

// configure级命令的帮助信息
func ConfigureOperationHelp(operation string, write io.Writer) {
    ShowCliInfo(write)
    fmt.Fprintf(write, "%s%s\n", Description, Colon)
    if operationFunc, ok := ConfigureOperationHelpMap[operation]; ok {
        operationFunc(write)
        return
    }
}

// 自动补全级命令帮助信息
func AutoCompleteOperationHelp(operation string, write io.Writer) {
    ShowCliInfo(write)
    fmt.Fprintf(write, "%s%s\n", Description, Colon)
    if operationFunc, ok := AutoCompleteOperationHelpMap[operation]; ok {
        operationFunc(write)
        return
    }
}

// configure帮助信息
func ConfigureHelp(write io.Writer) {
    ShowCliInfo(write)
    configureTip := util.GetMessage(util.MSG_CONFIG_HELP_TIP)
    configureCommand := "hcloud configure <operation> --param1=value1 ..."
    fmt.Fprint(write, formatPrint(formatWithOperations, configureTip, configureCommand, AvailableOperation))
    for _, cmd := range ConfigureCmd {
        util.NoteWrite(write, util.SpaceStr+cmd)
    }

}

// 自动补全帮助信息
func AutoCompleteHelp(write io.Writer) {
    ShowCliInfo(write)
    completeTip := util.GetMessage(util.MSG_AUTO_COMPLETE_HELP_TIP)
    completeCommand := "hcloud auto-complete <operation>"
    fmt.Fprint(write, formatPrint(formatWithOperations, completeTip, completeCommand, AvailableOperation))
    for i := 0; i < len(CompleteCmd); i++ {
        util.NoteWrite(write, util.SpaceStr+CompleteCmd[i])
    }
}

// 配置语言
func SetLanguage() {
    c, err := GetConfiguration()
    if err == nil && len(c.Language) > 0 && util.IsElemInSlice(c.Language, langList) {
        util.Language = c.Language
    } else {
        // 根据时区设置默认lang
        localTime := time.Now().Local().String()
        if strings.HasSuffix(localTime, "+0800 CST") {
            util.Language = util.LangCn
        } else {
            util.Language = util.LangEn
        }
    }
}

// 从map中获取目标预留的OutPut相关CLI系统参数的值，有cli-xx时取cli-xx的值，没有cli-xx时取原预留系统参数的值，两者都有时提示用户cli-xx优先识别
func getOutPutParamsFromMap(paramMap map[string]string) (targetValue [3]string) {
    if len(paramMap) == 0 {
        return targetValue
    }
    // 不带cli-的参数的值
    targetValueWithoutCli := make([]string, 3)
    // 带cli-的参数的值
    targetValueWithCli := make([]string, 3)

    for inputParamKey, inputParamValue := range paramMap {
        for k, v := range ConfigureListParam {
            if inputParamKey == v {
                targetValueWithoutCli[k] = inputParamValue
            }
            if inputParamKey == CLIParamSuffix+v {
                targetValueWithCli[k] = inputParamValue
            }
        }

    }
    for i := 0; i < len(ConfigureListParam); i++ {
        if len(targetValueWithCli[i]) > 0 {
            if len(targetValueWithoutCli[i]) > 0 {
                s := ConfigureListParam[i]
                util.Warnln(util.GetMessageWithThreeParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP, CLIParamSuffix+s, s, CLIParamSuffix+s))
            }
            targetValue[i] = targetValueWithCli[i]
            continue
        }
        if len(targetValueWithoutCli[i]) > 0 {
            targetValue[i] = targetValueWithoutCli[i]
            continue
        }
        targetValue[i] = util.NullString

    }

    return targetValue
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

// 查看日志相关参数配置
func ShowLogConfig(write io.Writer) {
    cliLogger, err := GetLogConfig()
    if err != nil {
        util.CliError.Errorln(err)
        return
    }
    jsonStr, err := getJsonByte(cliLogger)
    if err != nil {
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error()))
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error())))
        return
    }
    var logConfigStr bytes.Buffer
    err = json.Indent(&logConfigStr, jsonStr, util.NullString, util.SpaceStr)
    if err != nil {
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error()))
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error())))
        return
    }
    fmt.Fprintf(write, "%s\n", logConfigStr.String())
}

func checkLevel(key, param string) (int, error) {
    i, ok := levelParamMap[param]
    if !ok {
        return IndexInitValue, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_LOG_LEVEL_ERROR, key, strings.Join(levelList, util.Comma)))
    }
    return i, nil
}

func checkIntTypeParam(key, param string) (int, error) {
    value, err := strconv.Atoi(param)
    if err != nil || value < 0 {
        return IndexInitValue, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, key))
    }
    return value, nil
}

// 设置日志相关参数
func SetLogConfig(paramMap map[string]int) error {
    logFile, err := GetLogConfig()
    if err != nil {
        if err.Error() != util.GetMessage(util.MSG_LOG_CONFIGURATION_NOTEXIST_ERROR) {
            return util.CliError.FomatError(err)
        }
        logFile = util.NewDefaultLogger(meta.GetLogPath())
    }

    if levelValue, ok := paramMap[level]; ok {
        logFile.SetLevel(levelValue)
    }

    if numValue, ok := paramMap[maxFileNum]; ok {
        logFile.MaxFileNum = numValue
    }

    if sizeValue, ok := paramMap[maxFileSize]; ok {
        logFile.MaxFileSize = int64(sizeValue)
    }

    if timeValue, ok := paramMap[retentionPeriod]; ok {
        logFile.LogRetentionPeriod = timeValue
    }

    logConfigBytes, err := json.MarshalIndent(logFile, util.NullString, util.Tabs)
    if err != nil {
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_WRITE_LOG_FILE_ERROR, err.Error())))
        return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_WRITE_LOG_FILE_ERROR, err.Error()))
    }
    path := meta.GetRootPath() + util.CliLogConfigName
    err = ioutil.WriteFile(path, logConfigBytes, 0600)
    if err == nil {
        util.Infoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
        util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
        return nil
    }
    return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_WRITE_LOG_FILE_ERROR, err.Error()))
}

// 从根路径获取logConfig文件内容
func GetLogConfig() (*util.CliLogger, error) {
    var cliLogger util.CliLogger
    logPath := meta.GetRootPath() + util.CliLogConfigName
    err := readLogConfigFile(logPath, &cliLogger)
    return &cliLogger, err
}

func readLogConfigFile(filePath string, cliLogger *util.CliLogger) error {
    info, err := os.Stat(filePath)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_DIR_PERMISSION_ERROR, filePath))
        } else if os.IsNotExist(err) {
            return fmt.Errorf(util.GetMessage(util.MSG_LOG_CONFIGURATION_NOTEXIST_ERROR))
        } else {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error()))
        }
    }
    if info.Size() > util.MaxMetadataFileSize {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OVERSIZE_ERROR, filePath))
    }
    configBytes, err := ioutil.ReadFile(filePath)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_PERMISSION_ERROR, filePath))
        }
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_OTHER_ERROR, err.Error()))

    }
    if err = json.Unmarshal(configBytes, cliLogger); err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_LOG_CONFIGURATION_FORMAT_ERROR, filePath))
    }
    return nil
}

// 日志帮助信息
func LogOperationHelp(write io.Writer) {
    ShowCliInfo(write)
    completeTip := util.GetMessage(util.MSG_LOG_HELP_TIP)
    completeCommand := "hcloud log <operation>"
    fmt.Fprint(write, formatPrint(formatWithOperations, completeTip, completeCommand, AvailableOperation))
    for i := 0; i < len(LogCmd); i++ {
        util.NoteWrite(write, util.SpaceStr+LogCmd[i])
    }
}

// 日志命令级帮助信息
func LogDetailOperationHelp(operation string, write io.Writer) {
    ShowCliInfo(write)
    fmt.Fprintf(write, "%s%s\n", Description, Colon)
    if operationFunc, ok := LogOperationHelpMap[operation]; ok {
        operationFunc(write)
        return
    }
}

func logSetHelp(write io.Writer) {
    logSetTip := util.GetMessage(util.MSG_LOG_SET_USAGE_TIP)
    logSetCommand := "hcloud log set --level=info --param1=value1 ..."
    fmt.Fprint(write, formatPrint(formatWithParams, logSetTip, logSetCommand, Params))
    param := LogSetParam
    for index := 0; index < len(param); index++ {
        if util.IsElemInSlice(param[index], IntTypeParam) {
            fmt.Fprintf(write, "  --%v\n    optional    int       %v\n", param[index], util.GetMessage(ReservedParamOptions[param[index]]))
        } else {
            fmt.Fprintf(write, "  --%v\n    optional    string    %v\n", param[index], util.GetMessage(ReservedParamOptions[param[index]]))
        }
    }
}

func logShowHelp(write io.Writer) {
    logShowTip := util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIP)
    logShowCommand := "hcloud log show"
    fmt.Fprint(write, formatPrintWithOutParam(logShowTip, logShowCommand))
}

// 从入参中获取表格打印的字段和层级数据
func GetColAndRowValues(tableParam [3]string) ([]string, string) {
    var cols []string
    if !strings.EqualFold(tableParam[2], FalseStr) {
        cols = append(cols, util.TableNum)
    }
    if len(tableParam[1]) > 0 {
        colParamSlice := strings.Split(tableParam[1], util.Comma)
        cols = append(cols, colParamSlice...)
    }
    var rows string
    if len(tableParam[0]) > 0 {
        rows = strings.ReplaceAll(tableParam[0], util.OneSpaceStr, util.NullString)
    }
    return cols, rows
}
