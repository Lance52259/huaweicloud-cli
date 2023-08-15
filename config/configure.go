// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package config

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io/ioutil"
	"os"
	"strconv"
	"time"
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

func (c *configuration) getProfileIndex(name string) int {
	for index, pf := range c.Profiles {
		if pf.ProfileName == name {
			return index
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

// 获取CryptKey字段的密文信息
func (c *configuration) getEncryptCryptKey(rootCryptKey []byte) (string, error) {
	cryptData, err := util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte(c.Crypter), rootCryptKey, []byte(c.Nonce))
	if err != nil {
		util.CliLogError("Failed to get encrypt config crypter. Cause: " + err.Error())
		return util.NullString, errors.New(util.GetMessage(util.MSG_CONFIG_UPDATE_RETRY_ERROR))
	}
	return base64Encode(cryptData), nil
}

// 获取CryptKey字段的明文信息
func (c *configuration) getDecryptCryptKey(rootCryptKey []byte) ([]byte, error) {
	data, err := base64Decode(c.Crypter)
	if err != nil {
		return nil, err
	}
	return util.GetDeaEncryptor(c.LocalDea).Decrypt(data, rootCryptKey, []byte(c.Nonce))
}

func NoConfigExistError(errMess string) bool {
	return errMess == util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)
}

func NoProfileExistError(errMess string) bool {
	return errMess == util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)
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
	cryptKey, err := c.getDecryptCryptKey([]byte(rootCryptKey))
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

	profile.ExpiresAt = util.NullString
	if profile.SsoAuth == nil {
		return nil
	}
	profile.SsoAuth.ClientIdAndSecret = nil
	if profile.SsoAuth.AccessTokenResult != nil {
		if profile.SsoAuth.AccessTokenResult.AccessToken != util.NullString {
			profile.SsoAuth.AccessTokenResult.AccessToken = util.AnonymizeAll()
		}
		if profile.SsoAuth.AccessTokenResult.ExpireAt != util.NullString {
			eaInt, err := strconv.ParseInt(profile.SsoAuth.AccessTokenResult.ExpireAt, 10, 64)
			if err != nil {
				return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
					util.GetMessageWithTwoParam(util.MSG_ACCESS_TOKEN_EXPIRES_AT_WRONG_ERROR, util.CliShortName, profile.ProfileName)))
			}
			profile.SsoAuth.AccessTokenResult.ExpireAt = time.Unix(eaInt, 0).Format("2006-01-02 15:04:05")
		}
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
		util.Infoln(util.GetMessage(util.MSG_NO_CONFIGURE_TO_CLEAR_TIPS))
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
	util.Infoln(util.GetMessage(util.MSG_CONFIG_CLEAR_FINISH_TIPS))
	util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_CLEAR_FINISH_TIPS))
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
	if util.IsElemInSlice(c.Language, GetLangList()) {
		util.SetMessageByLang(c.Language)
	} else if !configureFlag {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
			"language", util.BracketJoined(GetLangList()), util.CliShortName, LangWithCli))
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

// 修改配置文件中的指定配置项并保存
func (c *configuration) ModifyAndSaveProfile(profile Profile) error {
	c.modifyAndSetCurrentProfile(profile)
	return saveConfiguration(c)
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
