// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package config

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"os"
	"strings"
	"time"
)

type Configuration struct {
	CryptKey       string    `json:"cryptKey,omitempty"` // 新版本已废弃，为了向下兼容保留
	Crypter        string    `json:"crypter,omitempty"`
	Nonce          string    `json:"nonce,omitempty"`
	Language       string    `json:"language"`
	Offline        string    `json:"offline"`
	AgreePrivacy   string    `json:"agreePrivacy"`
	CurrentProfile string    `json:"current,omitempty"`
	Profiles       []Profile `json:"profiles,omitempty"`
}

var (
	formatWithOutParam   = "%s\n\n%s\n%s\n"
	FormatWithOperations = "%s\n%s\n\n%s\n%s\n\n%s\n"
	FormatWithParams     = "%s\n\n%s\n%s\n\n%s\n"
)

// 创建Configuration对象
func CreateConfiguration() (*Configuration, error) {
	cryptStr, err := util.GenerateRandomData(util.WorkCrypterLen)
	if err != nil {
		util.CLIDebug("Failed to generate key when creating configuration file.")
		return &Configuration{}, err
	}

	nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
	if err != nil {
		util.CLIDebug("Failed to generate nonce when creating configuration file.")
		return &Configuration{}, err
	}

	return &Configuration{
		Crypter:      cryptStr,
		Nonce:        nonceStr,
		Language:     GetLangByZone(),
		Offline:      GetOfflineByRegion(),
		AgreePrivacy: GetAgreePrivacyByEnv(),
	}, nil
}

// 根据时区设置默认Lang
func GetLangByZone() string {
	localTime := time.Now().Local().String()
	if strings.HasSuffix(localTime, "+0800 CST") {
		util.SetMessageDict(util.LangCn)
		return util.LangCn
	}
	util.SetMessageDict(util.LangEn)
	return util.LangEn
}

// 根据当前站点设置默认MetaMode:站点在海外且非CloudShell && HcloudTookit,默认离线模式
func GetOfflineByRegion() string {
	// CloudShell && HcloudTookit设置为在线模式
	if util.CheckCloudShell() || util.CheckHcloudToolkit() {
		return util.FalseStr
	}
	// 国际站、欧洲站、G42（阿联酋）、马电环境设置为离线模式
	if util.IsElemInSlice(util.Station, util.DefaultOfflineStation) {
		return util.TrueStr
	}
	return util.FalseStr
}

// 根据当前环境设置是否需要用户同意隐私声明:非CloudShell && HcloudTookit需要用户同意隐私声明
func GetAgreePrivacyByEnv() string {
	// CloudShell && HcloudTookit环境默认同意
	if util.CheckCloudShell() || util.CheckHcloudToolkit() {
		return util.TrueStr
	}
	return util.FalseStr
}

// 获取指定的Profile
func (conf *Configuration) GetProfile(name string) (Profile, bool) {
	for _, pf := range conf.Profiles {
		if pf.ProfileName == name {
			pf.config = conf
			return pf, true
		}
	}
	skpValue := util.FalseStr
	if util.IsBetaEnvironment() {
		skpValue = util.TrueStr
	}
	return Profile{ProfileName: name, SkipSecureVerify: skpValue, config: conf}, false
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

// 获取Crypter字段的密文信息
func getEncryptCryptKey(workCryptKey, rootCryptKey, nonceStr []byte) (string, error) {
	cryptData, err := util.AesEncrypt(workCryptKey, rootCryptKey, nonceStr, util.GCM)
	if err != nil {
		return util.NullString, errors.New(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR, util.CliShortName))
	}
	return base64Encode(cryptData), nil
}

// 获取Crypter字段的明文信息
func getDecryptCryptKey(configuration *Configuration, rootCryptKey []byte) ([]byte, error) {
	data, err := base64Decode(configuration.Crypter)
	if err != nil {
		return nil, err
	}
	text, err := util.AesDecrypt(data, rootCryptKey, []byte(configuration.Nonce), util.GCM)
	if err != nil {
		return nil, err
	}

	return text, nil
}

func NoConfigExistError(errMess string) bool {
	return errMess == util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)
}

func NoProfileExistError(errMess string) bool {
	return errMess == util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)
}

// 获取指定profile信息
func GetProfile(conf *Conf, name string) error {
	if conf.ConfigureErr != nil {
		return conf.ConfigureErr
	}
	if conf.Configuration == nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	}
	if name == util.NullString {
		name = conf.Configuration.CurrentProfile
	}
	profile, ok := conf.Configuration.GetProfile(name)
	if !ok {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, name))
	}
	conf.CustomProfile = &profile
	return nil
}

// 加载当前的profile信息
func LoadCurrentProfile(conf *Conf) error {
	if conf.ConfigureErr != nil {
		return conf.ConfigureErr
	}
	if conf.Configuration == nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	}
	if len(conf.Configuration.Profiles) == 0 {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName))
	}

	profile, ok := conf.Configuration.GetProfile(conf.Configuration.CurrentProfile)
	if !ok {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, conf.Configuration.CurrentProfile, util.CliShortName))
	}
	conf.CustomProfile = &profile
	return nil
}

// 将初始化信息缓存至本地并给出操作提示
func NormalInit(paramMap meta.InputParams) {
	configuration, err := CreateConfiguration()
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_INIT_ERROR, err.Error())))
		return
	}
	skpValue := util.FalseStr
	if util.IsBetaEnvironment() {
		skpValue = util.TrueStr
	}

	profile := Profile{config: configuration, AuthMode: meta.AkSk, ProfileName: DefaultProfile, SkipSecureVerify: skpValue}
	if err := setProfileValue(paramMap, &profile); err != nil {
		util.Errorln(err)
		return
	}

	configuration.modifyProfile(profile)
	configuration.setCurrentProfile(DefaultProfile)
	if err = saveConfiguration(configuration); err != nil {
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

// 从根路径获取config文件内容
func GetConfiguration() (*Configuration, error) {
	configuration := &Configuration{}
	err := readConfigureFile(meta.ConfigPath, configuration)
	if err != nil {
		return configuration, util.UseTagError(err)
	}
	saveFlag := assignDefaultValue(configuration)
	_, err = os.Stat(meta.RootsFilePath)

	// 给盐值赋值安全随机数
	nonceStr := configuration.Nonce
	if nonceStr == util.NullString {
		configuration.Nonce = util.Nonce
		saveFlag = true
	}

	// 如果字段CryptKey长度为WorkCrypterLen，并且不存在密钥组件，则证明配置文件为升级前旧版本，需要使用根密钥对CryptKey字段进行加密,重新保存配置文件
	if len(configuration.CryptKey) == util.WorkCrypterLen && os.IsNotExist(err) {
		err = upgradeOldConf(configuration)
		return configuration, err
	}

	ck, err := getCipherKey()
	if err != nil {
		return configuration, err
	}

	rootCryptKey := util.CreateCryptKey(ck.roots, configuration.Nonce)
	cryptKey, err := getDecryptCryptKey(configuration, []byte(rootCryptKey))
	if err != nil {
		return configuration, util.CliTagError(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_CONTENT_PARSE_FAILED_ERROR, util.CliShortName))
	}
	// 给configuration的CryptKey字段赋值明文
	configuration.Crypter = string(cryptKey)
	if saveFlag {
		if err = saveConfiguration(configuration); err != nil {
			return configuration, err
		}
	}
	util.ClearByteMemory(cryptKey)
	return configuration, nil
}

// 用户本地配置文件中没有AgreePrivacy字段时,根据TimeRecord.json文件中的是否同意隐私声明给AgreePrivacy字段赋值
func GetAgreePrivacyByTimeRecord() string {
	if hasAgreePrivacy() {
		return util.TrueStr
	}
	return GetAgreePrivacyByEnv()
}

func assignDefaultValue(configuration *Configuration) bool {
	var saveFlag bool
	if configuration.Offline == util.NullString {
		configuration.Offline = GetOfflineByRegion()
		saveFlag = true
	}
	if configuration.AgreePrivacy == util.NullString {
		configuration.SetAgreePrivacy(GetAgreePrivacyByTimeRecord())
		saveFlag = true
	}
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
			if util.IsBetaEnvironment() {
				configuration.Profiles[i].SkipSecureVerify = util.TrueStr
			} else {
				configuration.Profiles[i].SkipSecureVerify = util.FalseStr
			}
			saveFlag = true
		}
	}
	return saveFlag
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

// 交互式初始化配置
func InitConfigure() {
	if util.InteractiveMode {
		util.Warnln(util.GetMessage(util.MSG_INTER_COMMAND_CAN_NOT_EXECUTE_IN_INTER_MODE_ERROR))
		return
	}
	if util.IsPathExist(meta.RootsFilePath, meta.ConfigPath, meta.RootKeyPath) {
		if !util.IsMutual {
			if !isNeedInit() {
				return
			}
		} else {
			removeConfigFiles()
			util.IsMutual = false
		}
	}
	util.Warnln(util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_TIP, util.GetSupportUrl(util.AuthSupport)))
	util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_TIP, util.GetSupportUrl(util.AuthSupport)))
	paramMap := make(meta.InputParams, len(configureInitParams))
	var err error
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
	NormalInit(paramMap)
}

func isNeedInit() bool {
	if util.CheckCloudShell() {
		util.WarnWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE_CLOUDSHELL))
	} else {
		util.WarnWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE))
	}
	flag, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER)))
		return false
	}
	if !flag {
		util.Warnln(util.GetMessage(util.MSG_CANCELED_INITIALIZE))
		return false
	}
	removeConfigFiles()
	return true
}

// 已知存在AKSK相关参数的情况下,检查与AKSK模式相关的参数是否输入完整
func AllParamForAkSkExist(paramMap meta.InputParams) error {
	akName, _ := GetReservedParamValue(paramMap, AccessKey)
	skName, _ := GetReservedParamValue(paramMap, SecretKey)
	if akName == util.NullString || skName == util.NullString {
		if akName == util.NullString {
			akName = AccessKeyWithCli
		}
		if skName == util.NullString {
			skName = SecretKeyWithCli
		}
		if stName, _ := GetReservedParamValue(paramMap, SecurityToken); stName != util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, akName+util.Comma+skName+util.Comma+stName))
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, akName+util.Comma+skName))
	}
	return nil
}

// 已知存在委托相关参数的情况下,检查与委托模式相关的参数是否输入完整
func AllParamForAgExist(paramMap meta.InputParams) error {
	agDomainIdKey, _ := GetReservedParamValue(paramMap, AgDomainId)
	agDomainNameKey, _ := GetReservedParamValue(paramMap, AgDomainName)
	agNameKey, _ := GetReservedParamValue(paramMap, AgName)
	if (agDomainIdKey == util.NullString && agDomainNameKey == util.NullString) || agNameKey == util.NullString {
		if sourceProfileName, _ := GetReservedParamValue(paramMap, SourceProfile); sourceProfileName != util.NullString {
			return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile))
		}
		return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName))
	}
	return nil
}

// 查看配置项
func ShowConfigure(conf *Conf, paramMap meta.InputParams, write io.Writer) {
	if conf.ConfigureErr != nil {
		util.Errorln(conf.ConfigureErr)
		return
	}
	var getCurrentProfile bool
	profileKey, profileName := GetReservedParamValue(paramMap, ProfileField)
	if profileKey == util.NullString {
		getCurrentProfile = true
		profileName.Value = conf.Configuration.CurrentProfile
	}
	profile, ok := conf.Configuration.GetProfile(profileName.Value)
	if !ok {
		if getCurrentProfile {
			util.Errorln(util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, profileName.Value, util.CliShortName)))
		} else {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))
		}
		return
	}
	var err error
	_, customFlagValue := GetReservedParamValue(paramMap, CustomFlag)
	if customFlagValue.Value == util.TrueStr {
		err = processSensitiveCustomValue(&profile)
	} else {
		profile.CustomParam = nil
		err = processSensitiveValue(&profile)
	}
	if err != nil {
		util.Errorln(util.CliTagError(err))
		return
	}
	var jsonStr []byte
	if customFlagValue.Value == util.TrueStr {
		jsonStr, err = getJsonByte(profile.CustomParam)
	} else {
		jsonStr, err = getJsonByte(profile)
	}
	if err != nil {
		util.CLIDebug("Failed to marshal profile. Cause: " + err.Error())
		util.Errorln(util.CliTagError(err))
		return
	}
	configCmdOutput(paramMap, write, string(jsonStr))
}

func processSensitiveValue(profile *Profile) error {
	if profile.AccessKeyId != util.NullString {
		ak, err := profile.GetEncryptAccessKeyId()
		if err != nil {
			return err
		}
		profile.AccessKeyId = util.AnonymizePartial(ak)
		util.ClearByteMemory(ak)
	}
	if profile.SecretAccessKey != util.NullString {
		profile.SecretAccessKey = util.AnonymizeAll()
	}
	if profile.XAuthToken != util.NullString {
		profile.XAuthToken = util.AnonymizeAll()
	}
	if profile.SecurityToken != util.NullString {
		profile.SecurityToken = util.AnonymizeAll()
	}
	return nil
}

func getJsonByte(config interface{}) ([]byte, error) {
	jsonByte, err := util.ToEscapeByte(config) // 转换成JSON返回的是byte[]
	if err != nil {
		util.CLIDebug("Failed to marshal profile. Cause: " + err.Error())
		return nil, err
	}
	return jsonByte, nil
}

// 配置项列表查询
func ListConfigure(conf *Conf, paramMap meta.InputParams, write io.Writer) {
	if conf.ConfigureErr != nil {
		util.Errorln(conf.ConfigureErr)
		return
	}
	profiles := conf.Configuration.Profiles
	var customsConfig CustomsConfig
	var err error
	_, customFlagValue := GetReservedParamValue(paramMap, CustomFlag)
	if customFlagValue.Value == util.TrueStr {
		customsConfig = CustomsConfig{CurrentProfile: conf.Configuration.CurrentProfile, CustomList: []CustomList{}}
		for i := range profiles {
			profiles[i].config = conf.Configuration
			err = processSensitiveCustomValue(&profiles[i])
			if err != nil {
				util.Errorln(util.CliTagError(err))
				return
			}
			customsConfig.CustomList = append(customsConfig.CustomList, CustomList{ProfileName: profiles[i].ProfileName,
				Customs: profiles[i].CustomParam})
		}
	} else {
		for i := range profiles {
			profiles[i].config = conf.Configuration
			profiles[i].CustomParam = nil
			err = processSensitiveValue(&profiles[i])
			if err != nil {
				util.Errorln(util.CliTagError(err))
				return
			}
		}
	}
	var jsonStr []byte
	if customFlagValue.Value == util.TrueStr {
		jsonStr, err = getJsonByte(customsConfig)
	} else {
		conf.Configuration.Crypter = util.NullString
		conf.Configuration.Nonce = util.NullString
		jsonStr, err = getJsonByte(conf.Configuration)
	}
	if err != nil {
		util.CLIDebug("Failed to marshal the configuration: " + err.Error())
		util.Errorln(util.CliTagError(err))
	}
	configCmdOutput(paramMap, write, string(jsonStr))
}

// 删除指定配置项或其custom参数
func DeleteConfigure(conf *Conf, paramMap meta.InputParams) {
	if conf.ConfigureErr != nil {
		util.Errorln(conf.ConfigureErr)
		return
	}
	profileKey, profileName := GetReservedParamValue(paramMap, ProfileField)
	if profileKey == util.NullString {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, ProfileFieldWithCli)))
		return
	}
	// 若该profile不存在，直接返回，并且输出提示信息，该profile不存在
	if conf.Configuration.getProfileIndex(profileName.Value) == IndexInitValue {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))
		return
	}
	_, customFlag := GetReservedParamValue(paramMap, CustomFlag)
	customParamKey, customParamValue := GetReservedParamValue(paramMap, CustomKey)
	if customFlag.Value == util.TrueStr || customParamKey != util.NullString {
		deleteProfileCustomParam(conf.Configuration, profileName.Value, customParamValue.Value)
		return
	}
	// CloudShell场景下删除'default'配置项时进行确认
	if !util.IsMutual && profileName.Value == DefaultProfile && util.CheckCloudShell() {
		util.WarnWithOutLineWrap(util.GetMessage(util.MSG_DELETE_DEFAULT_PROFILE_IN_CLOUDSHELL_TIP))
		flag, err := util.ReadUserConfirm()
		if err != nil {
			util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER)))
			return
		}
		if !flag {
			util.Warnln(util.GetMessage(util.MSG_CANCELED_DELETE_DEFAULT_PROFILE))
			util.CliLogWarning(util.GetMessage(util.MSG_CANCELED_DELETE_DEFAULT_PROFILE))
			return
		}
	}
	util.IsMutual = false
	deleteProfile(conf.Configuration, profileName.Value)
}

func deleteProfile(config *Configuration, profileName string) {
	config.deleteProfile(profileName)
	// 修改CurrentProfile的值
	if config.isEmpty() {
		config.setCurrentProfile(util.NullString)
	} else if profileName == config.CurrentProfile {
		// 将第一个profile设为当前的
		config.setCurrentProfile(config.Profiles[0].ProfileName)
	}

	err := saveConfiguration(config)
	if err != nil {
		util.Errorln(err)
		return
	}

	if config.isEmpty() {
		util.Infoln(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS, profileName))
		util.CliLogInfo(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS, profileName))
	} else {
		util.Infoln(util.GetMessageWithTwoParam(util.MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, profileName, config.CurrentProfile))
		util.CliLogInfo(util.GetMessageWithTwoParam(util.MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, profileName, config.CurrentProfile))
	}
}

// 删除所有配置项及其custom参数
func ClearAllConfigure() {
	var needRemovePath []string
	var notExistPathNum int
	for _, path := range []string{meta.RootsFilePath, meta.ConfigPath, meta.RootKeyPath} {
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
	deleteAll, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER)))
		return
	}
	if !deleteAll {
		util.Warnln(util.GetMessage(util.MSG_CANCELED_DELETE_ALL_PROFILES))
		return
	}
	for _, path := range needRemovePath {
		if path == meta.ConfigPath {
			writeContentToFile(fixedContentWriter{content: "0"}, path)
			writeContentToFile(fixedContentWriter{content: "1"}, path)
			writeContentToFile(randomContentWriter{}, path)
		}
		err = os.RemoveAll(path)
		if err == nil {
			continue
		}
		if os.IsPermission(err) {
			clearConfigureError(path)
		} else {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIGURE_CLEAR_FAILED_ERROR, err.Error())))
		}
		return
	}
	util.Infoln(util.GetMessage(util.MSG_CONFIGURE_DELETE_SUCCESS))
	util.CliLogInfo(util.GetMessage(util.MSG_CONFIGURE_DELETE_SUCCESS))
}

func clearConfigureError(path string) {
	if path == meta.RootKeyPath {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIGURE_CLEAR_ROOT_DIR_FAILED_BY_PERMISSION_ERROR, path)))
	} else if path == meta.ConfigPath {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIGURE_CLEAR_CONFIG_FAILED_BY_PERMISSION_ERROR, path)))
	} else {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIGURE_CLEAR_CIPHER_FAILED_BY_PERMISSION_ERROR, meta.RootPath)))
	}
}

// 读取文件，根据文件类型封装
func readConfigureFile(filePath string, configuration *Configuration) error {
	info, err := os.Stat(filePath)
	if err != nil {
		if os.IsPermission(err) {
			return errors.New(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR, filePath))
		} else if os.IsNotExist(err) {
			return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
		}
		return errors.New(util.GetMessageWithTwoParam(util.MSG_READ_CONFIG_CONFIGURATION_ERROR, err.Error(), filePath))
	}
	if info.Size() > util.MaxMetadataFileSize {
		return errors.New(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_OVERSIZE_ERROR, filePath))
	}
	configBytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		if os.IsPermission(err) {
			return errors.New(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_PERMISSION_ERROR, filePath))
		}
		return errors.New(util.GetMessageWithTwoParam(util.MSG_READ_CONFIG_CONFIGURATION_ERROR, err.Error(), filePath))
	}
	if err = json.Unmarshal(configBytes, configuration); err != nil {
		return errors.New(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_FORMAT_ERROR, filePath))
	}
	return nil
}

// 跟用户确认是否跳过SSL/TLS校验
func AskSkpSecureVerify(isConfig bool) (bool, error) {
	if isConfig {
		util.WarnWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_CONFIG_SKIP_SECURE_VERIFY))
	} else {
		// 上报用户请求时，已屏蔽warning信息。但此处交互信息不应屏蔽
		util.Warn.Print(util.GetMessage(util.MSG_ASK_SURE_SKIP_SECURE_VERIFY))
	}
	skpValue, err := util.ReadUserConfirm()
	if err != nil {
		return skpValue, errors.New(util.GetMessage(util.MSG_INVALID_PARAMETER))
	}
	if !skpValue {
		util.Warnln(util.GetMessage(util.MSG_CANCELED_SKIP_SECURE_VERIFY))
	}
	return skpValue, nil
}

// 进行base64编码
func base64Encode(input []byte) string {
	return base64.StdEncoding.EncodeToString(input)
}

// 进行base64解码
func base64Decode(input string) ([]byte, error) {
	output, err := base64.StdEncoding.DecodeString(input)
	if err != nil {
		return []byte(util.NullString), errors.New(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))
	}
	return output, nil
}
