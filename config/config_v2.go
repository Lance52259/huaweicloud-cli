// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"

	"hwcloudcli/common"
	"hwcloudcli/crypto/v2"
	"hwcloudcli/securekey"
	"hwcloudcli/util"
)

const (
	DefaultProfileName = "default"
)

var (
	ErrV2ConfigNotInitialized = errors.New("v2 config not initialized")
	ErrV2CrypterMissing       = errors.New("crypter field is missing in v2 config")
	ErrV2CrypterBroken        = errors.New("failed to decrypt crypter: master key may be incorrect")
)

type V2ConfigManager struct {
	masterKeyMgr *securekey.MasterKeyManager
	loader       *LoaderV2
	saver        *SaverV2
	extLoader    *LoaderV2Ext
	extSaver     *SaverV2Ext
}

func NewV2ConfigManager(configPath string, extConfigPath string) *V2ConfigManager {
	return &V2ConfigManager{
		masterKeyMgr: securekey.NewMasterKeyManager(&securekey.DefaultKeychainBackend{}),
		loader:       NewLoaderV2(configPath),
		saver:        NewSaverV2(configPath),
		extLoader:    NewLoaderV2Ext(extConfigPath),
		extSaver:     NewSaverV2Ext(extConfigPath),
	}
}

func NewV2ConfigManagerWithBackend(configPath string, extConfigPath string, backend securekey.KeychainBackend) *V2ConfigManager {
	return &V2ConfigManager{
		masterKeyMgr: securekey.NewMasterKeyManager(backend),
		loader:       NewLoaderV2(configPath),
		saver:        NewSaverV2(configPath),
		extLoader:    NewLoaderV2Ext(extConfigPath),
		extSaver:     NewSaverV2Ext(extConfigPath),
	}
}

func (m *V2ConfigManager) GetLoader() *LoaderV2 {
	return m.loader
}

func (m *V2ConfigManager) GetSaver() *SaverV2 {
	return m.saver
}

func (m *V2ConfigManager) GetMasterKeyManager() *securekey.MasterKeyManager {
	return m.masterKeyMgr
}

type InitParams struct {
	AccessKeyId     SecureBytes
	SecretAccessKey SecureBytes
	SecurityToken   SecureBytes
	Region          string
	Algorithm       v2.EncryptAlgorithm
	MasterKeySource string
	MasterPassword  string
}

func (m *V2ConfigManager) Init(params InitParams) error {
	var masterKey []byte
	var cryptKey []byte
	var err error
	defer func() {
		util.ClearByteMemory(masterKey, cryptKey)
	}()

	masterKeyParams := (*V2MasterPasswordParams)(nil)

	if params.MasterKeySource == securekey.MasterKeySourceMasterPassword {
		if params.MasterPassword == "" {
			return securekey.ErrPasswordRequired
		}
		saltB64, salt, err := securekey.GenerateSaltBase64()
		if err != nil {
			return err
		}
		argonParams := securekey.DefaultArgon2idParams()
		argonParams.Salt = saltB64
		masterKey = securekey.DeriveMasterKeyFromPassword([]byte(params.MasterPassword), salt, argonParams)
		masterKeyParams = &V2MasterPasswordParams{
			Salt:    saltB64,
			Time:    argonParams.Time,
			Memory:  argonParams.Memory,
			Threads: argonParams.Threads,
		}
	} else {
		masterKey, err = m.masterKeyMgr.Generate()
		if err != nil {
			return err
		}
		if err = m.masterKeyMgr.Persist(masterKey); err != nil {
			return err
		}
	}

	cryptKey, err = v2.GenerateCryptKey(params.Algorithm)
	if err != nil {
		return err
	}

	sealedCryptKey, err := v2.SealCryptKey(cryptKey, masterKey)
	if err != nil {
		return err
	}
	crypterB64 := base64.StdEncoding.EncodeToString(sealedCryptKey)

	encryptor, err := v2.NewV2Encryptor(cryptKey, params.Algorithm)
	if err != nil {
		return err
	}
	defer encryptor.Destroy()

	encAK, err := encryptor.Encrypt(params.AccessKeyId)
	if err != nil {
		return err
	}
	encSK, err := encryptor.Encrypt(params.SecretAccessKey)
	if err != nil {
		return err
	}
	encST := ""
	if len(params.SecurityToken) > 0 {
		encSTBytes, err := encryptor.Encrypt(params.SecurityToken)
		if err != nil {
			return err
		}
		encST = base64.StdEncoding.EncodeToString(encSTBytes)
	}

	cfg := &V2Config{
		ConfigVersion:    "2",
		LocalDea:         string(params.Algorithm),
		Crypter:          crypterB64,
		MasterKeySource:  params.MasterKeySource,
		EncryptAlgorithm: string(params.Algorithm),
		Language:         util.GetOsLang(),
		Offline:          util.FalseStr,
		Current:          DefaultProfileName,
		Profiles: []V2Profile{
			{
				Name:            DefaultProfileName,
				Mode:            string(common.AkSk),
				AccessKeyId:     SecureBytes(base64.StdEncoding.EncodeToString(encAK)),
				SecretAccessKey: SecureBytes(base64.StdEncoding.EncodeToString(encSK)),
				SecurityToken:   SecureBytes(encST),
				Region:          params.Region,
			},
		},
	}

	if masterKeyParams != nil {
		cfg.MasterPasswordParams = masterKeyParams
	}

	skpValue := util.FalseStr
	if util.IsBetaEnvironment() {
		skpValue = util.TrueStr
	}

	extCfg := &V2ExtConfig{
		ConfigVersion: "2",
		AgreePrivacy:  GetAgreePrivacyByEnv(),
		Warning:       util.TrueStr,
		Profiles: []V2ExtProfile{
			{
				Name:             DefaultProfileName,
				SkipSecureVerify: skpValue,
				ReadTimeout:      DefaultReadTimeout,
				ConnectTimeout:   DefaultConnectTimeout,
			},
		},
	}

	if err = m.extSaver.Save(extCfg); err != nil {
		if params.MasterKeySource == securekey.MasterKeySourceKeyring {
			_ = m.masterKeyMgr.Delete()
		}
		return err
	}
	if err = m.saver.Save(cfg); err != nil {
		_ = os.Remove(common.ConfigExtPath)
		if params.MasterKeySource == securekey.MasterKeySourceKeyring {
			_ = m.masterKeyMgr.Delete()
		}
		return err
	}
	return nil
}

type LoadResult struct {
	Config    *V2Config
	ExtConfig *V2ExtConfig
	CryptKey  []byte
}

func (m *V2ConfigManager) Load(password []byte) (*LoadResult, error) {
	cfg, err := m.loader.Load()
	if err != nil {
		util.CLIDebug("V2 Load: failed to load config file: " + err.Error())
		return nil, err
	}

	util.CLIDebug("V2 Load: masterKeySource=" + cfg.MasterKeySource + ", algorithm=" + cfg.EncryptAlgorithm)

	var argonParams *securekey.Argon2idParams
	if cfg.MasterPasswordParams != nil {
		argonParams = &securekey.Argon2idParams{
			Salt:    cfg.MasterPasswordParams.Salt,
			Time:    cfg.MasterPasswordParams.Time,
			Memory:  cfg.MasterPasswordParams.Memory,
			Threads: cfg.MasterPasswordParams.Threads,
		}
	}

	masterKey, err := m.masterKeyMgr.Load(cfg.MasterKeySource, password, argonParams)
	if err != nil {
		util.CLIDebug("V2 Load: failed to load masterKey: " + err.Error())
		return nil, err
	}
	defer util.ClearByteMemory(masterKey)
	util.CLIDebug("V2 Load: masterKey loaded successfully")

	if cfg.Crypter == "" {
		return nil, ErrV2CrypterMissing
	}

	sealedCryptKey, err := base64.StdEncoding.DecodeString(cfg.Crypter)
	if err != nil {
		util.CLIDebug("V2 Load: failed to decode crypter base64: " + err.Error())
		return nil, err
	}

	cryptKey, err := v2.OpenCryptKey(sealedCryptKey, masterKey)
	if err != nil {
		util.CLIDebug("V2 Load: failed to open cryptKey (wrong masterKey?): " + err.Error())
		return nil, fmt.Errorf("%w: %v", ErrV2CrypterBroken, err)
	}
	util.CLIDebug("V2 Load: cryptKey opened successfully")

	extCfg, extErr := m.extLoader.Load()
	if extErr != nil {
		util.CLIDebug("Failed to load V2 extension config: " + extErr.Error())
	}

	return &LoadResult{Config: cfg, ExtConfig: extCfg, CryptKey: cryptKey}, nil
}

func (m *V2ConfigManager) EncryptCredential(plaintext []byte, cryptKey []byte, algorithm v2.EncryptAlgorithm) (string, error) {
	keyCopy := make([]byte, len(cryptKey))
	copy(keyCopy, cryptKey)
	defer util.ClearByteMemory(keyCopy)
	encryptor, err := v2.NewV2Encryptor(keyCopy, algorithm)
	if err != nil {
		return "", err
	}
	defer encryptor.Destroy()

	ciphertext, err := encryptor.Encrypt(plaintext)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (m *V2ConfigManager) DecryptCredential(encrypted string, cryptKey []byte, algorithm v2.EncryptAlgorithm) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return nil, err
	}
	keyCopy := make([]byte, len(cryptKey))
	copy(keyCopy, cryptKey)
	defer util.ClearByteMemory(keyCopy)
	decryptor, err := v2.NewV2Decryptor(keyCopy, algorithm)
	if err != nil {
		return nil, err
	}
	defer decryptor.Destroy()
	return decryptor.Decrypt(ciphertext)
}

func (m *V2ConfigManager) Save(cfg *V2Config, cryptKey []byte, masterKey []byte) error {
	sealedCryptKey, err := v2.SealCryptKey(cryptKey, masterKey)
	if err != nil {
		return err
	}
	cfg.Crypter = base64.StdEncoding.EncodeToString(sealedCryptKey)
	return m.saver.Save(cfg)
}

// IsKeychainNotFoundError 判断错误是否为 keychain 中找不到 MasterKey
func IsKeychainNotFoundError(err error) bool {
	return errors.Is(err, securekey.ErrMasterKeyNotFound) || errors.Is(err, securekey.ErrInvalidMasterKey)
}

// IsPasswordRequiredError 判断错误是否为需要主密码但未提供
func IsPasswordRequiredError(err error) bool {
	return errors.Is(err, securekey.ErrPasswordRequired)
}

// IsCrypterBrokenError 判断错误是否为 CryptKey 解密失败（主密钥不正确）
func IsCrypterBrokenError(err error) bool {
	return errors.Is(err, ErrV2CrypterBroken)
}

// IsUnrecoverableError 判断错误是否为不可恢复（keychain 模式下密钥丢失或损坏）
func IsUnrecoverableError(err error, masterKeySource string) bool {
	if masterKeySource == securekey.MasterKeySourceKeyring {
		return IsKeychainNotFoundError(err) || IsCrypterBrokenError(err)
	}
	return false
}

func (m *V2ConfigManager) SetLoader(loader *LoaderV2) {
	m.loader = loader
}

func (m *V2ConfigManager) SetSaver(saver *SaverV2) {
	m.saver = saver
}

func (m *V2ConfigManager) SetExtLoader(loader *LoaderV2Ext) {
	m.extLoader = loader
}

func (m *V2ConfigManager) SetExtSaver(saver *SaverV2Ext) {
	m.extSaver = saver
}

func (m *V2ConfigManager) SaveExt(extCfg *V2ExtConfig) error {
	return m.extSaver.Save(extCfg)
}

func (m *V2ConfigManager) GetExtLoader() *LoaderV2Ext {
	return m.extLoader
}

func (m *V2ConfigManager) GetExtSaver() *SaverV2Ext {
	return m.extSaver
}

// V2ToConfiguration 将 V2Config + V2ExtConfig + CryptKey 合并为 configuration 结构体
func V2ToConfiguration(cfg *V2Config, extCfg *V2ExtConfig, cryptKey []byte) *configuration {
	c := &configuration{
		Crypter:              cfg.Crypter,
		Language:             cfg.Language,
		Offline:              cfg.Offline,
		CurrentProfile:       cfg.Current,
		AuthEncrypt:          util.TrueStr,
		ConfigVersion:        cfg.ConfigVersion,
		MasterKeySource:      cfg.MasterKeySource,
		EncryptAlgorithm:     cfg.EncryptAlgorithm,
		MasterPasswordParams: cfg.MasterPasswordParams,
	}

	c.setV2Config(cryptKey, v2.EncryptAlgorithm(cfg.EncryptAlgorithm))

	if extCfg != nil {
		c.AgreePrivacy = extCfg.AgreePrivacy
		c.Warning = extCfg.Warning
	}

	extMap := make(map[string]*V2ExtProfile)
	if extCfg != nil {
		for i := range extCfg.Profiles {
			extMap[extCfg.Profiles[i].Name] = &extCfg.Profiles[i]
		}
	}

	for _, vp := range cfg.Profiles {
		p := Profile{
			ProfileName:     vp.Name,
			AuthMode:        common.AuthMode(vp.Mode),
			AccessKeyId:     vp.AccessKeyId,
			SecretAccessKey: vp.SecretAccessKey,
			SecurityToken:   vp.SecurityToken,
			Region:          vp.Region,
			XAuthToken:      vp.XAuthToken,
			ExpiresAt:       vp.ExpiresAt,
		}
		if ext, ok := extMap[vp.Name]; ok {
			p.SkipSecureVerify = ext.SkipSecureVerify
			p.ReadTimeout = ext.ReadTimeout
			p.ConnectTimeout = ext.ConnectTimeout
			p.RetryCount = ext.RetryCount
			p.ProjectId = ext.ProjectId
			p.DomainId = ext.DomainId
			p.AgencyDomainId = ext.AgencyDomainId
			p.AgencyDomainName = ext.AgencyDomainName
			p.AgencyName = ext.AgencyName
			p.SourceProfile = ext.SourceProfile
			p.CustomParam = ext.CustomParam
			p.SsoParam = ext.SsoParam
			p.SsoAuth = ext.SsoAuth
			p.AuthType = ext.AuthType
		}
		p.SetConfiguration(c)
		c.Profiles = append(c.Profiles, p)
	}

	return c
}

// ConfigurationToV2 将 configuration 拆分为 V2Config + V2ExtConfig
func ConfigurationToV2(c *configuration) (*V2Config, *V2ExtConfig) {
	cfg := &V2Config{
		ConfigVersion:        "2",
		Crypter:              c.Crypter,
		LocalDea:             c.EncryptAlgorithm,
		Language:             c.Language,
		Offline:              c.Offline,
		Current:              c.CurrentProfile,
		MasterKeySource:      c.MasterKeySource,
		EncryptAlgorithm:     string(c.v2Algorithm),
		MasterPasswordParams: c.MasterPasswordParams,
	}

	extCfg := &V2ExtConfig{
		ConfigVersion: "2",
		AgreePrivacy:  c.AgreePrivacy,
		Warning:       c.Warning,
	}

	for _, p := range c.Profiles {
		vp := V2Profile{
			Name:            p.ProfileName,
			Mode:            string(p.AuthMode),
			AccessKeyId:     p.AccessKeyId,
			SecretAccessKey: p.SecretAccessKey,
			SecurityToken:   p.SecurityToken,
			Region:          p.Region,
			XAuthToken:      p.XAuthToken,
			ExpiresAt:       p.ExpiresAt,
		}
		cfg.Profiles = append(cfg.Profiles, vp)

		ep := V2ExtProfile{
			Name:             p.ProfileName,
			SkipSecureVerify: p.SkipSecureVerify,
			ReadTimeout:      p.ReadTimeout,
			ConnectTimeout:   p.ConnectTimeout,
			RetryCount:       p.RetryCount,
			ProjectId:        p.ProjectId,
			DomainId:         p.DomainId,
			AgencyDomainId:   p.AgencyDomainId,
			AgencyDomainName: p.AgencyDomainName,
			AgencyName:       p.AgencyName,
			SourceProfile:    p.SourceProfile,
			CustomParam:      p.CustomParam,
			SsoParam:         p.SsoParam,
			SsoAuth:          p.SsoAuth,
			AuthType:         p.AuthType,
		}
		extCfg.Profiles = append(extCfg.Profiles, ep)
	}

	return cfg, extCfg
}
