package config

import (
	"encoding/json"
	"fmt"
	"hwcloudcli/util"
	"io/ioutil"
	"os"
	"strings"
)

const (
	configFile     = "config.json"
	DefaultProfile = "default"
	SpaceStr = "  "
	NullString = ""
	ACCESS_KEY = "access-key"
	SECRET_KEY = "secret-key"
	REGION = "region"
	OUTPUT = "output"
	X_AUTH_TOKEN = "X-Auth-Token"
	X_SUBJECT_TOKEN = "X-Subject-Token"
	MODE = "mode"
	INIT = "init"
	LIST = "list"
	SHOW = "show"
	DELETE = "delete"
	SET = "set"
	PROFILE = "profile"
	PROJECT = "project"
	CONFIGURATION_NOT_EXIT="configuration not exist, please use configure init to init configuration first"
	OPERATION = "Operation"
	DESCRIPTION = "Description"
	PARAMS = "Params"
	STSTOKEN = "stsToken"
)

var (
	CurrentProfile = DefaultProfile
	ConfigureCmd = []string {INIT, SET, LIST, SHOW, DELETE}
	configureInitParam = []string {ACCESS_KEY, SECRET_KEY, PROJECT, REGION, OUTPUT}
	configureSetParam = [] string {PROFILE, ACCESS_KEY, SECRET_KEY, PROJECT, REGION, OUTPUT, MODE, STSTOKEN, X_AUTH_TOKEN}
	configureShowParam = [] string {PROFILE, OUTPUT}
	configureListParam = [] string {OUTPUT}
	configureDeleteParam = [] string {PROFILE}
)

type Configuration struct {
	CurrentProfile string `json:"current"`
	Profiles       []Profile `json:"profiles"`
}

func CreateConfiguration() Configuration {
	return Configuration {
		CurrentProfile: CurrentProfile,
		Profiles:       []Profile {
			CreateProfile(DefaultProfile),
		},
	}
}

func (conf *Configuration) getProfile(name string) (Profile, bool) {
	for _, pf := range conf.Profiles {
		if pf.ProfileName == name {
			return pf, true
		}
	}

	return Profile{}, false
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

	conf.Profiles = append(conf.Profiles[:profileIdx], conf.Profiles[profileIdx + 1:]...)
}

func (conf *Configuration) listProfiles(mode string) {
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
		fmt.Println(profileName, "profile is not exist")
		return
	}

	if "json" == mode {
		profile.ShowJson()
	} else {
		profile.ShowTable()
	}
}

func SetDefaultPath() {
	if util.IsWindows() {
		SetRootPath(util.GetHomePath() + "\\.hcloud\\")
		SetMetadataPath(GetRootPath() + MetaDataName + "\\")
		SetTemplateMetaPath(GetMetadataPath() + TemplateMeta + "\\")
		SetCustomMetaPath(GetMetadataPath() + CustomMeta + "\\")
	} else {
		SetRootPath(util.GetHomePath() + "/.hcloud/")
		SetMetadataPath(GetRootPath() + MetaDataName + "/" )
		SetTemplateMetaPath(GetMetadataPath() + TemplateMeta + "/")
		SetCustomMetaPath(GetMetadataPath() + CustomMeta + "/")
	}
}

func (conf *Configuration) isEmpty() bool {
	return 0 == len(conf.Profiles)
}

func saveConfiguration(configuration Configuration) (err error) {
	configBytes, err := json.MarshalIndent(configuration, "", "\t")
	if nil != err {
		return err
	}

	path := GetRootPath() + configFile
	err = ioutil.WriteFile(path, configBytes, 0600)
	if err != nil {
		return err
	}
	return nil
}

func LoadConfiguration() (Configuration, error) {
	var configuration Configuration

	configPath := GetRootPath() + configFile
	if _, err := os.Stat(configPath); os.IsNotExist(err) {

		configuration = CreateConfiguration()
		err := saveConfiguration(configuration)
		if err != nil {
			return configuration, fmt.Errorf("save failed %v", err)
		}

		return configuration, nil
	}

	configBytes, err := ioutil.ReadFile(configPath)
	if err != nil {
		return CreateConfiguration(), fmt.Errorf("reading config %s", configPath)
	}

	err = json.Unmarshal(configBytes, &configuration)
	if err != nil {
		return configuration, err
	}

	return configuration, nil
}

func deleteConfiguration() {
	configPath := GetRootPath() + configFile
	_ = os.Remove(configPath)
}

func GetProfile(name string) (Profile, error) {
	var profile Profile
	configuration, err := getConfiguration()
	if nil != err {
		util.LogError(err.Error())
		return profile, fmt.Errorf(CONFIGURATION_NOT_EXIT)
	}

	if NullString == name {
		name = configuration.CurrentProfile
	}

	profile, ok := configuration.getProfile(name)
	if !ok {
		return profile, fmt.Errorf("unkown profile %s", name)
	}

	return profile, nil
}

func GetCurrentProfile() (Profile, error) {
	return GetProfile(CurrentProfile)
}

func LoadCurrentProfile() (Profile, error) {

	var profile Profile
	configuration, err := getConfiguration()
	if nil != err {
		util.LogError(err.Error())
		return profile, fmt.Errorf(CONFIGURATION_NOT_EXIT)
	}

	profile, ok := configuration.getProfile(configuration.CurrentProfile)
	if !ok {
		panic("current profile is not set")
	}

	SetCurrentProfile(configuration.CurrentProfile)

	return profile, nil
}

func GetDefaultProfile() (Profile, error) {
	return GetProfile(DefaultProfile)
}

func SetCurrentProfile(curName string) {
	if 0 != len(curName) {
		CurrentProfile = curName
	}
}

func isValidKey(key string, param []string) bool {
	for index := 0; index < len(param); index++ {
		if key == param[index] {
			return true
		}
	}

	return false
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
		return fmt.Errorf(operation + " is invalid")
	}

	for k := range paramMap {
		if !isValidKey(k, param) {
			return fmt.Errorf(k + " is invalid param")
		}
	}

	return nil
}

func NormalInit(paramMap map[string]string) {
	configuration, err := LoadConfiguration()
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
		util.LogError(err.Error())
		fmt.Print(err)
		return
	}

	_ = util.RecordCommand(os.Args, "success")

	starStr := strings.Repeat("*", 54)
	fmt.Println()
	fmt.Println(starStr)
	fmt.Println(starStr)
	fmt.Println(strings.Repeat("*", 11) + "init configuration successfully" + strings.Repeat("*",12))
	fmt.Println(starStr)
	fmt.Print(starStr)
}

/* 将字符串的前len-n位字符转为*,其中len是字符串的长度 */
func convertKey(inStr string, count int) (outStr string){
	length := len(inStr)

	if length < count {
		return strings.Repeat("*", length)
	} else {
		return inStr[0:length-count] + strings.Repeat("*", count)
	}
}

func getConfiguration() (Configuration, error) {
	var configuration Configuration
	configPath := GetRootPath() + configFile

	configBytes, err := ioutil.ReadFile(configPath)
	if err != nil {
		return configuration, err
	}

	err = json.Unmarshal(configBytes, &configuration)
	if err != nil {
		return configuration, err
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
	var project string

	if NullString != profile.Project {
		project = profile.Project
	}
	fmt.Printf("Default Project ID[%s]: ", project)

	return project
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

func getAndPrintDefaultValue (profile Profile, key string) string {
    var value string

	switch key {
	case ACCESS_KEY:
	    value = getAndPrintAccessKey(profile)
	case SECRET_KEY:
	    value = getAndPrintSecretKey(profile)
	case PROJECT:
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

	/* configure init时可能存在不需要输入的场景 */
	_, err := fmt.Scanln(&inputStr)
	if nil != err {
		util.LogError(err.Error())
	}

	if NullString != inputStr {
		paramMap[key] = inputStr
	} else if (NullString == value) && (ACCESS_KEY == key || SECRET_KEY == key) {
		return fmt.Errorf("%s must input", key)
	} else {
		paramMap[key] = value
	}

	return nil
}

func agreeCheck() bool {
	ShowStatement()
	var input string
	_, err := fmt.Scanln(&input)
	if nil != err {
		return false
	}

	return "yes" == input
}

func InteractiveInitConfig() {
	if !agreeCheck() {
		return
	}

	paramMap := make(map[string]string, 4)


	configuration, err := LoadConfiguration()
	if nil != err {
		fmt.Println(err)
		return
	}

	profile, _ := configuration.getProfile(configuration.CurrentProfile)

	key := configureInitParam
	for index  := 0; index < len(key); index++ {
		if err := getInitParam(profile, paramMap, key[index]); nil != err {
			fmt.Println(err.Error())
			return
		}
	}

	NormalInit(paramMap)
}

func IsAkskEmpty(ak string, sk string) bool {
	return "" == ak || "" == sk
}

func IsKeyEmpty (paramMap map[string]string, key string) bool {
	return NullString == paramMap[key]
}

func getMode(isTokenEmpty bool) string {
	if !isTokenEmpty {
		return string(XAuthToken)
	}

	return string(AKSK)
}

/* 没有指定mode时校验参数 */
func noAssignModeCheck(paramMap map[string]string, profile *Profile) error {
	akskError, _ := IsInputKeyEmpty(paramMap, []string{ACCESS_KEY, SECRET_KEY})
	tokenError, isTokenEmpty := IsInputKeyEmpty(paramMap, []string{X_AUTH_TOKEN})
	if nil != akskError && nil != tokenError {
		return fmt.Errorf("[access-key, secret-key] or [X-Auth-Token], you must input")
	}

	if "" == profile.AuthMode {
		paramMap[MODE] = getMode(isTokenEmpty)
	}
	return nil
}

func checkInputParam(paramMap map[string]string, operation string, profile *Profile) error {
	var inputParam []string
	if  SET == operation && "token" == paramMap[MODE] {
		inputParam = []string{X_AUTH_TOKEN}
	} else if "AKSK" == paramMap[MODE] {
		inputParam = []string{ACCESS_KEY, SECRET_KEY}
	} else {
        return noAssignModeCheck(paramMap, profile)
	}

	err, isEmpty := IsInputKeyEmpty(paramMap, inputParam)
	if isEmpty {
		return err
	}

	return nil
}

func IsInputKeyEmpty(paramMap map[string]string, key []string) (error, bool) {
	for index := 0; index < len(key); index++ {
		if IsKeyEmpty(paramMap, key[index]) {
			return fmt.Errorf(key[index] + " must input"), true
		}
	}

	return nil, false
}

func checkOldAksk(paramMap map[string]string, profile *Profile) error {
	if 0 != len(profile.AccessKeyId) {
		if profile.GetEncryptAccessKeyId() == paramMap[ACCESS_KEY] && profile.GetEncryptSecretAccessKey() == paramMap[SECRET_KEY] {
			return nil
		}

		var accessKey string
		var secretKey string
		fmt.Printf("Old Access Key: ")
		_, err := fmt.Scanln(&accessKey)
		if nil != err {
			return err
		}

		if profile.GetEncryptAccessKeyId() != accessKey {
			return fmt.Errorf("verify old access key failed")
		}

		fmt.Printf("Old Secret Key: ")
		_, err = fmt.Scanln(&secretKey)
		if nil != err {
			return err
		}
		if profile.GetEncryptSecretAccessKey() != secretKey {
			return fmt.Errorf("verify old secret key failed")
		}
	}

	return nil
}

func setValue(paramMap map[string]string, profile *Profile) error {
	if !IsAkskEmpty(paramMap[ACCESS_KEY], paramMap[SECRET_KEY]) {
		if err := checkOldAksk(paramMap, profile); nil != err {
			return err
		}
		profile.setEncryptAccessKeyId(paramMap[ACCESS_KEY])
		profile.setEncryptSecretAccessKey(paramMap[SECRET_KEY])
	}

	if NullString != paramMap[REGION] {
		profile.setRegion(paramMap[REGION])
	}

	if NullString != paramMap[MODE] {
		profile.setAuthMode(AuthMode(paramMap[MODE]))
	}

	if NullString != paramMap[X_AUTH_TOKEN] {
		profile.setEncryptToken(paramMap[X_AUTH_TOKEN])
	}

	if NullString != paramMap["expires_at"] {
		profile.setExpiredTime(paramMap["expires_at"])
	}

	if NullString != paramMap[OUTPUT] {
		profile.setOutputFormat(paramMap[OUTPUT])
	}

	if NullString != paramMap[PROJECT] {
		profile.setProject(paramMap[PROJECT])
	}

	if NullString != paramMap[STSTOKEN] {
		profile.setEncryptStsToken(paramMap[STSTOKEN])
	}

	return nil
}

func hasModifiedParam(paramMap map[string]string) bool {
	param := [] string {ACCESS_KEY, SECRET_KEY, PROJECT, REGION, OUTPUT, MODE, STSTOKEN, X_AUTH_TOKEN}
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
		return fmt.Errorf("no parameters need to be modified")
	}

	if ((NullString != paramMap[ACCESS_KEY]) && (NullString == paramMap[SECRET_KEY])) ||
		    ((NullString == paramMap[ACCESS_KEY]) && (NullString != paramMap[SECRET_KEY])) {
		util.LogError("access-key and secret-key must be set together")
		return fmt.Errorf("access-key and secret-key must be set together")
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
		//修改
		return setOldProfileValue(paramMap, profile)
	} else {
		//新建
		return setNewProfileValue(paramMap, profile, operation)
	}
}

func modifyConfiguration(paramMap map[string]string, operation string) error {
	configuration, err := LoadConfiguration()
	if nil != err {
		return err
	}

	if NullString == paramMap[PROFILE] {
		paramMap[PROFILE] = configuration.CurrentProfile
	}
	profile, isProfileExist := configuration.getProfile(paramMap[PROFILE])
	if !isProfileExist {
		profile.ProfileName = paramMap[PROFILE]
	}
	if err := setProfileValue(paramMap, &profile, isProfileExist, operation); nil != err {
		fmt.Println(err)
		OperationHelp(SET)
		return err
	}

	configuration.modifyProfile(profile)
	configuration.CurrentProfile = profile.ProfileName
	err = saveConfiguration(configuration)
	if nil != err {
		util.LogError(err.Error())
		fmt.Println(err)
		return err
	}

	return nil
}

/* set分为新建和修改 */
func Set(paramMap map[string]string) error {
	if nil == paramMap {
		fmt.Println("param is null")
		OperationHelp(SET)
		return fmt.Errorf("param is null")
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
		fmt.Print(CONFIGURATION_NOT_EXIT)
		return
	}

	if NullString == paramMap[PROFILE] {
		fmt.Print("profile must input")
		return
	}

	configuration.showProfile(paramMap[PROFILE], paramMap[OUTPUT])
}

func List(paramMap map[string]string) {
	configuration, err := getConfiguration()
	if nil != err {
		fmt.Print(CONFIGURATION_NOT_EXIT)
		return
	}

	configuration.listProfiles(paramMap[OUTPUT])
}

func Delete(paramMap map[string]string) {
	configuration, err := getConfiguration()
	if nil != err {
		fmt.Print(CONFIGURATION_NOT_EXIT)
		return
	}

	if NullString == paramMap[PROFILE] {
		fmt.Print("please input profile")
		return
	}

	/* 若该profile不存在，直接返回，并且输出提示信息，该profile不存在 */
	if -1 == configuration.getProfileIndex(paramMap[PROFILE]) {
        fmt.Printf("configuration profile %s not exist", paramMap[PROFILE])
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
			fmt.Print("delete configure failed ", err)
			return
		}
	}

	_ = util.RecordCommand(os.Args, "success")

	fmt.Print("delete configuration profile successfully")
}

func getConfigureParamUsage(param string) (usage string) {
	if PROFILE == param {
		usage = "profile name"
	} else if ACCESS_KEY == param {
		usage = "access key"
	} else if SECRET_KEY == param {
		usage = "secrete key"
	} else if PROJECT == param {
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
	fmt.Println(SpaceStr + "Init configuration and add a default profile")
}

func configureSetHelp() {
	fmt.Println(SpaceStr + "Modify profile items or add a new profile.")
	fmt.Println()

	fourSpace := SpaceStr + SpaceStr
	fmt.Println(PARAMS)
	param := configureSetParam
	for index := 0; index < len(param); index++ {
		fmt.Println(SpaceStr + ParamPrefix + param[index] + "\n" + fourSpace + "optional" + fourSpace + "string" + fourSpace + getConfigureParamUsage(param[index]))
	}
}

func configureListHelp() {
	fmt.Println(SpaceStr + "List")
	fmt.Println()

	fourSpace := SpaceStr + SpaceStr
	fmt.Println(PARAMS)
	param := configureListParam
	for index := 0; index < len(param); index++ {
		fmt.Println(SpaceStr + ParamPrefix + param[index] + "\n" + fourSpace + "optional" + fourSpace + "string" + fourSpace + getConfigureParamUsage(param[index]))
	}
}

func configureShowHelp() {
	fmt.Println(SpaceStr + "Show a profile specified.")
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
	fmt.Println(SpaceStr + "Delete a profile specified.")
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
	fmt.Println(OPERATION)
	fmt.Println(SpaceStr + operation)
	fmt.Println()
	fmt.Println(DESCRIPTION)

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
	fmt.Println("System Command:")
	fmt.Println(SpaceStr + "configure")
	fmt.Println()
	fmt.Println("Available Operations:")
	cmd := ConfigureCmd
	for i := 0; i < len(cmd); i++ {
		fmt.Println(SpaceStr + cmd[i])
	}
}
