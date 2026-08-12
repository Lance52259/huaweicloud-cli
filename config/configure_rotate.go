// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"

	"hwcloudcli/crypto/v2"
	"hwcloudcli/securekey"
	"hwcloudcli/util"
)

// RotateKey 密钥轮转入口：重新生成 CryptKey 并用 MasterKey 重新封装，
// 所有凭据用新 CryptKey 重新加密。MasterKey 不变。
func RotateKey(conf *Conf) {
	if conf.GetErr != nil || conf.Configuration == nil {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(
			util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
		return
	}
	if !conf.Configuration.isV2Active() {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_V2_ROTATE_KEY_NOT_V2)))
		return
	}

	masterKeyMgr := securekey.NewMasterKeyManager(&securekey.DefaultKeychainBackend{})
	if err := rotateKeyWithMgr(conf.Configuration, masterKeyMgr); err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(
			util.MSG_V2_ROTATE_KEY_FAILED, err.Error())))
		return
	}

	util.CliLogInfoAndInfoln(util.GetMessage(util.MSG_V2_ROTATE_KEY_SUCCESS))
}

// rotateKeyWithMgr 核心轮转逻辑，接受可注入的 MasterKeyManager 以支持测试
func rotateKeyWithMgr(c *configuration, mgr *securekey.MasterKeyManager) error {
	masterKey, err := getMasterKeyForRotation(c, mgr)
	if err != nil {
		return err
	}
	defer util.ClearByteMemory(masterKey)

	return rotateCryptKey(c, masterKey)
}

// getMasterKeyForRotation 根据 MasterKeySource 获取 MasterKey 明文并验证正确性
func getMasterKeyForRotation(c *configuration, mgr *securekey.MasterKeyManager) ([]byte, error) {
	source := c.MasterKeySource

	if source == securekey.MasterKeySourceKeyring {
		masterKey, err := mgr.LoadFromKeychain()
		if err != nil {
			return nil, err
		}
		if err := verifyMasterKey(c, masterKey); err != nil {
			util.ClearByteMemory(masterKey)
			return nil, fmt.Errorf("%w: %v", ErrV2CrypterBroken, err)
		}
		return masterKey, nil
	}

	if source != securekey.MasterKeySourceMasterPassword {
		return nil, errors.New("unsupported masterKeySource: " + source)
	}

	if c.MasterPasswordParams == nil {
		return nil, errors.New("masterPasswordParams is missing in config")
	}

	if !util.InteractiveMode {
		return nil, errors.New(util.GetMessage(util.MSG_V2_ROTATE_KEY_PASSWORD_REQUIRED))
	}

	const maxRetries = 3
	for attempt := 0; attempt < maxRetries; attempt++ {
		password, err := readMasterPasswordFunc()
		if err != nil {
			return nil, err
		}

		argonParams := &securekey.Argon2idParams{
			Salt:    c.MasterPasswordParams.Salt,
			Time:    c.MasterPasswordParams.Time,
			Memory:  c.MasterPasswordParams.Memory,
			Threads: c.MasterPasswordParams.Threads,
		}
		masterKey, err := mgr.LoadFromPassword(password, argonParams)
		util.ClearByteMemory(password)
		if err != nil {
			return nil, err
		}

		if err := verifyMasterKey(c, masterKey); err != nil {
			util.ClearByteMemory(masterKey)
			if attempt < maxRetries-1 {
				remaining := strconv.Itoa(maxRetries - attempt - 1)
				util.Errorln(util.GetMessageWithOneParam(util.MSG_V2_MASTER_PASSWORD_WRONG, remaining))
				continue
			}
			return nil, fmt.Errorf("%w: %v", ErrV2CrypterBroken, err)
		}
		return masterKey, nil
	}
	return nil, ErrV2CrypterBroken
}

// verifyMasterKey 用当前 crypter 验证 MasterKey 是否正确
func verifyMasterKey(c *configuration, masterKey []byte) error {
	sealedCryptKey, err := base64.StdEncoding.DecodeString(c.Crypter)
	if err != nil {
		return err
	}
	var cryptKey []byte
	defer util.ClearByteMemory(cryptKey)
	cryptKey, err = v2.OpenCryptKey(sealedCryptKey, masterKey)
	return err
}

// rotateCryptKey 执行实际的密钥轮转
func rotateCryptKey(c *configuration, masterKey []byte) error {
	algorithm := c.v2Algorithm
	oldCryptKey := c.v2CryptKey
	defer util.ClearByteMemory(oldCryptKey)

	newCryptKey, err := v2.GenerateCryptKey(algorithm)
	if err != nil {
		return err
	}
	sealedCryptKey, err := v2.SealCryptKey(newCryptKey, masterKey)
	if err != nil {
		util.ClearByteMemory(newCryptKey)
		return err
	}

	if err := c.decryptProfiles(); err != nil {
		util.ClearByteMemory(newCryptKey)
		return err
	}

	c.setV2Config(newCryptKey, algorithm)

	if err := c.reEncryptProfiles(); err != nil {
		rollbackCryptKey := make([]byte, len(oldCryptKey))
		copy(rollbackCryptKey, oldCryptKey)
		c.setV2Config(rollbackCryptKey, algorithm)
		if reErr := c.reEncryptProfiles(); reErr != nil {
			util.CLIDebug("Failed to rollback after rotate failure: " + reErr.Error())
		}
		return err
	}

	oldCrypter := c.Crypter
	c.Crypter = base64.StdEncoding.EncodeToString(sealedCryptKey)
	if err := saveConfiguration(c); err != nil {
		c.Crypter = oldCrypter
		rollbackCryptKey := make([]byte, len(oldCryptKey))
		copy(rollbackCryptKey, oldCryptKey)
		c.setV2Config(rollbackCryptKey, algorithm)
		if reErr := c.reEncryptProfiles(); reErr != nil {
			util.CLIDebug("Failed to rollback after save failure: " + reErr.Error())
		}
		return err
	}

	return nil
}
