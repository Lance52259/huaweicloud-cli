// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package config

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"

	"hwcloudcli/common"
	"hwcloudcli/crypto/v2"
	"hwcloudcli/util"
)

type configuration struct {
	CryptKey           string                  `json:"cryptKey,omitempty"` // 新版本已废弃，为了向下兼容保留
	Crypter            string                  `json:"crypter,omitempty"`
	Nonce              string                  `json:"nonce,omitempty"`
	LocalDea           util.Dea                `json:"localDea,omitempty"`    // 本地存储数据的加解密算法，仅中国站支持配置国际算法or国密算法
	AuthEncrypt        string                  `json:"authEncrypt,omitempty"` // 本地存储数据是否加密存储
	Language           string                  `json:"language"`
	Offline            string                  `json:"offline"`
	AgreePrivacy       string                  `json:"agreePrivacy,omitempty"` // 是否同意隐私声明
	Warning            string                  `json:"warning"`
	CurrentProfile     string                  `json:"current,omitempty"`
	Profiles           []Profile               `json:"profiles,omitempty"`
	ConfigVersion      string                  `json:"configVersion,omitempty"`
	MasterKeySource    string                  `json:"masterKeySource,omitempty"`
	EncryptAlgorithm   string                  `json:"encryptAlgorithm,omitempty"`
	MasterPasswordParams *V2MasterPasswordParams `json:"masterPasswordParams,omitempty"`
	v2CryptKey         []byte              // V2 CryptKey 明文，nil 表示 V2 未激活
	v2Algorithm        v2.EncryptAlgorithm // V2 加密算法
}

func (c *configuration) isV2Active() bool {
	return c.v2CryptKey != nil
}

func (c *configuration) setV2Config(cryptKey []byte, algorithm v2.EncryptAlgorithm) {
	keyCopy := make([]byte, len(cryptKey))
	copy(keyCopy, cryptKey)
	util.ClearByteMemory(cryptKey)
	c.v2CryptKey = keyCopy
	c.v2Algorithm = algorithm
}

// DestroyV2Config 清零内存中的 V2 CryptKey 明文
func (c *configuration) DestroyV2Config() {
	if c.v2CryptKey != nil {
		util.ClearByteMemory(c.v2CryptKey)
		c.v2CryptKey = nil
	}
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
		AuthEncrypt:  util.TrueStr,
		Crypter:      cryptStr,
		Nonce:        nonceStr,
		Language:     util.GetOsLang(),
		Offline:      util.FalseStr,
		AgreePrivacy: GetAgreePrivacyByEnv(),
		Warning:      util.TrueStr,
	}, nil
}

// GetAgreePrivacyByEnv 根据当前环境设置是否需要用户同意隐私声明:非CloudShell && HcloudTookit需要用户同意隐私声明
func GetAgreePrivacyByEnv() string {
	// CloudShell && HcloudTookit环境默认同意
	if util.CheckCloudShell() || util.CheckHcloudToolkit() {
		return util.TrueStr
	}
	// AX云站点不涉及隐私声明
	if util.IsElemInSlice(util.Station, util.NoNeedAgreePrivacyStatementStation) {
		return util.NullString
	}
	return util.FalseStr
}

// GetProfile 获取指定的Profile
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

func (c *configuration) addProfile(profile Profile) {
	profileIdx := c.getProfileIndex(profile.ProfileName)
	if profileIdx < 0 {
		c.Profiles = append(c.Profiles, profile)
		return
	}

	c.Profiles[profileIdx] = profile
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

// GetAgreePrivacyByTimeRecord 用户本地配置文件中没有AgreePrivacy字段时,根据TimeRecord.json文件中的是否同意隐私声明给AgreePrivacy字段赋值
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
		c.setOffline(util.FalseStr)
		saveFlag = true
	}
	if c.AgreePrivacy == util.NullString && !util.IsElemInSlice(util.Station, util.NoNeedAgreePrivacyStatementStation) {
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
	if c.AuthEncrypt == util.NullString {
		c.setAuthEncrypt(util.TrueStr)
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

func deleteProfile(c *configuration, profileName string) {
	// 删除对应的Profile
	profileIdx := c.getProfileIndex(profileName)
	if profileIdx < 0 {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName)))
		return
	}
	c.Profiles = append(c.Profiles[:profileIdx], c.Profiles[profileIdx+1:]...)
	// 修改CurrentProfile的值
	if c.isEmpty() {
		c.setCurrentProfile(util.NullString)
	} else if profileName == c.CurrentProfile {
		// 将第一个profile设为当前的
		c.setCurrentProfile(c.Profiles[0].ProfileName)
	}
	if err := saveConfiguration(c); err != nil {
		util.Errorln(err)
		return
	}
	if c.isEmpty() {
		util.CliLogInfoAndInfoln(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_DELETE_SUCCESS, profileName))
	} else {
		util.CliLogInfoAndInfoln(util.GetMessageWithTwoParam(util.MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, profileName, c.CurrentProfile))
	}
}

// ClearAllConfigure 删除所有配置项及其custom参数
func ClearAllConfigure() {
	if !util.IsPathExist(common.CipherFilePath, common.ConfigPath, common.RootFolderPath, common.ConfigExtPath) {
		util.Infoln(util.GetMessage(util.MSG_NO_CONFIGURE_TO_CLEAR_TIPS))
		return
	}
	util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_CLEAR_CONFIGURE))
	deleteAll, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(err)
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
		util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CONFIGURE_DELETE_SUCCESS))
		return
	}
	util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CONFIG_CLEAR_FINISH_TIPS))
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
	configBytes, err := os.ReadFile(filePath)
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

// AskSkpSecureVerify 跟用户确认是否跳过SSL/TLS校验
func AskSkpSecureVerify(isConfig bool) (bool, error) {
	if isConfig {
		util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_CONFIG_SKIP_SECURE_VERIFY))
	} else {
		// 上报用户请求时，已屏蔽warning信息。但此处交互信息不应屏蔽
		util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_ASK_SURE_SKIP_SECURE_VERIFY))
	}
	skpValue, err := util.ReadUserConfirm()
	if err != nil {
		return skpValue, err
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
		return []byte(util.NullString), util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))
	}
	return output, nil
}

// SetGlobalVarsByConfigureAndCheck 配置文件读取失败时，使用默认值赋值全局环境变量
func (c *configuration) SetGlobalVarsByConfigureAndCheck(configureFlag bool) error {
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
	if err = c.checkAuthEncrypt(configureFlag); err != nil {
		return err
	}
	return c.checkAgreePrivacy(configureFlag)
}

func (c *configuration) checkAndSetLang(configureFlag bool) error {
	if util.IsElemInSlice(c.Language, GetLangList()) {
		util.SetMessageByLang(c.Language)
	} else if !configureFlag {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
			"language", util.BracketJoined(GetLangList()), util.CliShortName, LangParam))
	}
	util.SetLanguageVars(util.MsgLang)
	return nil
}

func (c *configuration) checkAndSetMetadataMode(configureFlag bool) error {
	if util.IsElemInSlice(c.Offline, BoolValueList) {
		common.SetMetadataPath(c.Offline)
		return nil
	}
	if !configureFlag {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
			"offline", util.BracketJoined(BoolValueList), util.CliShortName, OfflineParam))
	}
	common.SetMetadataPath(util.FalseStr)
	return nil
}

func (c *configuration) checkAndSetWarnMode(configureFlag bool) error {
	if util.IsElemInSlice(c.Warning, BoolValueList) {
		util.SetWarnMode(c.Warning)
		return nil
	}
	if !configureFlag {
		return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
			"warning", util.BracketJoined(BoolValueList), util.CliShortName, WarningParam))
	}
	util.SetWarnMode(util.TrueStr)
	return nil
}

func (c *configuration) checkAgreePrivacy(configureFlag bool) error {
	if configureFlag || util.IsElemInSlice(c.AgreePrivacy, BoolValueList) ||
		util.IsElemInSlice(util.Station, util.NoNeedAgreePrivacyStatementStation) {
		return nil
	}
	return util.UseTagError(util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"agreePrivacy", util.BracketJoined(BoolValueList), util.CliShortName, AgreePrivacyStatement))
}

// ModifyAndSaveProfile 修改配置文件中的指定配置项并保存
func (c *configuration) ModifyAndSaveProfile(profile Profile) error {
	c.modifyAndSetCurrentProfile(profile)
	return saveConfiguration(c)
}

// 修改配置文件中的公共配置
func (c *configuration) modifyCommonConfig(paramMap common.InputParams) error {
	if err := c.setDeaByInputParam(paramMap); err != nil {
		return err
	}
	c.setLangByInputParam(paramMap)
	c.setOfflineByInputParam(paramMap)
	c.setAgreeByInputParam(paramMap)
	c.setWarningByInputParam(paramMap)
	return c.setAuthEncryptByInputParam(paramMap)
}
