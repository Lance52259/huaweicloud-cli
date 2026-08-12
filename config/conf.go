// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"

	"hwcloudcli/common"
	"hwcloudcli/securekey"
	"hwcloudcli/util"
)

type Conf struct {
	Configuration *configuration
	CustomProfile *Profile
	GetErr        error
}

// GetConfigurationErr 在Conf中获取err信息,Configuration为空时,也返回错误
func (conf *Conf) GetConfigurationErr() error {
	if conf.GetErr != nil {
		return conf.GetErr
	}
	if conf.Configuration == nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	}
	return nil
}

// GetProfileByConf 在Conf中获取指定name的profile信息，不存在时报错
func (conf *Conf) GetProfileByConf(name string) error {
	if err := conf.GetConfigurationErr(); err != nil {
		return err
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

// LoadCurrentProfile 加载当前的profile信息
func (conf *Conf) LoadCurrentProfile() error {
	if err := conf.GetConfigurationErr(); err != nil {
		return err
	}
	if len(conf.Configuration.Profiles) == 0 {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName))
	}
	profile, ok := conf.Configuration.GetProfile(conf.Configuration.CurrentProfile)
	if !ok {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR,
			conf.Configuration.CurrentProfile, util.CliShortName))
	}
	conf.CustomProfile = &profile
	return nil
}

// BuildSsoProfile 根据用户输入信息获取SSO Profile，并赋值SSO相关参数值
func (conf *Conf) BuildSsoProfile(paramMap common.InputParams, operate string) (*Profile, error) {
	var err error
	var p Profile
	var isProfileExit bool
	if err = conf.GetConfigurationErr(); err != nil && NoConfigExistError(err.Error()) {
		conf.CreateConfiguration()
	}
	if conf.GetErr != nil {
		return nil, conf.GetErr
	}
	profileKey, profileName := GetReservedParamValue(paramMap, ProfileOldParam)
	if profileKey != util.NullString {
		p, isProfileExit = conf.Configuration.GetProfile(profileName.Value)
		if !isProfileExit {
			return nil, util.UseTagError(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))
		}
		if p.AuthMode != common.Sso {
			return nil, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_MODE_WRONG_ERROR, profileName.Value, string(p.AuthMode)))
		}
		// 用户重新登录需要重置相关认证信息
		p.ResetSsoAllAuth()
	} else {
		if operate == Logout {
			return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_MISSING_ERROR, ProfileParam))
		}
		if p, err = conf.interactBuildSsoProfile(); err != nil {
			return nil, err
		}
	}
	// configure sso 命令在之前已经处理过cli-skip-secure-verify参数，此处不再交互
	ssvParamKey, ssvParamValue := GetReservedParamValue(paramMap, SkipSecureVerify)
	if err = p.SetSkpSecureVerify(ssvParamKey, ssvParamValue.Value, false); err != nil {
		return nil, err
	}
	p.ConnectTimeout = int(TimeoutMap[ConnectTimeoutOldParam].Seconds())
	p.ReadTimeout = int(TimeoutMap[ReadTimeoutOldParam].Seconds())
	return &p, p.IsValid()
}

func (conf *Conf) interactBuildSsoProfile() (Profile, error) {
	var err error
	var p Profile
	var isProfileExit bool
	// 限制修改配置项名称次数
	var name string
	name, err = getSsoParam("SSO profile name", "Input SSO profile name [required]:  ", true)
	if err != nil {
		return p, err
	}
	p, isProfileExit = conf.Configuration.GetProfile(name)
	// 校验配置项的模式是否为SSO
	if isProfileExit && p.AuthMode == common.Sso {
		util.ConfirmationWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_PROFILE_MODE_WRONG_TIPS, name))
		var isReWrite bool
		if isReWrite, err = util.ReadUserConfirm(); err != nil {
			return p, err
		}
		if !isReWrite {
			return p, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_SSO_CANCEL, util.CliShortName, name))
		}
	}

	p.AuthMode = common.Sso
	var url string
	url, err = getSsoParam("SSO start URL", "Input SSO start URL [required]:  ", true)
	if err != nil {
		return p, err
	}
	var ssoRegion string
	ssoRegion, err = getSsoParam("SSO region", "Input SSO region [required]:  ", true)
	if err != nil {
		return p, err
	}
	var region string
	region, err = getSsoParam("Region", "Input Region:  ", false)
	if err != nil {
		return p, err
	}
	p.SsoParam = &SsoParam{StartUrl: url, SsoRegion: ssoRegion}
	p.SsoAuth = &SsoAuth{ClientIdAndSecret: &ClientIdAndSecret{}, AccessTokenResult: &AccessTokenResult{}}
	p.setRegion(region)
	return p, nil
}

func getSsoParam(paramKey, paramMsg string, required bool) (string, error) {
	var value string
	var err error
	retryCount := 2
	for i := 0; i < retryCount; i++ {
		util.InfoWithOutLineWrap("? ")
		util.QuestionWithOutLineWrap(paramMsg)
		if value, err = util.ReadPlainTextInput(); err != nil {
			return value, util.UseTagError(err)
		}
		if !required || len(value) != 0 {
			return value, nil
		}
		err = util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
		if i < retryCount-1 {
			util.Errorln(err)
		}
	}
	return value, err
}

// SetConfigure 增加或修改配置信息
func (conf *Conf) SetConfigure(paramMap common.InputParams) {
	if _, customFlagValue := GetReservedParamValue(paramMap, CustomOldParam); customFlagValue.Value == util.TrueStr {
		if util.InteractiveMode {
			util.Errorln(util.UseTagError(util.GetMessage(util.MSG_COMMAND_CAN_NOT_EXECUTE_IN_INTERACTIVE_MODE_ERROR)))
			return
		}
		setCustomParam(conf, paramMap)
		return
	}

	if err := conf.setProfileContent(paramMap); err != nil {
		util.Errorln(err)
	}
}

// 分为新建profile和修改profile
func (conf *Conf) setProfileContent(paramMap common.InputParams) error {
	if conf.GetErr != nil {
		if NoConfigExistError(conf.GetErr.Error()) {
			if conf.Configuration, conf.GetErr = createConfigureByParam(paramMap); conf.GetErr != nil {
				return util.CliTagError(conf.GetErr)
			}
		} else {
			util.CLIDebug("Failed to obtain configuration file to modify.")
			return conf.GetErr
		}
	}
	_, profileName := GetReservedParamValue(paramMap, ProfileOldParam)
	confirmContinue, err := continueInCloudShell(conf, profileName.Value)
	if err != nil {
		return err
	}
	if !confirmContinue {
		util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CANCELED_SET_DEFAULT_PROFILE))
		return nil
	}
	if err = ModifyAndSaveConfiguration(conf.Configuration, profileName.Value, paramMap); err != nil {
		return err
	}
	if needSsoLogin(conf.Configuration, paramMap) {
		util.CliLogInfoAndInfoln(util.GetMessageWithTwoParam(util.MSG_CONFIG_SET_SSO_PARAM_SUCCESS, util.CliShortName, conf.Configuration.CurrentProfile))
	} else {
		util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS))
	}
	return nil
}

func needSsoLogin(c *configuration, paramMap common.InputParams) bool {
	if !AnyTargetParamExist(SsoAuthentication, paramMap) {
		return false
	}
	p, ok := c.GetProfile(c.CurrentProfile)
	if !ok {
		return false
	}
	return p.SsoAuth == nil || (p.SsoAuth.AccountId == util.NullString && p.SsoParam.AccountName == util.NullString) ||
		(p.SsoAuth.AgencyUrn == util.NullString && p.SsoParam.PermissionSetName == util.NullString) ||
		p.SsoAuth.AccessTokenResult == nil || p.SsoAuth.AccessTokenResult.ExpiresAt == util.NullString ||
		p.SsoAuth.AccessTokenResult.AccessToken == util.NullString
}

// DeleteConfigure 删除指定配置项或其custom参数
func (conf *Conf) DeleteConfigure(paramMap common.InputParams) {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	profileKey, profileName := GetReservedParamValue(paramMap, ProfileOldParam)
	if profileKey == util.NullString {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, ProfileParam)))
		return
	}
	// 若该profile不存在，直接返回，并且输出提示信息，该profile不存在
	if conf.Configuration.getProfileIndex(profileName.Value) == IndexInitValue {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))
		return
	}
	_, customFlag := GetReservedParamValue(paramMap, CustomOldParam)
	customParamKey, customParamValue := GetReservedParamValue(paramMap, CustomKeyOldParam)
	if customFlag.Value == util.TrueStr || customParamKey != util.NullString {
		deleteProfileCustomParam(conf.Configuration, profileName.Value, customParamValue.Value)
		return
	}
	// CloudShell场景下删除'default'配置项时进行确认
	if !util.IsMutual && profileName.Value == DefaultStr && util.CheckCloudShell() {
		util.ConfirmationWithOutLineWrap(util.GetMessage(util.MSG_DELETE_DEFAULT_PROFILE_IN_CLOUDSHELL_TIPS))
		flag, err := util.ReadUserConfirm()
		if err != nil {
			util.Errorln(err)
			return
		}
		if !flag {
			util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CANCELED_DELETE_DEFAULT_PROFILE))
			return
		}
	}
	util.IsMutual = false
	deleteProfile(conf.Configuration, profileName.Value)
}

// ShowConfigure 查看配置项
func (conf *Conf) ShowConfigure(paramMap common.InputParams, write io.Writer) {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	profileKey, profileName := GetReservedParamValue(paramMap, ProfileOldParam)
	if profileKey == util.NullString {
		if conf.Configuration.isEmpty() {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))
			return
		}
		profileName.Value = conf.Configuration.CurrentProfile
	}
	profile, ok := conf.Configuration.GetProfile(profileName.Value)
	if !ok {
		if profileKey == util.NullString {
			util.Errorln(util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_DEFAULT_PROFILE_NO_EXIST_ERROR, profileName.Value, util.CliShortName)))
		} else {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))
		}
		return
	}
	var err error
	var jsonStr string
	_, customFlagValue := GetReservedParamValue(paramMap, CustomOldParam)
	if customFlagValue.Value == util.TrueStr {
		if len(profile.CustomParam) == 0 {
			profile.CustomParam = make(map[string]*CustomValue)
		}
		if err = profile.purifyCustomValue(); err != nil {
			util.Errorln(util.CliTagError(err))
			return
		}
		jsonStr, err = util.ConvertMapToJsonStr(profile.CustomParam)
	} else {
		if err = profile.purifyAuthValue(); err != nil {
			util.Errorln(util.CliTagError(err))
			return
		}
		jsonStr, err = util.ConvertMapToJsonStr(profile)
	}
	if err != nil {
		util.CLIDebug("Failed to marshal profile. Cause: " + err.Error())
		util.Errorln(util.CliTagError(err))
		return
	}
	configCmdOutput(paramMap, write, jsonStr)
}

// ListConfigure 配置项列表查询
func (conf *Conf) ListConfigure(paramMap common.InputParams, write io.Writer) {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	profiles := conf.Configuration.Profiles
	var err error
	var jsonStr string
	_, customFlagValue := GetReservedParamValue(paramMap, CustomOldParam)
	if customFlagValue.Value == util.TrueStr {
		customsConfig := CustomsConfig{CurrentProfile: conf.Configuration.CurrentProfile, CustomList: make([]CustomList, 0)}
		for i := range profiles {
			profiles[i].SetConfiguration(conf.Configuration)
			if len(profiles[i].CustomParam) == 0 {
				profiles[i].CustomParam = make(map[string]*CustomValue)
			}
			if err = profiles[i].purifyCustomValue(); err != nil {
				util.Errorln(util.CliTagError(err))
				return
			}
			customsConfig.CustomList = append(customsConfig.CustomList, CustomList{ProfileName: profiles[i].ProfileName,
				Customs: profiles[i].CustomParam})
		}
		jsonStr, err = util.ConvertMapToJsonStr(customsConfig)
	} else {
		for i := range profiles {
			profiles[i].SetConfiguration(conf.Configuration)
			if err = profiles[i].purifyAuthValue(); err != nil {
				util.Errorln(util.CliTagError(err))
				return
			}
		}
		conf.Configuration.Crypter = util.NullString
		conf.Configuration.Nonce = util.NullString
		if !util.IsElemInSlice(util.Station, util.SupportGMStation) {
			conf.Configuration.LocalDea = util.UnknownDea
		}
		if conf.Configuration.isV2Active() {
			conf.Configuration.MasterKeySource = util.NullString
			conf.Configuration.EncryptAlgorithm = util.NullString
			conf.Configuration.MasterPasswordParams = nil
		}
		jsonStr, err = util.ConvertMapToJsonStr(conf.Configuration)
	}
	if err != nil {
		util.CLIDebug("Failed to marshal the configuration: " + err.Error())
		util.Errorln(util.CliTagError(err))
	}
	configCmdOutput(paramMap, write, jsonStr)
}

// CheckConfigureFormat 检查配置文件格式是否正确
func (conf *Conf) CheckConfigureFormat() {
	if conf.GetErr != nil {
		util.Errorln(conf.GetErr)
		return
	}
	util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
}

// isV2ConfigFile 轻量级检查 config.json 是否为 V2 格式
func isV2ConfigFile(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var probe struct {
		ConfigVersion string `json:"configVersion"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return false
	}
	return probe.ConfigVersion == "2"
}

// GetLocalConfiguration 从根路径获取config文件内容
func (conf *Conf) GetLocalConfiguration() {
	if conf.Configuration == nil {
		conf.Configuration = &configuration{}
	}

	// 先做轻量级解析，检查 configVersion 是否为 "2"
	// V2 配置的 localDea 字段存储的是算法名（如 "AES-256-GCM"），
	// 无法被 V1 的 Dea.UnmarshalText 解析，因此必须在反序列化前判断版本
	if isV2ConfigFile(common.ConfigPath) {
		conf.loadV2Configuration()
		return
	}

	err := readConfigureFile(common.ConfigPath, conf.Configuration)
	if err != nil {
		conf.GetErr = util.UseTagError(err)
		return
	}

	saveFlag := conf.Configuration.assignDefaultValue()
	_, conf.GetErr = os.Stat(common.CipherFilePath)

	// 给盐值赋值安全随机数
	nonceStr := conf.Configuration.Nonce
	if nonceStr == util.NullString {
		conf.Configuration.Nonce = util.Nonce
		saveFlag = true
	}

	// 如果字段CryptKey长度为GCMNonceLen，并且不存在密钥组件，则证明配置文件为升级前旧版本，需要使用根密钥对CryptKey字段进行加密,重新保存配置文件
	if len(conf.Configuration.CryptKey) == util.GCMNonceLen && os.IsNotExist(conf.GetErr) {
		conf.GetErr = conf.Configuration.upgradeOldConf()
		return
	}
	var ck CipherKey
	if err = getCipherKeyRoots(common.CipherFilePath, &ck); err != nil {
		conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, err.Error()))
		return
	}

	rootCryptKey := util.CreateCryptKey(conf.Configuration.LocalDea, ck.roots, conf.Configuration.Nonce)
	cryptKey, err := conf.Configuration.getDecryptCryptKey([]byte(rootCryptKey))
	if err != nil {
		conf.GetErr = util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
			util.GetMessageWithOneParam(util.MSG_CONFIG_PARSE_ERROR, util.CliShortName)))
		return
	}
	// 给configuration的Crypter字段赋值明文
	conf.Configuration.Crypter = string(cryptKey)
	if saveFlag {
		if conf.GetErr = saveConfiguration(conf.Configuration); conf.GetErr != nil {
			return
		}
		// AgreePrivacy字段置为true后，将timeRecord.json文件中的PromptNetwork字段重置
		resetPromptNetwork()
	}
	util.ClearByteMemory(cryptKey)
}

func (conf *Conf) loadV2Configuration() {
	mgr := NewV2ConfigManager(common.ConfigPath, common.ConfigExtPath)
	conf.loadV2ConfigurationWithMgr(mgr)
}

func (conf *Conf) loadV2ConfigurationWithMgr(mgr *V2ConfigManager) {
	result, err := mgr.Load(nil)
	if err == nil {
		conf.applyV2LoadResult(result)
		return
	}

	util.CLIDebug("V2 load failed: " + err.Error())

	cfg, cfgErr := mgr.GetLoader().Load()
	if cfgErr != nil {
		conf.GetErr = util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
			util.GetMessageWithOneParam(util.MSG_CONFIG_PARSE_ERROR, util.CliShortName)))
		return
	}

	source := cfg.MasterKeySource

	if IsUnrecoverableError(err, source) {
		backupOk := handleV2LoadFailure(mgr, source)
		if backupOk {
			conf.GetErr = util.CliTagError(util.GetMessageWithTwoParam(
				util.MSG_V2_CONFIG_UNRECOVERABLE, common.ConfigUnrecoverablePath, util.CliShortName))
		} else {
			conf.GetErr = util.CliTagError(util.GetMessageWithTwoParam(
				util.MSG_V2_CONFIG_UNRECOVERABLE_BACKUP_FAILED, common.ConfigPath, util.CliShortName))
		}
		return
	}

	if IsPasswordRequiredError(err) || (IsCrypterBrokenError(err) && source == securekey.MasterKeySourceMasterPassword) {
		if !util.InteractiveMode {
			conf.GetErr = util.CliTagError(util.GetMessageWithOneParam(
				util.MSG_V2_PASSWORD_REQUIRED_NON_INTERACTIVE, util.CliShortName))
			return
		}
		result, err = loadV2WithPasswordRetry(mgr, source)
		if err != nil {
			if errors.Is(err, ErrV2CrypterBroken) {
				if !confirmConfigBackup() {
					conf.GetErr = util.CliTagError(util.GetMessageWithTwoParam(
						util.MSG_V2_CONFIG_UNRECOVERABLE, common.ConfigPath, util.CliShortName))
					return
				}
				backupOk := handleV2LoadFailure(mgr, source)
				if backupOk {
					conf.GetErr = util.CliTagError(util.GetMessageWithTwoParam(
						util.MSG_V2_CONFIG_UNRECOVERABLE, common.ConfigUnrecoverablePath, util.CliShortName))
				} else {
					conf.GetErr = util.CliTagError(util.GetMessageWithTwoParam(
						util.MSG_V2_CONFIG_UNRECOVERABLE_BACKUP_FAILED, common.ConfigPath, util.CliShortName))
				}
			} else {
				conf.GetErr = util.CliTagError(err)
			}
			return
		}
		conf.applyV2LoadResult(result)
		return
	}

	conf.GetErr = util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARSE_ERROR, util.CliShortName)))
}

func (conf *Conf) applyV2LoadResult(result *LoadResult) {
	c := V2ToConfiguration(result.Config, result.ExtConfig, result.CryptKey)
	saveFlag := c.assignDefaultValue()
	conf.Configuration = c

	if saveFlag {
		if conf.GetErr = saveConfiguration(c); conf.GetErr != nil {
			return
		}
		resetPromptNetwork()
	}
}

func loadV2WithPasswordRetry(mgr *V2ConfigManager, source string) (*LoadResult, error) {
	const maxRetries = 3
	for attempt := 0; attempt < maxRetries; attempt++ {
		password, err := readMasterPassword()
		if err != nil {
			return nil, err
		}
		result, loadErr := mgr.Load(password)
		util.ClearByteMemory(password)
		if loadErr == nil {
			return result, nil
		}
		util.CLIDebug("V2 password retry attempt " + strconv.Itoa(attempt+1) + " failed: " + loadErr.Error())
		if IsCrypterBrokenError(loadErr) || IsPasswordRequiredError(loadErr) {
			if attempt < maxRetries-1 {
				remaining := strconv.Itoa(maxRetries - attempt - 1)
				util.Errorln(util.GetMessageWithOneParam(util.MSG_V2_MASTER_PASSWORD_WRONG, remaining))
			}
			continue
		}
		return nil, loadErr
	}
	return nil, ErrV2CrypterBroken
}

var readMasterPasswordFunc = readMasterPassword

func readMasterPassword() ([]byte, error) {
	util.QuestionWithOutLineWrap(util.GetMessage(util.MSG_V2_MASTER_PASSWORD_INPUT))
	input, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return nil, err
	}
	return bytes.TrimSpace(input), nil
}

func handleV2LoadFailure(mgr *V2ConfigManager, masterKeySource string) bool {
	util.CLIDebug("V2 config unrecoverable, backing up files and cleaning up keychain")
	backupOk := backupUnrecoverableConfig()
	if backupOk && masterKeySource == securekey.MasterKeySourceKeyring {
		if err := mgr.GetMasterKeyManager().Delete(); err != nil {
			util.CLIDebug("Failed to delete keychain entry: " + err.Error())
		}
	}
	return backupOk
}

func backupUnrecoverableConfig() bool {
	ok1, dst1 := backupFile(common.ConfigPath, common.ConfigUnrecoverablePath)
	ok2, dst2 := backupFile(common.ConfigExtPath, common.ConfigExtUnrecoverablePath)

	if ok1 && ok2 {
		os.Remove(common.ConfigPath)
		os.Remove(common.ConfigExtPath)
		return true
	}

	if ok1 && dst1 != "" {
		os.Remove(dst1)
	}
	if ok2 && dst2 != "" {
		os.Remove(dst2)
	}

	return false
}

func confirmConfigBackup() bool {
	util.QuestionWithOutLineWrap(util.GetMessage(util.MSG_V2_CONFIG_BACKUP_CONFIRM))
	input, _, err := bufio.NewReader(os.Stdin).ReadLine()
	if err != nil {
		return false
	}
	answer := strings.ToLower(strings.TrimSpace(string(input)))
	return answer == "y" || answer == "yes"
}

func backupFile(srcPath, dstPath string) (bool, string) {
	if !util.IsPathExist(srcPath) {
		return true, ""
	}
	finalDst := dstPath
	if util.IsPathExist(finalDst) {
		timestamp := time.Now().Format("20060102_150405")
		ext := filepath.Ext(dstPath)
		base := strings.TrimSuffix(dstPath, ext)
		finalDst = base + "_" + timestamp + ext
	}
	if err := copyFile(srcPath, finalDst); err != nil {
		util.CLIDebug("Failed to backup " + srcPath + " to " + finalDst + ": " + err.Error())
		return false, ""
	}
	return true, finalDst
}

func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()
	dstFile, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer dstFile.Close()
	_, err = io.Copy(dstFile, srcFile)
	return err
}

// CreateConfiguration 创建默认算法(国际算法)的configuration对象
func (conf *Conf) CreateConfiguration() {
	conf.Configuration, conf.GetErr = createConfigurationByDea(util.IntlDea)
}
