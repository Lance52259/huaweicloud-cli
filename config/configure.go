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
)

type configuration struct {
	CryptKey       string    `json:"cryptKey,omitempty"` // 新版本已废弃，为了向下兼容保留
	Crypter        string    `json:"crypter,omitempty"`
	Nonce          string    `json:"nonce,omitempty"`
	LocalDea       util.Dea  `json:"localDea,omitempty"` // 本地存储数据的加解密算法，仅中国站支持配置国际算法or国密算法
	Language       string    `json:"language"`
	Offline        string    `json:"offline"`
	AgreePrivacy   string    `json:"agreePrivacy"`
	Warning        string    `json:"warning"`
	CurrentProfile string    `json:"current,omitempty"`
	Profiles       []Profile `json:"profiles,omitempty"`
}

var (
	formatWithOutParam   = "%s\n\n%s\n%s\n"
	FormatWithOperations = "%s\n%s\n\n%s\n%s\n\n%s\n"
	FormatWithParams     = "%s\n\n%s\n%s\n\n%s\n"
)

// 创建默认算法(国际算法)的Configuration对象
func CreateConfiguration() (*configuration, error) {
	return createConfigurationByDea(util.IntlDea)
}

// 根据指定算法创建Configuration对象
func createConfigurationByDea(localDea util.Dea) (*configuration, error) {
	cryptStr, nonceStr, err := util.CreateKeyAndNonceByDea(localDea)
	if err != nil {
		util.CLIDebug("Failed to generate key and nonce when creating configuration file.")
		return &configuration{}, err
	}
	return &configuration{
		LocalDea:     localDea,
		Crypter:      cryptStr,
		Nonce:        nonceStr,
		Language:     util.GetOsLang(),
		Offline:      GetOfflineByRegion(),
		AgreePrivacy: GetAgreePrivacyByEnv(),
		Warning:      util.TrueStr,
	}, nil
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
func (c *configuration) GetProfile(name string) (Profile, bool) {
	for _, pf := range c.Profiles {
		if pf.ProfileName == name {
			pf.config = c
			return pf, true
		}
	}
	skpValue := util.FalseStr
	if util.IsBetaEnvironment() {
		skpValue = util.TrueStr
	}
	return Profile{ProfileName: name, SkipSecureVerify: skpValue, config: c}, false
}

func (c *configuration) getProfileIndex(name string) (idx int) {
	for index, pf := range c.Profiles {
		if pf.ProfileName == name {
			idx = index
			return
		}
	}

	return IndexInitValue
}

func (c *configuration) modifyProfile(profile Profile) {
	profileIdx := c.getProfileIndex(profile.ProfileName)
	if profileIdx < 0 {
		c.Profiles = append(c.Profiles, profile)
		return
	}

	c.Profiles[profileIdx] = profile
}

func (c *configuration) deleteProfile(profileName string) {
	profileIdx := c.getProfileIndex(profileName)
	if profileIdx < 0 {
		return
	}

	c.Profiles = append(c.Profiles[:profileIdx], c.Profiles[profileIdx+1:]...)
}

func (c *configuration) isEmpty() bool {
	return len(c.Profiles) == 0
}

// 获取Crypter字段的密文信息
func getEncryptCryptKey(c *configuration, rootCryptKey []byte) (string, error) {
	cryptData, err := util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte(c.Crypter), rootCryptKey, []byte(c.Nonce))
	if err != nil {
		util.CliLogError("Failed to get encrypt config crypter. Cause: " + err.Error())
		return util.NullString, errors.New(util.GetMessage(util.MSG_CONFIG_UPDATE_RETRY_ERROR))
	}
	return base64Encode(cryptData), nil
}

// 获取Crypter字段的明文信息
func getDecryptCryptKey(c *configuration, rootCryptKey []byte) ([]byte, error) {
	data, err := base64Decode(c.Crypter)
	if err != nil {
		return nil, err
	}
	text, err := util.GetDeaEncryptor(c.LocalDea).Decrypt(data, rootCryptKey, []byte(c.Nonce))
	if err != nil {
		return nil, err
	}

	return text, nil
}

func NoConfigExistError(errMess string) bool {
	return errMess == util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)
}

func NoProfileExistError(errMess string) bool {
	return errMess == util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)
}

// 获取指定profile信息
func GetProfile(conf *Conf, name string) error {
	if conf.GetErr != nil {
		return conf.GetErr
	}
	if conf.Configuration == nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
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
	if conf.GetErr != nil {
		return conf.GetErr
	}
	if conf.Configuration == nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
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
	c, err := CreateConfiguration()
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_INIT_ERROR, err.Error())))
		return
	}
	skpValue := util.FalseStr
	if util.IsBetaEnvironment() {
		skpValue = util.TrueStr
	}

	profile := Profile{config: c, AuthMode: meta.AkSk, ProfileName: DefaultProfile, SkipSecureVerify: skpValue}
	if err := setProfileValue(paramMap, &profile); err != nil {
		util.Errorln(err)
		return
	}

	c.modifyProfile(profile)
	c.setCurrentProfile(DefaultProfile)
	if err = saveConfiguration(c); err != nil {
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
func GetConfiguration() (*configuration, error) {
	c := &configuration{}
	err := readConfigureFile(meta.ConfigPath, c)
	if err != nil {
		return c, util.UseTagError(err)
	}
	saveFlag := c.assignDefaultValue()
	_, err = os.Stat(meta.CipherFilePath)

	// 给盐值赋值安全随机数
	nonceStr := c.Nonce
	if nonceStr == util.NullString {
		c.Nonce = util.Nonce
		saveFlag = true
	}

	// 如果字段CryptKey长度为GcmNonceLen，并且不存在密钥组件，则证明配置文件为升级前旧版本，需要使用根密钥对CryptKey字段进行加密,重新保存配置文件
	if len(c.CryptKey) == util.GCMNonceLen && os.IsNotExist(err) {
		err = c.upgradeOldConf()
		return c, err
	}
	var ck CipherKey
	err = getCipherKeyRoots(meta.CipherFilePath, &ck)
	if err != nil {
		return c, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, err.Error()))
	}

	rootCryptKey := util.CreateCryptKey(c.LocalDea, ck.roots, c.Nonce)
	cryptKey, err := getDecryptCryptKey(c, []byte(rootCryptKey))
	if err != nil {
		return c, util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_PARSE_ERROR, util.CliShortName)))
	}
	// 给configuration的Crypter字段赋值明文
	c.Crypter = string(cryptKey)
	if saveFlag {
		if err = saveConfiguration(c); err != nil {
			return c, err
		}
		// AgreePrivacy字段置为true后，将timeRecord.json文件中的PromptNetwork字段重置
		resetPromptNetwork()
	}
	util.ClearByteMemory(cryptKey)
	return c, nil
}

// 用户本地配置文件中没有AgreePrivacy字段时,根据TimeRecord.json文件中的是否同意隐私声明给AgreePrivacy字段赋值
func GetAgreePrivacyByTimeRecord() string {
	if hasAgreePrivacy() {
		return util.TrueStr
	}
	return GetAgreePrivacyByEnv()
}

func (c *configuration) assignDefaultValue() bool {
	var saveFlag bool
	if c.LocalDea == util.UnknownDea {
		c.setLocalDea(util.IntlDea)
		if util.IsElemInSlice(util.Station, util.SupportGMStation) {
			saveFlag = true
		}
	}
	if c.Offline == util.NullString {
		c.setOffline(GetOfflineByRegion())
		saveFlag = true
	}
	if c.AgreePrivacy == util.NullString {
		c.setAgreePrivacy(GetAgreePrivacyByTimeRecord())
		saveFlag = true
	}
	if c.Warning == util.NullString {
		c.setWarning(util.TrueStr)
		saveFlag = true
	}
	if c.Language == util.NullString {
		c.setLanguage(util.GetOsLang())
		saveFlag = true
	}
	for i, v := range c.Profiles {
		if v.ConnectTimeout == 0 {
			c.Profiles[i].ConnectTimeout = DefaultConnectTimeout
			saveFlag = true
		}
		if v.ReadTimeout == 0 {
			c.Profiles[i].ReadTimeout = DefaultReadTimeout
			saveFlag = true
		}
		if v.SkipSecureVerify == util.NullString {
			if util.IsBetaEnvironment() {
				c.Profiles[i].SkipSecureVerify = util.TrueStr
			} else {
				c.Profiles[i].SkipSecureVerify = util.FalseStr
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
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_COMMAND_CAN_NOT_EXECUTE_IN_INTERACTIVE_MODE_ERROR)))
		return
	}
	var err error
	var allCleared bool
	if util.IsPathExist(meta.CipherFilePath, meta.ConfigPath, meta.RootFolderPath) {
		if !util.IsMutual && !isNeedInit() {
			return
		}
		allCleared, err = removeAllConfigFiles()
		if err != nil {
			util.Errorln(err)
			return
		}
		if !allCleared {
			util.Infoln(util.GetMessage(util.MSG_CONFIG_CLEAR_FINISH_RETRY_TIP))
			return
		}
		if util.IsMutual {
			util.IsMutual = false
		}
	}
	util.Infoln(util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_TIP, util.GetSupportUrl(util.AuthSupport)))
	util.CliLogInfo(util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_TIP, util.GetSupportUrl(util.AuthSupport)))
	paramMap := make(meta.InputParams, len(configureInitParams))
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
		util.InteractWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE_CLOUDSHELL))
	} else {
		util.InteractWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_INITIALIZE))
	}
	flag, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER)))
		return false
	}
	if !flag {
		util.Infoln(util.GetMessage(util.MSG_CANCELED_INITIALIZE))
		return false
	}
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
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, akName+util.Comma+skName+util.Comma+stName))
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, akName+util.Comma+skName))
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
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile))
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName))
	}
	return nil
}

// 查看配置项
func ShowConfigure(conf *Conf, paramMap meta.InputParams, write io.Writer) {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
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
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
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
		if !util.IsElemInSlice(util.Station, util.SupportGMStation) {
			conf.Configuration.LocalDea = util.UnknownDea
		}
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
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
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
		util.InteractWithOutLineWrap(util.GetMessage(util.MSG_DELETE_DEFAULT_PROFILE_IN_CLOUDSHELL_TIP))
		flag, err := util.ReadUserConfirm()
		if err != nil {
			util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER)))
			return
		}
		if !flag {
			util.Infoln(util.GetMessage(util.MSG_CANCELED_DELETE_DEFAULT_PROFILE))
			util.CliLogInfo(util.GetMessage(util.MSG_CANCELED_DELETE_DEFAULT_PROFILE))
			return
		}
	}
	util.IsMutual = false
	deleteProfile(conf.Configuration, profileName.Value)
}

func deleteProfile(c *configuration, profileName string) {
	c.deleteProfile(profileName)
	// 修改CurrentProfile的值
	if c.isEmpty() {
		c.setCurrentProfile(util.NullString)
	} else if profileName == c.CurrentProfile {
		// 将第一个profile设为当前的
		c.setCurrentProfile(c.Profiles[0].ProfileName)
	}

	err := saveConfiguration(c)
	if err != nil {
		util.Errorln(err)
		return
	}

	if c.isEmpty() {
		util.Infoln(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS, profileName))
		util.CliLogInfo(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS, profileName))
	} else {
		util.Infoln(util.GetMessageWithTwoParam(util.MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, profileName, c.CurrentProfile))
		util.CliLogInfo(util.GetMessageWithTwoParam(util.MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, profileName, c.CurrentProfile))
	}
}

// 删除所有配置项及其custom参数
func ClearAllConfigure() {
	if !util.IsPathExist(meta.CipherFilePath, meta.ConfigPath, meta.RootFolderPath) {
		util.Infoln(util.GetMessage(util.MSG_NO_CONFIGURE_TO_CLEAR_TIP))
		return
	}
	util.InteractWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_CLEAR_CONFIGURE))
	deleteAll, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER)))
		return
	}
	if !deleteAll {
		util.Infoln(util.GetMessage(util.MSG_CANCELED_CLEAR_CONFIGURE))
		return
	}
	allCleared, err := removeAllConfigFiles()
	if err != nil {
		util.Errorln(err)
		return
	}
	if allCleared {
		util.Infoln(util.GetMessage(util.MSG_CONFIGURE_DELETE_SUCCESS))
		util.CliLogInfo(util.GetMessage(util.MSG_CONFIGURE_DELETE_SUCCESS))
		return
	}
	util.Infoln(util.GetMessage(util.MSG_CONFIG_CLEAR_FINISH_TIP))
	util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_CLEAR_FINISH_TIP))
}

// 删除已有配置信息，失败时报错
func removeAllConfigFiles() (bool, error) {
	var err error
	allCleared := true
	for _, path := range []string{meta.ConfigPath, meta.CipherFilePath, meta.RootFolderPath} {
		if path == meta.ConfigPath {
			writeContentToFile(fixedContentWriter{content: "0"}, path)
			writeContentToFile(fixedContentWriter{content: "1"}, path)
			writeContentToFile(randomContentWriter{}, path)
		}
		if err = os.RemoveAll(path); err != nil {
			allCleared = false
			if path == meta.ConfigPath {
				return allCleared, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CLEAR_ERROR, handleClearConfigureError(err, path)))
			}
			util.Errorln(handleClearConfigureError(err, path))
		}
	}
	return allCleared, nil
}

// 处理删除配置文件的错误
func handleClearConfigureError(err error, path string) string {
	if os.IsPermission(err) {
		if path == meta.RootFolderPath {
			return util.GetMessageWithTwoParam(util.MSG_DELETE_FOLDER_IN_ROOT_PATH_ERROR, meta.RootFolderPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
		} else if path == meta.ConfigPath {
			return util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, meta.ConfigPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
		}
		return util.GetMessageWithTwoParam(util.MSG_DELETE_FILE_ERROR, meta.CipherFilePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
	}
	return err.Error()
}

// 读取文件，根据文件类型封装
func readConfigureFile(filePath string, c *configuration) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return errors.New(handleStatConfigureError(err, filePath))
	}
	if info.Size() > util.MaxMetadataFileSize {
		return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, util.GetMessage(util.MSG_FILE_OVERSIZE_ERROR))))
	}
	configBytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, util.HandleOpenOrReadAfterOsStatErr(err))))
	}
	if err = json.Unmarshal(configBytes, c); err != nil {
		return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, err.Error())))
	}
	return nil
}

// 处理读取配置文件时调用os.Stat方法的错误
func handleStatConfigureError(err error, filePath string) string {
	if os.IsPermission(err) {
		return util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, filePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)))
	} else if os.IsNotExist(err) {
		return util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)
	}
	return util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, err.Error())
}

// 跟用户确认是否跳过SSL/TLS校验
func AskSkpSecureVerify(isConfig bool) (bool, error) {
	if isConfig {
		util.InteractWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_CONFIG_SKIP_SECURE_VERIFY))
	} else {
		// 上报用户请求时，已屏蔽warning信息。但此处交互信息不应屏蔽
		util.InteractWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_SKIP_SECURE_VERIFY))
	}
	skpValue, err := util.ReadUserConfirm()
	if err != nil {
		return skpValue, errors.New(util.GetMessage(util.MSG_INVALID_PARAMETER))
	}
	if !skpValue {
		util.Infoln(util.GetMessage(util.MSG_CANCELED_SKIP_SECURE_VERIFY))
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
		return []byte(util.NullString), errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))
	}
	return output, nil
}

// 配置文件读取失败时，使用默认值赋值全局环境变量
func (c *configuration) SetGlobalVarsByConfigure(configureFlag bool) error {
	// 若configure的属性值取值错误且当前执行configure命令（如：修改或删除原配置文件）时，暂不报错，执行configure命令时处理
	err := c.checkAndSetLang(configureFlag)
	if err != nil {
		return err
	}
	if err = c.checkAndSetMetadataMode(configureFlag); err != nil {
		return err
	}
	if err = c.checkAndSetWarnMode(configureFlag); err != nil {
		return err
	}
	return c.checkAgreePrivacy(configureFlag)
}

func (c *configuration) checkAndSetLang(configureFlag bool) error {
	if util.IsElemInSlice(c.Language, util.LangList) {
		util.SetMessageByLang(c.Language)
	} else if !configureFlag {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "language", util.BracketJoined(util.LangList), util.CliShortName, LangWithCli))
	}
	util.SetLanguageVars(util.MsgLang)
	return nil
}

func (c *configuration) checkAndSetMetadataMode(configureFlag bool) error {
	if util.IsElemInSlice(c.Offline, BoolValueList) {
		meta.SetMetadataPath(c.Offline)
		return nil
	}
	if !configureFlag {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "offline", util.BracketJoined(BoolValueList), util.CliShortName, Offline))
	}
	meta.SetMetadataPath(GetOfflineByRegion())
	return nil
}

func (c *configuration) checkAndSetWarnMode(configureFlag bool) error {
	if util.IsElemInSlice(c.Warning, BoolValueList) {
		util.SetWarnMode(c.Warning)
		return nil
	}
	if !configureFlag {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "warning", util.BracketJoined(BoolValueList), util.CliShortName, Warning))
	}
	util.SetWarnMode(util.TrueStr)
	return nil
}

func (c *configuration) checkAgreePrivacy(configureFlag bool) error {
	if configureFlag || util.IsElemInSlice(c.AgreePrivacy, BoolValueList) {
		return nil
	}
	return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "agreePrivacy", util.BracketJoined(BoolValueList), util.CliShortName, AgreePrivacyStatement))
}

// 修改配置文件中的公共配置
func (c *configuration) modifyCommonConfig(paramMap meta.InputParams) error {
	if err := c.setDeaByInputParam(paramMap); err != nil {
		return err
	}
	c.setLangByInputParam(paramMap)
	c.setOfflineByInputParam(paramMap)
	c.setAgreeByInputParam(paramMap)
	c.setWarningByInputParam(paramMap)
	return nil
}
