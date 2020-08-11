package config

import (
    "bufio"
    "bytes"
    "encoding/json"
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "os"
    "regexp"
    "strings"
)

type Configuration struct {
    CryptKey       string    `json:"cryptKey,omitempty"`
    Crypter        string    `json:"crypter,omitempty"`
    Language       string    `json:"language"`
    CurrentProfile string    `json:"current"`
    Profiles       []Profile `json:"profiles"`
}

func CreateConfiguration(profileName string) Configuration {
    return Configuration{
        Crypter:        util.GenerateCryptKey(),
        CurrentProfile: profileName,
        Language:       LANG_CN,
        Profiles: []Profile{
            CreateProfile(profileName),
        },
    }
}

func (conf *Configuration) getProfile(name string) (Profile, bool) {
    for _, pf := range conf.Profiles {
        if pf.ProfileName == name {
            pf.config = conf
            return pf, true
        }
    }

    return Profile{config: conf}, false
}

func (conf *Configuration) getProfileIndex(name string) (idx int) {
    for index, pf := range conf.Profiles {
        if pf.ProfileName == name {
            idx = index
            return
        }
    }

    return -1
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

func saveConfiguration(configuration Configuration) (err error) {
    // 修改明文字段为密文
    cipherKey, err := LoadCipherKey()
    if err != nil {
        return err
    }
    // 获取用于加密的根密钥
    rootCryptKey := util.CreateCryptKey(cipherKey.roots)
    decryptCryptKey := configuration.Crypter

    cryptKey, err := getEncryptCryptKey(decryptCryptKey, rootCryptKey)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("configure.resetRootKey failed to encrypt Crypter:%v", err))
        return err
    }
    configuration.Crypter = cryptKey
    configBytes, err := json.MarshalIndent(configuration, "", "\t")
    if err != nil {
        return err
    }

    path := meta.GetRootPath() + configFile
    err = ioutil.WriteFile(path, configBytes, 0600)
    if err != nil {
        return err
    }
    return nil
}

// 获取Crypter字段的密文信息
func getEncryptCryptKey(workCryptKey, rootCryptKey string) (string, error) {
    cryptData, err := util.AesEncrypt([]byte(workCryptKey), util.GCM, rootCryptKey)
    if err != nil {
        return NullString, err
    }
    return util.Base64Encode(cryptData), nil
}

// 获取Crypter字段的明文信息
func getDecryptCryptKey(encryptCryptKey, rootCryptKey string) (string, error) {
    plainText, err := util.AesDecrypt(util.Base64Decode(encryptCryptKey), util.GCM, rootCryptKey)
    if err != nil {
        return NullString, err
    }

    return string(plainText), nil
}

func LoadConfiguration(cipherKey CipherKey) (Configuration, error) {
    var configuration Configuration
    configPath := meta.GetRootPath() + configFile
    rootCryptKey := util.CreateCryptKey(cipherKey.roots)

    if _, err := os.Stat(configPath); os.IsNotExist(err) {

        configuration = CreateConfiguration(DefaultProfile)

        err = saveConfiguration(configuration)
        if err != nil {
            util.CLIDebug(fmt.Sprintf("configure.LoadConfiguration save failed:%v", err))
            return configuration, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
        }
        return configuration, nil
    }

    configBytes, err := ioutil.ReadFile(configPath)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("configure.LoadConfiguration read failed:%v", err))
        return configuration, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
    }

    err = json.Unmarshal(configBytes, &configuration)
    if err != nil {
        return configuration, err
    }

    cryptKey, err := getDecryptCryptKey(configuration.Crypter, rootCryptKey)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("configure.resetRootKey failed to encrypt Crypter:%v", err))
        return configuration, err
    }

    // 给configuration的Crypter字段赋值明文
    configuration.Crypter = cryptKey
    return configuration, nil
}

func deleteConfiguration() {
    configPath := meta.GetRootPath() + configFile
    _ = os.Remove(configPath)
}

func GetProfile(name string) (Profile, error) {
    var profile Profile
    configuration, err := GetConfiguration()
    if err != nil {
        return profile, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language))
    }

    if name == NullString {
        name = configuration.CurrentProfile
    }

    profile, ok := configuration.getProfile(name)
    if !ok {
        return profile, fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_PROFILE_UNKNOW_ERROR, Language, name))
    }
    return profile, nil
}

func GetCurrentProfile() Profile {
    return CurrentProfile
}

func LoadCurrentProfile() (Profile, error) {

    var profile Profile
    configuration, err := GetConfiguration()
    if err != nil {
        return profile, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language))
    }

    profile, ok := configuration.getProfile(configuration.CurrentProfile)
    if !ok {
        panic(util.GetMessage1(util.MSG_CONFIG_CURRENT_PROFILE_NOSET_ERROR, Language, configuration.CurrentProfile))
    }

    SetCurrentProfile(profile)

    return profile, nil
}

func SetCurrentProfile(profile Profile) {
    CurrentProfile = profile
}

func CheckConfigureParam(paramMap map[string]string, operation string) error {
    var param []string
    paramExist := false
    for cmd, paramList := range ConfigureParams {
        if strings.EqualFold(operation, cmd) {
            paramExist = true
            param = paramList
            break
        }
    }
    if !paramExist {
        return fmt.Errorf(util.GetMessage1(util.MSG_UNKNOW_COMMAND_ERROR, Language, operation))
    }

    for k := range paramMap {
        if !util.IsContainParam(k, param) {
            return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_INVALID_ERROR, Language, k))
        }
    }

    return nil
}

// 如果mode=aksk 则需要有access-key和secret-key参数 并且不能有 X-Auth-Token参数
// 如果mode=token 则需要有X-Auth-Token 并且不能有access-key和secret-key参数
func modeAndKeyCheck(paramMap map[string]string) error {
    var mode = paramMap[MODE]
    _, akInParam := paramMap[ACCESS_KEY]
    _, skInParam := paramMap[SECRET_KEY]
    _, xAuTokenInParam := paramMap[X_AUTH_TOKEN]
    // 如果mode=aksk 则需要有access-key和secret-key参数 并且不能有 X-Auth-Token参数
    if strings.EqualFold(mode, string(meta.AKSK)) {
        if xAuTokenInParam {
            return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_TOKEN_DISABLED_ERROR, Language))
        }
        if !(akInParam && skInParam) {
            return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_MUST_ERROR, Language))

        }
    } else if strings.EqualFold(mode, string(meta.XAuthToken)) {
        // 如果mode=token 则需要有X-Auth-Token 并且不能有access-key和secret-key参数
        if akInParam || skInParam {
            return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_DISABLED_ERROR, Language))

        }
        if !(xAuTokenInParam) {
            return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_TOKEN_MUST_ERROR, Language))

        }
    } else {
        // 如果mode为其它 则不支持
        return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_MODE_UNSUPPORT_ERROR, Language, mode))
    }
    return nil
}

func NormalInit(paramMap map[string]string, cipherKey CipherKey) {
    configuration, err := LoadConfiguration(cipherKey)
    if err != nil {
        fmt.Println(err)
        return
    }
    profile, isProfileExist := configuration.getProfile(configuration.CurrentProfile)

    // init 按照新建处理
    if !isProfileExist {
        profile.ProfileName = configuration.CurrentProfile
    }
    if err := setProfileValue(paramMap, &profile, isProfileExist, INIT); err != nil {
        fmt.Println(err)
        return
    }

    configuration.modifyProfile(profile)
    err = saveConfiguration(configuration)
    if err != nil {
        fmt.Println(err)
        return
    }
    _ = util.RecordCommand(os.Args, Success)

    starStr := strings.Repeat("*", 56)
    fmt.Println()
    fmt.Println(starStr)
    fmt.Println(strings.Repeat("*", 5) + strings.Repeat(" ", 46) + strings.Repeat("*", 5))
    fmt.Println(util.GetMessage(util.MSG_CONFIG_INIT_SUCCESS, Language))
    fmt.Println(strings.Repeat("*", 5) + strings.Repeat(" ", 46) + strings.Repeat("*", 5))
    fmt.Println(starStr)
}

// 将字符串的前len-n位字符转为*,其中len是字符串的长度
func convertKey(inStr string, count int) (outStr string) {
    length := len(inStr)

    if length < count {
        return strings.Repeat("*", length)
    } else {
        return strings.Repeat("*", length-count) + inStr[length-count:]
    }
}

func GetConfiguration() (Configuration, error) {
    var configuration Configuration
    configPath := meta.GetRootPath() + configFile

    configBytes, err := ioutil.ReadFile(configPath)
    if err != nil {
        return configuration, err
    }

    err = json.Unmarshal(configBytes, &configuration)
    if err != nil {
        return configuration, err
    }
    cipherPath := meta.GetRootPath() + cipherFile

    _, err = os.Stat(cipherPath)

    // 如果字段CryptKey长度为WorkCrypterLen，并且不存在密钥组件，则证明配置文件为升级前旧版本，需要使用根密钥对CryptKey字段进行加密,重新保存配置文件
    if len(configuration.CryptKey) == util.WorkCrypterLen && os.IsNotExist(err) {
        // 将旧的config.json备份
        configPathBak := meta.GetRootPath() + configFileBak
        _, err = util.CopyFile(configPathBak, configPath)
        if err != nil {
            return configuration, err
        }
        defer util.RemovePath(configPathBak)

        configuration.Crypter = configuration.CryptKey
        configuration.CryptKey = NullString
        // 将projectId转换为明文存储
        if len(configuration.Profiles) > 0 {
            var profilesNew []Profile
            for _, profile := range configuration.Profiles {
                profile.config = &configuration
                profile.ProjectId = profile.GetProjectId()
                profilesNew = append(profilesNew, profile)
            }
            configuration.Profiles = profilesNew
        }
        if err = saveConfiguration(configuration); err != nil {
            util.CLIDebug(fmt.Sprintf("configure.GetConfiguration save config.json failed:%v", err))
            return configuration, err
        }
    } else {
        cipherKey, err := getCipherKey()
        if err != nil {
            util.CLIDebug(fmt.Sprintf("configure.GetConfiguration failed to get cipherKey, please re-initialize:%v", err))
            return configuration, err
        }

        rootCryptKey := util.CreateCryptKey(cipherKey.roots)
        cryptKey, err := getDecryptCryptKey(configuration.Crypter, rootCryptKey)
        if err != nil {
            util.CLIDebug(fmt.Sprintf("configure.GetConfiguration failed to encrypt CryptKey:%v", err))
            return configuration, err
        }
        // 给configuration的CryptKey字段赋值明文
        configuration.Crypter = cryptKey
    }
    return configuration, nil
}

func getAndPrintAccessKey(profile Profile) string {
    var accessKey string
    if profile.AccessKeyId != NullString {
        accessKey = profile.GetEncryptAccessKeyId()
    }
    fmt.Printf("Access Key[%s]: ", convertKey(accessKey, 4))

    return accessKey
}

func getAndPrintSecretKey(profile Profile) string {
    var secretKey string

    if profile.SecretAccessKey != NullString {
        secretKey = profile.GetEncryptSecretAccessKey()
    }
    fmt.Printf("Secret Key[%s]: ", convertKey(secretKey, 4))

    return secretKey
}

func getAndPrintProject(profile Profile) string {
    var projectId string

    if profile.ProjectId != NullString {
        projectId = profile.ProjectId
    }
    fmt.Printf("Default Project ID[%s]: ", projectId)

    return projectId
}

func getAndPrintRegion(profile Profile) string {
    var region string

    if profile.Region != NullString {
        region = profile.Region
    }
    fmt.Printf("Default Region Name[%s]: ", region)

    return region
}

func getAndPrintOutput(profile Profile) string {
    var output string

    if profile.OutputFormat != NullString {
        output = profile.OutputFormat
    } else {
        output = "json"
    }
    fmt.Printf("Default Output Format[%s]: ", output)

    return output
}

func getAndPrintDomainId(profile Profile) string {
    var domainId string

    if profile.DomainId != NullString {
        domainId = profile.DomainId
    }
    fmt.Printf("Default Domain ID[%s]: ", domainId)

    return domainId
}

func getAndPrintDefaultValue(profile Profile, key string) string {
    var value string
    for keyTemp, valueFunc := range AKSKConfigureParams {
        if strings.EqualFold(key, keyTemp) {
            value = valueFunc(profile)
            break
        }
    }
    return value
}

func getInitParam(profile Profile, paramMap map[string]string, key string) error {
    var inputStr string

    value := getAndPrintDefaultValue(profile, key)

    reader := bufio.NewReader(os.Stdin)
    input, _, err := reader.ReadLine()
    if err != nil {
        return err
    }

    inputStr = string(input)
    if inputStr != NullString {
        if !checkRegExp(key, inputStr) {
            return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, Language, key, inputStr, SupportUrl))
        }
        paramMap[key] = inputStr
    } else if (value == NullString) && util.IsContainParam(key, []string{ACCESS_KEY, SECRET_KEY}) {
        return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_REQUIRED_MISSING_ERROR, Language, key))
    } else {
        paramMap[key] = value
    }

    return nil
}

func checkRegExp(key, value string) bool {
    // configure init 输入参数校验
    for RegKey, RegExp := range ConfigureInitRegExp {
        if strings.EqualFold(RegKey, key) {
            regExp, err := regexp.MatchString(RegExp, value)
            if err != nil {
                return false
            }
            return regExp
        }
    }
    return false
}

func InteractiveInitConfig(params map[string]string) {
    cipherPath := meta.GetRootPath() + cipherFile
    configPath := meta.GetRootPath() + configFile
    rootPath := meta.GetRootPath() + cipherRoot

    isPathExist := IsPathExist(cipherPath, configPath, rootPath)
    if isPathExist {
        if !IsMutual {
            if checkCloudShell() {
                fmt.Println(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE_CLOUDSHELL, Language))
            } else {
                fmt.Println(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE, Language))
            }
            reader := bufio.NewReader(os.Stdin)
            input, _, err := reader.ReadLine()
            flag := string(input)
            if err != nil {
                fmt.Println(util.GetMessage(util.MSG_INVALID_PARAMETER, Language))
                return
            }
            if strings.EqualFold(flag, No) {
                fmt.Println(util.GetMessage(util.MSG_CANCELED_INITIALIZE, Language))
                return
            } else if strings.EqualFold(flag, Yes) {
                util.RemovePath(cipherPath, configPath, rootPath)
            } else {
                fmt.Println(util.GetMessage(util.MSG_INVALID_PARAMETER, Language))
                return
            }
        } else {
            util.RemovePath(cipherPath, configPath, rootPath)
            IsMutual = false
        }
    }

    cipherKey, err := LoadCipherKey()
    if err != nil {
        fmt.Println(err)
        return
    }

    configuration, err := LoadConfiguration(cipherKey)
    if err != nil {
        fmt.Println(err)
        return
    }
    profile, _ := configuration.getProfile(configuration.CurrentProfile)
    key := configureInitParam
    length := len(key)
    paramMap := make(map[string]string, length)
    for index := 0; index < length; index++ {
        if err := getInitParam(profile, paramMap, key[index]); err != nil {
            fmt.Println(err.Error())
            return
        }
    }

    NormalInit(paramMap, cipherKey)
}

func IsPathExist(paths ...string) bool {
    for _, path := range paths {
        if _, err := os.Stat(path); !os.IsNotExist(err) {
            if err != nil {
                util.CLIDebug(fmt.Sprintf("configure.isPathExist error :%v", err))
            }
            return true
        }
    }
    return false
}

func IsAkskEmpty(ak string, sk string) bool {
    return ak == NullString || sk == NullString
}

func IsKeyEmpty(paramMap map[string]string, key string) bool {
    return paramMap[key] == NullString
}

func getMode(isTokenEmpty bool) string {
    if !isTokenEmpty {
        return string(meta.XAuthToken)
    }

    return string(meta.AKSK)
}

// 没有指定mode时校验参数
func noAssignModeCheck(paramMap map[string]string, profile *Profile) error {
    if paramMap[MODE] == NullString {
        akskError, _ := IsInputKeyEmpty(paramMap, []string{ACCESS_KEY, SECRET_KEY})
        tokenError, isTokenEmpty := IsInputKeyEmpty(paramMap, []string{X_AUTH_TOKEN})
        if akskError != nil && tokenError != nil {
            return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSKORTOKEN_MUST_ERROR, Language))
        }

        if profile.AuthMode == "" {
            paramMap[MODE] = getMode(isTokenEmpty)
        }
    }

    return nil
}

func checkInputParam(paramMap map[string]string, operation string, profile *Profile) error {
    err := noAssignModeCheck(paramMap, profile)
    if err != nil {
        return err
    }
    err = modeAndKeyCheck(paramMap)
    if err != nil {
        return err
    }
    return nil
}

func IsInputKeyEmpty(paramMap map[string]string, key []string) (error, bool) {
    for index := 0; index < len(key); index++ {
        if IsKeyEmpty(paramMap, key[index]) {
            return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_REQUIRED_MISSING_ERROR, Language, key[index])), true
        }
    }
    return nil, false
}

func checkOldAksk(paramMap map[string]string, profile *Profile) error {
    if 0 == len(profile.AccessKeyId) {
        return nil
    }

    if profile.GetEncryptAccessKeyId() == paramMap[ACCESS_KEY] && profile.GetEncryptSecretAccessKey() == paramMap[SECRET_KEY] {
        return nil
    }

    var accessKey string
    var secretKey string
    fmt.Printf("Old Access Key: ")
    reader := bufio.NewReader(os.Stdin)
    input, _, err := reader.ReadLine()
    if err != nil {
        return err
    }

    accessKey = string(input)
    if profile.GetEncryptAccessKeyId() != accessKey {
        return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_AKSK_VERIFY_FAILED_ERROR, Language, ACCESS_KEY))
    }

    fmt.Printf("Old Secret Key: ")
    input, _, err = reader.ReadLine()
    secretKey = string(input)
    if err != nil {
        return err
    }
    if profile.GetEncryptSecretAccessKey() != secretKey {
        return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_AKSK_VERIFY_FAILED_ERROR, Language, SECRET_KEY))
    }

    return nil
}

func setValue(paramMap map[string]string, profile *Profile) error {
    if !IsAkskEmpty(paramMap[ACCESS_KEY], paramMap[SECRET_KEY]) {
        if err := checkOldAksk(paramMap, profile); err != nil {
            return err
        }
        if err := profile.SetEncryptAkAndSk(paramMap[ACCESS_KEY], paramMap[SECRET_KEY]); err != nil {
            return err
        }
    }

    if err := profile.setRegion(paramMap[REGION]); err != nil {
        return err
    }

    if err := profile.setAuthMode(meta.AuthMode(paramMap[MODE])); err != nil {
        return err
    }

    if paramMap[X_AUTH_TOKEN] != NullString {
        profile.SetEncryptToken(paramMap[X_AUTH_TOKEN])
        if IsAkskEmpty(profile.AccessKeyId, profile.SecretAccessKey) {
            if err := profile.setAuthMode(meta.XAuthToken); err != nil {
                return err
            }
        }
    }

    profile.setExpiredTime(paramMap[expiresAt])
    if err := profile.setOutputFormat(paramMap[OUTPUT]); err != nil {
        return err
    }
    if err := profile.SetProjectId(paramMap[PROJECT_ID]); err != nil {
        return err
    }

    if paramMap[DOMAIN_ID] != NullString {
        if profile.AuthMode != meta.AKSK {
            return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_NOT_AKSK_DOMAINId_ERROR, Language, string(profile.AuthMode)))
        }
        if err := profile.SetDomainId(paramMap[DOMAIN_ID]); err != nil {
            return err
        }
    }

    profile.setEncryptSecurityToken(paramMap[SECURITY_TOKEN])

    return nil
}

func hasModifiedParam(paramMap map[string]string) bool {
    param := []string{ACCESS_KEY, SECRET_KEY, PROJECT_ID, REGION, OUTPUT, MODE, SECURITY_TOKEN, X_AUTH_TOKEN, LANG, DOMAIN_ID}
    for index := 0; index < len(param); index++ {
        key := param[index]
        if len(paramMap[key]) != 0 {
            return true
        }
    }

    return false
}

func setOldProfileValue(paramMap map[string]string, profile *Profile) error {
    if !hasModifiedParam(paramMap) {
        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_NOCHANGE_TIP, Language))
    }

    if ((paramMap[ACCESS_KEY] != NullString) && (paramMap[SECRET_KEY] == NullString)) ||
        ((paramMap[ACCESS_KEY] == NullString) && (paramMap[SECRET_KEY] != NullString)) {
        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_NOTOGETHER_ERROR, Language))
    }

    return setValue(paramMap, profile)
}

func setDefaultValue(paramMap map[string]string) {
    if len(paramMap[OUTPUT]) == 0 {
        paramMap[OUTPUT] = "json"
    }
}

func setNewProfileValue(paramMap map[string]string, profile *Profile, operation string) error {
    if err := checkInputParam(paramMap, operation, profile); err != nil {
        return err
    }

    setDefaultValue(paramMap)

    return setValue(paramMap, profile)
}

func setProfileValue(paramMap map[string]string, profile *Profile, isProfileExist bool, operation string) error {
    if isProfileExist {
        // 如果是 init 方式修改 将mode的值设置为AKSK  因为mode的值有可能被set 改过了
        if operation == INIT {
            paramMap[MODE] = string(meta.AKSK)
        }
        // 修改
        return setOldProfileValue(paramMap, profile)
    } else {
        // 新建
        return setNewProfileValue(paramMap, profile, operation)
    }
}

func ModifyConfiguration(paramMap map[string]string, operation string) error {
    configPath := meta.GetRootPath() + configFile
    if _, err := os.Stat(configPath); os.IsNotExist(err) {
        defaultProfile := DefaultProfile
        if paramMap[PROFILE] != NullString {
            defaultProfile = paramMap[PROFILE]
        }
        configuration := CreateConfiguration(defaultProfile)
        err := saveConfiguration(configuration)
        if err != nil {
            util.CLIDebug(fmt.Sprintf("configure.modifyConfiguration save failed:%v", err))
            return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
        }
    }

    configuration, err := GetConfiguration()
    if err != nil {
        util.CLIDebug(fmt.Sprintf("configure.modifyConfiguration get configuration failed:%v", err))
        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
    }
    if paramMap[PROFILE] == NullString {
        paramMap[PROFILE] = configuration.CurrentProfile
    }
    profile, isProfileExist := configuration.getProfile(paramMap[PROFILE])
    if !isProfileExist {
        profile.ProfileName = paramMap[PROFILE]
    }

    if err := setProfileValue(paramMap, &profile, isProfileExist, operation); err != nil {
        return err
    }

    if len(paramMap[LANG]) > 0 {
        if LANG_CN != paramMap[LANG] && LANG_EN != paramMap[LANG] {
            return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_LANGUAGE_UNSUPPORT_ERROR, Language, paramMap[LANG]))
        }
        configuration.setLanguage(paramMap[LANG])
    }

    configuration.modifyProfile(profile)
    configuration.CurrentProfile = profile.ProfileName
    err = saveConfiguration(configuration)
    if err != nil {
        fmt.Println(err)
        return err
    }

    return nil
}

func SetConfigure(paramMap map[string]string) {
    err := Set(paramMap)
    if err != nil {
        fmt.Println(err)
        OperationHelp(SET)
    }
}

// set分为新建和修改
func Set(paramMap map[string]string) error {
    if paramMap == nil {
        return fmt.Errorf(util.GetMessage(util.MSG_PARAM_NO_ERROR, Language))
    }

    // 检查是否为cloud shell 环境
    if checkCloudShell() && paramMap[PROFILE] == DefaultProfile {
        if !IsMutual {
            fmt.Println(util.GetMessage(util.MSG_ASK_SURE_SET_CLOUDSHELL, Language))
            reader := bufio.NewReader(os.Stdin)
            input, _, err := reader.ReadLine()
            flag := string(input)
            if err != nil {
                fmt.Println(util.GetMessage(util.MSG_INVALID_PARAMETER, Language))
                return nil
            }
            if strings.EqualFold(flag, No) {
                fmt.Println(util.GetMessage(util.MSG_CANCELED_SET, Language))
            } else if strings.EqualFold(flag, Yes) {
                if err := ModifyConfiguration(paramMap, SET); err != nil {
                    return err
                }
                _ = util.RecordCommand(os.Args, Success)
                fmt.Println(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS, Language))
            } else {
                fmt.Println(util.GetMessage(util.MSG_INVALID_PARAMETER, Language))
            }
            return nil
        } else {
            IsMutual = false
        }
    }

    if err := ModifyConfiguration(paramMap, SET); err != nil {
        return err
    }
    _ = util.RecordCommand(os.Args, Success)
    fmt.Println(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS, Language))
    return nil
}

func checkCloudShell() (flag bool) {
    cloudShell := os.Getenv(cloudShell)
    if cloudShell == True {
        flag = true
    }
    return
}
func Show(paramMap map[string]string) {
    configuration, err := GetConfiguration()
    if err != nil {
        fmt.Println(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language))
        return
    }

    profileName := paramMap[PROFILE]

    if profileName == NullString {
        fmt.Println(util.GetMessage1(util.MSG_PARAM_REQUIRED_MISSING_ERROR, Language, PROFILE))
        return
    }

    profile, ok := configuration.getProfile(profileName)
    if !ok {
        fmt.Println(util.GetMessage1(util.MSG_CONFIG_PROFILE_NOTEXIST_ERROR, Language, profileName))
        return
    }

    jsonStr, err := json.Marshal(profile)
    if err != nil {
        fmt.Println(util.GetMessage1(util.MSG_CONFIG_PROFILE_NOTEXIST_ERROR, Language, profileName))
        return
    }
    var str bytes.Buffer
    err = json.Indent(&str, []byte(jsonStr), NullString, "    ")
    if err != nil {
        fmt.Println(util.GetMessage(util.MSG_CONFIG_PROFILE_NOTEXIST_ERROR, Language))
        return
    }
    body := str.String()

    flag := true
    for k := range paramMap {
        if strings.EqualFold(k, OUTPUT_COLS) || strings.EqualFold(k, OUTPUT_ROWS) {
            flag = false
            break
        }
    }
    if flag {
        fmt.Println(body)
        return
    }
    // 表格化打印
    configTableOutPut(paramMap, body)
}

func getJsonByte(config Configuration) ([]byte, error) {
    jsonByte, err := json.Marshal(config) // 转换成JSON返回的是byte[]
    if err != nil {
        return nil, err
    }
    return jsonByte, nil
}

func List(paramMap map[string]string) {
    configuration, err := GetConfiguration()
    if err != nil {
        fmt.Println(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language))
        return
    }
    configuration.Crypter = NullString
    jsonStr, err := getJsonByte(configuration)
    if err != nil {
        fmt.Println(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language))
    }
    var str bytes.Buffer
    err = json.Indent(&str, []byte(jsonStr), SpaceStr, "    ")
    if err != nil {
        fmt.Println(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language))
        return
    }
    body := str.String()

    flag := true
    for k := range paramMap {
        if strings.EqualFold(k, OUTPUT_COLS) || strings.EqualFold(k, OUTPUT_ROWS) {
            flag = false
            break
        }
    }
    if flag {
        fmt.Println(body)
        return
    }
    // 表格化打印
    configTableOutPut(paramMap, body)

}

func configTableOutPut(paramMap map[string]string, body string) {
    var rows string
    var cols string
    for k, v := range paramMap {
        if strings.EqualFold(k, OUTPUT_ROWS) {
            rows = v
        } else if strings.EqualFold(k, OUTPUT_COLS) {
            cols = v
        }
    }
    format := "table"
    columns := make([]util.Column, 1)
    numColum := util.Column{
        Name:    "NO.",
        ColPath: "@index",
        Align:   util.ALIGN_CENTRE,
    }
    columns[0] = numColum
    if cols != NullString {
        varStr := strings.Split(cols, Comma)
        for _, v := range varStr {
            column := util.Column{
                Name:  v,
                Align: util.ALIGN_CENTRE,
            }
            columns = append(columns, column)
        }
    }

    tablePrintInfo := util.TablePrintInfo{
        TablePath: rows,
        Columns:   columns,
    }
    tablePrintInfo.Columns = columns
    output := &util.OutputDefinition{
        PrettyJson:  "",
        TableFormat: &tablePrintInfo,
    }

    util.TableOutput(body, output, format)
}

func Delete(paramMap map[string]string) {
    configuration, err := GetConfiguration()
    if err != nil {
        fmt.Println(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language))
        return
    }

    if paramMap[PROFILE] == NullString {
        fmt.Println(util.GetMessage1(util.MSG_PARAM_REQUIRED_MISSING_ERROR, Language, PROFILE))
        return
    }

    // 若该profile不存在，直接返回，并且输出提示信息，该profile不存在
    if configuration.getProfileIndex(paramMap[PROFILE]) == -1 {
        fmt.Println(util.GetMessage1(util.MSG_CONFIG_PROFILE_NOTEXIST_ERROR, Language, paramMap[PROFILE]))
        return
    }

    configuration.deleteProfile(paramMap[PROFILE])
    if configuration.isEmpty() {
        deleteConfiguration()
    } else {
        // set first profile as current file
        configuration.CurrentProfile = configuration.Profiles[0].ProfileName
        err = saveConfiguration(configuration)
        if err != nil {
            util.CLIDebug(fmt.Sprintf("delete configure failed:%v", err))
            fmt.Println(util.GetMessage1(util.MSG_CONFIG_PROFILE_DELETE_ERROR, Language, paramMap[PROFILE]))
            return
        }
    }
    _ = util.RecordCommand(os.Args, Success)
    fmt.Println(util.GetMessage1(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS, Language, paramMap[PROFILE]))
}

func getConfigureParamUsage(param string) (usage string) {
    if PROFILE == param {
        usage = "profile name"
    } else if ACCESS_KEY == param {
        usage = "access key"
    } else if SECRET_KEY == param {
        usage = "secrete key"
    } else if PROJECT_ID == param {
        usage = "project id"
    } else if REGION == param {
        usage = "region id"
    } else if OUTPUT == param {
        usage = "output format"
    } else if MODE == param {
        usage = "authentication mode"
    } else {
        usage = param
    }

    return
}

func configureInitHelp() {
    fmt.Println(SpaceStr + util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP, Language))
    fmt.Println()
    fmt.Println(USAGE + ":")
    fmt.Println(SpaceStr + "hcloud configure init")
    fmt.Println()
}

func configureSetHelp() {
    fmt.Println(SpaceStr + util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP, Language))
    fmt.Println()
    fmt.Println(USAGE + ":")
    fmt.Println(SpaceStr + "hcloud configure set --profile=profileName --param1=value1 ...")
    fmt.Println()

    fourSpace := SpaceStr + SpaceStr
    fmt.Println(PARAMS)
    param := configureSetParam
    for index := 0; index < len(param); index++ {
        fmt.Println(SpaceStr + ParamPrefix + param[index] + util.NewlineSeparator + fourSpace + "optional" + fourSpace + "string" + fourSpace + getConfigureParamUsage(param[index]))
    }
}

func configureListHelp() {
    fmt.Println(SpaceStr + util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP, Language))
    fmt.Println()
    fmt.Println(USAGE + ":")
    fmt.Println(SpaceStr + "hcloud configure list [--output-rows=profiles]")
    fmt.Println()

    fourSpace := SpaceStr + SpaceStr
    fmt.Println(PARAMS)
    param := configureListParam
    for index := 0; index < len(param); index++ {
        fmt.Println(SpaceStr + ParamPrefix + param[index] + util.NewlineSeparator + fourSpace + "optional" + fourSpace + "string" + fourSpace + getConfigureParamUsage(param[index]))
    }
}

func configureShowHelp() {
    fmt.Println(SpaceStr + util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP, Language))
    fmt.Println()
    fmt.Println(USAGE + ":")
    fmt.Println(SpaceStr + "hcloud configure show --profile=profileName [--output-cols=name,mode,accessKeyId,secretAccessKey]")
    fmt.Println()

    fourSpace := SpaceStr + SpaceStr
    fmt.Println(PARAMS)
    param := configureShowParam
    for index := 0; index < len(param); index++ {
        required := "optional"
        if param[index] == PROFILE {
            required = "required"
        }
        fmt.Println(SpaceStr + ParamPrefix + param[index] + util.NewlineSeparator + fourSpace + required + fourSpace + "string" + fourSpace + getConfigureParamUsage(param[index]))
    }
}

func configureDeleteHelp() {
    fmt.Println(SpaceStr + util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP, Language))
    fmt.Println()
    fmt.Println(USAGE + ":")
    fmt.Println(SpaceStr + "hcloud configure delete --profile=profileName")
    fmt.Println()

    fourSpace := SpaceStr + SpaceStr
    fmt.Println(PARAMS)
    param := configureDeleteParam
    for index := 0; index < len(param); index++ {
        required := "optional"
        if PROFILE == param[index] {
            required = "required"
        }
        fmt.Println(SpaceStr + ParamPrefix + param[index] + util.NewlineSeparator + fourSpace + required + fourSpace + "string" + fourSpace + getConfigureParamUsage(param[index]))
    }
}

func OperationHelp(operation string) {
    ShowCliInfo()
    fmt.Println(DESCRIPTION + ":")

    switch operation {
    case INIT:
        configureInitHelp()
    case SET:
        configureSetHelp()
    case LIST:
        configureListHelp()
    case SHOW:
        configureShowHelp()
    case DELETE:
        configureDeleteHelp()
    }
}

func ConfigureHelp(command string) {
    ShowCliInfo()
    fmt.Println(DESCRIPTION + ":")
    cmd := ConfigureCmd
    if strings.EqualFold(command, "configure") {
        fmt.Println(SpaceStr + util.GetMessage(util.MSG_CONFIG_HELP_TIP, Language))
    } else if strings.EqualFold(command, "auto-complete") {
        fmt.Println(SpaceStr + util.GetMessage(util.MSG_AUTO_COMPLETE_HELP_TIP, Language))
        cmd = CompleteCmd
    }
    fmt.Println()
    fmt.Println(USAGE + ":")
    fmt.Println(SpaceStr + "hcloud configure <operation> --param1=value1 ...")
    fmt.Println()
    fmt.Println("Available Operations:")
    for i := 0; i < len(cmd); i++ {
        fmt.Println(SpaceStr + cmd[i])
    }
}

func SetLanguage() error {

    c, err := GetConfiguration()
    if err != nil {
        util.CLIDebug(fmt.Sprintf("configure.SetLanguage getConfiguration failed:%v", err))
        return nil
    }
    if len(c.Language) > 0 {
        Language = c.Language
    }
    return nil
}
