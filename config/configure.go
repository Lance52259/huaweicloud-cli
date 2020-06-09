package config

import (
        "bufio"
        "encoding/json"
        "fmt"
        "hwcloudcli/meta"
        "hwcloudcli/util"
        "io/ioutil"
        "os"
        "strings"
)

type Configuration struct {
        CryptKey       string    `json:"cryptKey,omitempty"`
        Crypter        string    `json:"crypter"`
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

func (conf *Configuration) listProfiles(mode string) {

        fmt.Println("language       : ", conf.Language)
        fmt.Println("currentProfile : ", conf.CurrentProfile)
        for index := 0; index < len(conf.Profiles); index++ {
                profile := conf.Profiles[index]
                fmt.Println("----------------------------------------------------------")
                if "json" == mode {
                        profile.ShowJson()
                } else {
                        profile.ShowTable()
                }
                if (len(conf.Profiles) - 1) == index {
                        fmt.Println("----------------------------------------------------------")
                }
        }
}

func (conf *Configuration) showProfile(profileName, mode string) {
        profile, ok := conf.getProfile(profileName)
        if !ok {
                fmt.Println(util.GetMessage1(util.MSG_CONFIG_PROFILE_NOTEXIST_ERROR, Language, profileName))
                return
        }

        if "json" == mode {
                profile.ShowJson()
        } else {
                profile.ShowTable()
        }
}

func (conf *Configuration) isEmpty() bool {
        return 0 == len(conf.Profiles)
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
        if nil != err {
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
        configuration, err := getConfiguration()
        if nil != err {
                return profile, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language))
        }

        if NullString == name {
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
        configuration, err := getConfiguration()
        if nil != err {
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

        if INIT == operation {
                //init为交互式命令，参数应该为空
        } else if SET == operation {
                param = configureSetParam
        } else if SHOW == operation {
                param = configureShowParam
        } else if DELETE == operation {
                param = configureDeleteParam
        } else if LIST == operation {
                param = configureListParam
        } else {
                return fmt.Errorf(util.GetMessage1(util.MSG_UNKNOW_COMMAND_ERROR, Language, operation))
        }

        for k := range paramMap {
                if !util.IsContainParam(k, param) {
                        return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_INVALID_ERROR, Language, k))
                }
        }

        return nil
}

//如果mode=aksk 则需要有access-key和secret-key参数 并且不能有 X-Auth-Token参数
//如果mode=token 则需要有X-Auth-Token 并且不能有access-key和secret-key参数
func modeAndKeyCheck(paramMap map[string]string) error {
        var mode = paramMap[MODE]
        _, akInParam := paramMap[ACCESS_KEY]
        _, skInParam := paramMap[SECRET_KEY]
        _, xAuTokenInParam := paramMap[X_AUTH_TOKEN]
        //如果mode=aksk 则需要有access-key和secret-key参数 并且不能有 X-Auth-Token参数
        if strings.EqualFold(mode, string(meta.AKSK)) {
                if xAuTokenInParam {
                        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_TOKEN_DISABLED_ERROR, Language))
                }
                if !(akInParam && skInParam) {
                        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_MUST_ERROR, Language))

                }
        } else if strings.EqualFold(mode, string(meta.XAuthToken)) {
                //如果mode=token 则需要有X-Auth-Token 并且不能有access-key和secret-key参数
                if akInParam || skInParam {
                        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_DISABLED_ERROR, Language))

                }
                if !(xAuTokenInParam) {
                        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_TOKEN_MUST_ERROR, Language))

                }
        } else {
                //如果mode为其它 则不支持
                return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_MODE_UNSUPPORT_ERROR, Language, mode))
        }
        return nil
}

func NormalInit(paramMap map[string]string, cipherKey CipherKey) {
        configuration, err := LoadConfiguration(cipherKey)
        if nil != err {
                fmt.Println(err)
                return
        }
        profile, isProfileExist := configuration.getProfile(configuration.CurrentProfile)

        /* init 按照新建处理 */
        if !isProfileExist {
                profile.ProfileName = configuration.CurrentProfile
        }
        if err := setProfileValue(paramMap, &profile, isProfileExist, INIT); nil != err {
                fmt.Println(err)
                return
        }

        configuration.modifyProfile(profile)
        err = saveConfiguration(configuration)
        if nil != err {
                fmt.Println(err)
                return
        }
        _ = util.RecordCommand(os.Args, "success")

        starStr := strings.Repeat("*", 56)
        fmt.Println()
        fmt.Println(starStr)
        fmt.Println(starStr)
        fmt.Println(strings.Repeat("*", 19) + strings.Repeat(" ", 2) + util.GetMessage(util.MSG_CONFIG_INIT_SUCCESS, Language) + strings.Repeat(" ", 2) + strings.Repeat("*", 19))
        fmt.Println(starStr)
        fmt.Println(starStr)
}

/* 将字符串的前len-n位字符转为*,其中len是字符串的长度 */
func convertKey(inStr string, count int) (outStr string) {
        length := len(inStr)

        if length < count {
                return strings.Repeat("*", length)
        } else {
                return strings.Repeat("*", length-count) + inStr[length-count:]
        }
}

func getConfiguration() (Configuration, error) {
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
                if nil != err {
                        return configuration, err
                }
                defer removePath(configPathBak)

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
                if err = saveConfiguration(configuration); nil != err {
                        util.CLIDebug(fmt.Sprintf("configure.getConfiguration save config.json failed:%v", err))
                        return configuration, err
                }
        } else {
                cipherKey, err := getCipherKey()
                if err != nil {
                        util.CLIDebug(fmt.Sprintf("configure.getConfiguration failed to get cipherKey, please re-initialize:%v", err))
                        return configuration, err
                }

                rootCryptKey := util.CreateCryptKey(cipherKey.roots)
                cryptKey, err := getDecryptCryptKey(configuration.Crypter, rootCryptKey)
                if err != nil {
                        util.CLIDebug(fmt.Sprintf("configure.getConfiguration failed to encrypt CryptKey:%v", err))
                        return configuration, err
                }
                // 给configuration的CryptKey字段赋值明文
                configuration.Crypter = cryptKey
        }
        return configuration, nil
}

func getAndPrintAccessKey(profile Profile) string {
        var accessKey string
        if NullString != profile.AccessKeyId {
                accessKey = profile.GetEncryptAccessKeyId()
        }
        fmt.Printf("Access Key[%s]: ", convertKey(accessKey, 4))

        return accessKey
}

func getAndPrintSecretKey(profile Profile) string {
        var secretKey string

        if NullString != profile.SecretAccessKey {
                secretKey = profile.GetEncryptSecretAccessKey()
        }
        fmt.Printf("Secret Key[%s]: ", convertKey(secretKey, 4))

        return secretKey
}

func getAndPrintProject(profile Profile) string {
        var projectId string

        if NullString != profile.ProjectId {
                projectId = profile.ProjectId
        }
        fmt.Printf("Default Project ID[%s]: ", projectId)

        return projectId
}

func getAndPrintRegion(profile Profile) string {
        var region string

        if NullString != profile.Region {
                region = profile.Region
        }
        fmt.Printf("Default Region Name[%s]: ", region)

        return region
}

func getAndPrintOutput(profile Profile) string {
        var output string

        if NullString != profile.OutputFormat {
                output = profile.OutputFormat
        } else {
                output = "json"
        }
        fmt.Printf("Default Output Format[%s]: ", output)

        return output
}

func getAndPrintDefaultValue(profile Profile, key string) string {
        var value string

        switch key {
        case ACCESS_KEY:
                value = getAndPrintAccessKey(profile)
        case SECRET_KEY:
                value = getAndPrintSecretKey(profile)
        case PROJECT_ID:
                value = getAndPrintProject(profile)
        case REGION:
                value = getAndPrintRegion(profile)
        case OUTPUT:
                value = getAndPrintOutput(profile)
        default:
                return ""
        }

        return value
}

func getInitParam(profile Profile, paramMap map[string]string, key string) error {
        var inputStr string

        value := getAndPrintDefaultValue(profile, key)

        reader := bufio.NewReader(os.Stdin)
        input, _, err := reader.ReadLine()
        if nil != err {
                return err
        }

        inputStr = string(input)
        if NullString != inputStr {
                paramMap[key] = inputStr
        } else if (NullString == value) && util.IsContainParam(value, []string{ACCESS_KEY, SECRET_KEY}) {
                return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_REQUIRED_MISSING_ERROR, Language, key))
        } else {
                paramMap[key] = value
        }

        return nil
}

func InteractiveInitConfig() {
        cipherPath := meta.GetRootPath() + cipherFile
        configPath := meta.GetRootPath() + configFile
        rootPath := meta.GetRootPath() + cipherRoot

        isPathExist := isPathExist(cipherPath, configPath, rootPath)
        if isPathExist {
                fmt.Println(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE, Language))
                reader := bufio.NewReader(os.Stdin)
                input, _, err := reader.ReadLine()
                flag := string(input)
                if nil != err {
                        fmt.Println(util.GetMessage(util.MSG_INVALID_PARAMETER, Language))
                        return
                }
                if strings.EqualFold(flag, "n") {
                        fmt.Println(util.GetMessage(util.MSG_CANCELED_INITIALIZE, Language))
                        return
                } else if strings.EqualFold(flag, "y") {
                        removePath(cipherPath, configPath, rootPath)
                } else {
                        fmt.Println(util.GetMessage(util.MSG_INVALID_PARAMETER, Language))
                        return
                }
        }

        cipherKey, err := LoadCipherKey()
        if nil != err {
                fmt.Println(err)
                return
        }

        configuration, err := LoadConfiguration(cipherKey)
        if nil != err {
                fmt.Println(err)
                return
        }
        profile, _ := configuration.getProfile(configuration.CurrentProfile)
        key := configureInitParam
        length := len(key)
        paramMap := make(map[string]string, length)
        for index := 0; index < length; index++ {
                if err := getInitParam(profile, paramMap, key[index]); nil != err {
                        fmt.Println(err.Error())
                        return
                }
        }

        NormalInit(paramMap, cipherKey)
}

func isPathExist(paths ...string) bool {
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
        return "" == ak || "" == sk
}

func IsKeyEmpty(paramMap map[string]string, key string) bool {
        return NullString == paramMap[key]
}

func getMode(isTokenEmpty bool) string {
        if !isTokenEmpty {
                return string(meta.XAuthToken)
        }

        return string(meta.AKSK)
}

/* 没有指定mode时校验参数 */
func noAssignModeCheck(paramMap map[string]string, profile *Profile) error {
        if paramMap[MODE] == "" {
                akskError, _ := IsInputKeyEmpty(paramMap, []string{ACCESS_KEY, SECRET_KEY})
                tokenError, isTokenEmpty := IsInputKeyEmpty(paramMap, []string{X_AUTH_TOKEN})
                if nil != akskError && nil != tokenError {
                        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSKORTOKEN_MUST_ERROR, Language))
                }

                if "" == profile.AuthMode {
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
        if nil != err {
                return err
        }

        accessKey = string(input)
        if profile.GetEncryptAccessKeyId() != accessKey {
                return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_AKSK_VERIFY_FAILED_ERROR, Language, ACCESS_KEY))
        }

        fmt.Printf("Old Secret Key: ")
        input, _, err = reader.ReadLine()
        secretKey = string(input)
        if nil != err {
                return err
        }
        if profile.GetEncryptSecretAccessKey() != secretKey {
                return fmt.Errorf(util.GetMessage1(util.MSG_CONFIG_AKSK_VERIFY_FAILED_ERROR, Language, SECRET_KEY))
        }

        return nil
}

func setValue(paramMap map[string]string, profile *Profile) error {
        if !IsAkskEmpty(paramMap[ACCESS_KEY], paramMap[SECRET_KEY]) {
                if err := checkOldAksk(paramMap, profile); nil != err {
                        return err
                }
                profile.SetEncryptAccessKeyId(paramMap[ACCESS_KEY])
                profile.SetEncryptSecretAccessKey(paramMap[SECRET_KEY])
        }

        if NullString != paramMap[REGION] {
                profile.setRegion(paramMap[REGION])
        }

        if NullString != paramMap[MODE] {
                profile.setAuthMode(meta.AuthMode(paramMap[MODE]))
        }

        if NullString != paramMap[X_AUTH_TOKEN] {
                profile.SetEncryptToken(paramMap[X_AUTH_TOKEN])
                if IsAkskEmpty(profile.AccessKeyId, profile.SecretAccessKey) {
                        profile.setAuthMode(meta.XAuthToken)
                }
        }

        if NullString != paramMap[expiresAt] {
                profile.setExpiredTime(paramMap[expiresAt])
        }

        if NullString != paramMap[OUTPUT] {
                profile.setOutputFormat(paramMap[OUTPUT])
        }

        if NullString != paramMap[PROJECT_ID] {
                profile.SetProjectId(paramMap[PROJECT_ID])
        }

        if NullString != paramMap[SECURITY_TOKEN] {
                profile.setEncryptSecurityToken(paramMap[SECURITY_TOKEN])
        }

        return nil
}

func hasModifiedParam(paramMap map[string]string) bool {
        param := []string{ACCESS_KEY, SECRET_KEY, PROJECT_ID, REGION, OUTPUT, MODE, SECURITY_TOKEN, X_AUTH_TOKEN, LANG}
        for index := 0; index < len(param); index++ {
                key := param[index]
                if 0 != len(paramMap[key]) {
                        return true
                }
        }

        return false
}

func setOldProfileValue(paramMap map[string]string, profile *Profile) error {
        if !hasModifiedParam(paramMap) {
                return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_NOCHANGE_TIP, Language))
        }

        if ((NullString != paramMap[ACCESS_KEY]) && (NullString == paramMap[SECRET_KEY])) ||
                ((NullString == paramMap[ACCESS_KEY]) && (NullString != paramMap[SECRET_KEY])) {
                return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_NOTOGETHER_ERROR, Language))
        }

        return setValue(paramMap, profile)
}

func setDefaultValue(paramMap map[string]string) {
        if 0 == len(paramMap[OUTPUT]) {
                paramMap[OUTPUT] = "json"
        }
}

func setNewProfileValue(paramMap map[string]string, profile *Profile, operation string) error {
        if err := checkInputParam(paramMap, operation, profile); nil != err {
                return err
        }

        setDefaultValue(paramMap)

        return setValue(paramMap, profile)
}

func setProfileValue(paramMap map[string]string, profile *Profile, isProfileExist bool, operation string) error {
        if isProfileExist {
                //如果是 init 方式修改 将mode的值设置为AKSK  因为mode的值有可能被set 改过了
                if operation == INIT {
                        paramMap[MODE] = string(meta.AKSK)
                }
                //修改
                return setOldProfileValue(paramMap, profile)
        } else {
                //新建
                return setNewProfileValue(paramMap, profile, operation)
        }
}

func modifyConfiguration(paramMap map[string]string, operation string) error {
        configPath := meta.GetRootPath() + configFile
        if _, err := os.Stat(configPath); os.IsNotExist(err) {
                defaultProfile := DefaultProfile
                if NullString != paramMap[PROFILE] {
                        defaultProfile = paramMap[PROFILE]
                }
                configuration := CreateConfiguration(defaultProfile)
                err := saveConfiguration(configuration)
                if err != nil {
                        util.CLIDebug(fmt.Sprintf("configure.modifyConfiguration save failed:%v", err))
                        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
                }
        }

        configuration, err := getConfiguration()
        if err != nil {
                util.CLIDebug(fmt.Sprintf("configure.modifyConfiguration get configuration failed:%v", err))
                return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
        }
        if NullString == paramMap[PROFILE] {
                paramMap[PROFILE] = configuration.CurrentProfile
        }
        profile, isProfileExist := configuration.getProfile(paramMap[PROFILE])
        if !isProfileExist {
                profile.ProfileName = paramMap[PROFILE]
        }

        if err := setProfileValue(paramMap, &profile, isProfileExist, operation); nil != err {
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
        if nil != err {
                fmt.Println(err)
                return err
        }

        return nil
}

/* set分为新建和修改 */
func Set(paramMap map[string]string) error {
        if nil == paramMap {
                return fmt.Errorf(util.GetMessage(util.MSG_PARAM_NO_ERROR, Language))
        }
        if err := modifyConfiguration(paramMap, SET); nil != err {
                return err
        }
        _ = util.RecordCommand(os.Args, "success")
        return nil
}

func Show(paramMap map[string]string) {
        configuration, err := getConfiguration()
        if nil != err {
                fmt.Println(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language))
                return
        }

        if NullString == paramMap[PROFILE] {
                fmt.Println(util.GetMessage1(util.MSG_PARAM_REQUIRED_MISSING_ERROR, Language, PROFILE))
                return
        }

        configuration.showProfile(paramMap[PROFILE], paramMap[OUTPUT])
}

func List(paramMap map[string]string) {
        configuration, err := getConfiguration()
        if nil != err {
                fmt.Println(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language))
                return
        }

        configuration.listProfiles(paramMap[OUTPUT])
}

func Delete(paramMap map[string]string) {
        configuration, err := getConfiguration()
        if nil != err {
                fmt.Println(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language))
                return
        }

        if NullString == paramMap[PROFILE] {
                fmt.Println(util.GetMessage1(util.MSG_PARAM_REQUIRED_MISSING_ERROR, Language, PROFILE))
                return
        }

        /* 若该profile不存在，直接返回，并且输出提示信息，该profile不存在 */
        if -1 == configuration.getProfileIndex(paramMap[PROFILE]) {
                fmt.Println(util.GetMessage1(util.MSG_CONFIG_PROFILE_NOTEXIST_ERROR, Language, paramMap[PROFILE]))
                return
        }

        configuration.deleteProfile(paramMap[PROFILE])
        if configuration.isEmpty() {
                deleteConfiguration()
        } else {
                /* set first profile as current file */
                configuration.CurrentProfile = configuration.Profiles[0].ProfileName
                err = saveConfiguration(configuration)
                if nil != err {
                        util.CLIDebug(fmt.Sprintf("delete configure failed:%v", err))
                        fmt.Println(util.GetMessage1(util.MSG_CONFIG_PROFILE_DELETE_ERROR, Language, paramMap[PROFILE]))
                        return
                }
        }
        _ = util.RecordCommand(os.Args, "success")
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
                fmt.Println(SpaceStr + ParamPrefix + param[index] + "\n" + fourSpace + "optional" + fourSpace + "string" + fourSpace + getConfigureParamUsage(param[index]))
        }
}

func configureListHelp() {
        fmt.Println(SpaceStr + util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP, Language))
        fmt.Println()
        fmt.Println(USAGE + ":")
        fmt.Println(SpaceStr + "hcloud configure list [--output={table|json}]")
        fmt.Println()

        fourSpace := SpaceStr + SpaceStr
        fmt.Println(PARAMS)
        param := configureListParam
        for index := 0; index < len(param); index++ {
                fmt.Println(SpaceStr + ParamPrefix + param[index] + "\n" + fourSpace + "optional" + fourSpace + "string" + fourSpace + getConfigureParamUsage(param[index]))
        }
}

func configureShowHelp() {
        fmt.Println(SpaceStr + util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP, Language))
        fmt.Println()
        fmt.Println(USAGE + ":")
        fmt.Println(SpaceStr + "hcloud configure show --profile=profileName [--output={table|json}]")
        fmt.Println()

        fourSpace := SpaceStr + SpaceStr
        fmt.Println(PARAMS)
        param := configureShowParam
        for index := 0; index < len(param); index++ {
                required := "optional"
                if PROFILE == param[index] {
                        required = "required"
                }
                fmt.Println(SpaceStr + ParamPrefix + param[index] + "\n" + fourSpace + required + fourSpace + "string" + fourSpace + getConfigureParamUsage(param[index]))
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
                fmt.Println(SpaceStr + ParamPrefix + param[index] + "\n" + fourSpace + required + fourSpace + "string" + fourSpace + getConfigureParamUsage(param[index]))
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

func ConfigureHelp() {
        ShowCliInfo()
        fmt.Println(DESCRIPTION + ":")
        fmt.Println(SpaceStr + util.GetMessage(util.MSG_CONFIG_HELP_TIP, Language))
        fmt.Println()
        fmt.Println(USAGE + ":")
        fmt.Println(SpaceStr + "hcloud configure <operation> --param1=value1 ...")
        fmt.Println()
        fmt.Println("Available Operations:")
        cmd := ConfigureCmd
        for i := 0; i < len(cmd); i++ {
                fmt.Println(SpaceStr + cmd[i])
        }
}

func SetLanguage() error {

        c, err := getConfiguration()
        if nil != err {
                util.CLIDebug(fmt.Sprintf("configure.SetLanguage getConfiguration failed:%v", err))
                return nil
        }
        if len(c.Language) > 0 {
                Language = c.Language
        }
        return nil
}
