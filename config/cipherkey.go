// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2024. All rights reserved.
package config

import (
	"bytes"
	"encoding/json"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type CipherKey struct {
	CreateTime     int64  `json:"createTime"`
	CryptComponent string `json:"cryptComponent"`
	roots          [4]string
}

func createCipherKey() (CipherKey, error) {
	var ck CipherKey
	rootCipherPath, roots, err := createRootCipher()
	if err != nil {
		return ck, err
	}
	ck.CreateTime = time.Now().Unix()
	ck.CryptComponent = strings.TrimSuffix(rootCipherPath.String(), util.Semicolon)
	ck.roots = roots
	return ck, nil
}

// LoadCipherKey 获取根密匙
func LoadCipherKey() (CipherKey, error) {
	var ck CipherKey
	_, err := os.Stat(common.CipherFilePath)
	if os.IsNotExist(err) {
		ck, err = createCipherKey()
		if err != nil {
			util.CLIDebug("Failed to create configuration file.")
			return ck, err
		}
		if err = saveCipherKey(ck); err != nil {
			util.CLIDebug("Failed to save configuration file.")
			return ck, err
		}
		return ck, nil
	}
	if err = getCipherKeyRoots(common.CipherFilePath, &ck); err != nil {
		return ck, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, err.Error()))
	}
	return ck, nil
}

func getCipherKeyRoots(path string, ck *CipherKey) error {
	cprBytes, err := os.ReadFile(path)
	if err != nil {
		return util.UseTagError(handleCipherFileErr(err))
	}

	err = json.Unmarshal(cprBytes, &ck)
	if err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_FORMAT_DESTROYED_ERROR, util.CliShortName))
	}
	roots, err := readRootKeys(*ck)
	if err != nil {
		util.CLIDebug("Failed to read configuration path.")
		return util.UseTagError(err)
	}
	ck.roots = roots
	return nil
}

// 处理读取cipher文件的错误
func handleCipherFileErr(err error) string {
	if os.IsPermission(err) {
		return util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, common.CipherFilePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
	}
	return util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName)
}

// 读取root文件夹下的密钥对roots字段进行赋值
func readRootKeys(ck CipherKey) ([4]string, error) {
	var roots [4]string
	roots[0] = defaultRootKey

	rootPaths := strings.Split(ck.CryptComponent, util.Semicolon)
	for index := 0; index < len(rootPaths); index++ {
		path := rootPaths[index]
		rootFile := filepath.Join(common.RootFolderPath, path)
		rootKey, err := os.ReadFile(rootFile)
		if err != nil {
			return roots, util.UseTagError(handleReadRootFilesErr(err))
		}
		if len(rootKey) != rootLen {
			return roots, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName))
		}
		roots[index+1] = string(rootKey)
	}
	return roots, nil
}

// 处理读取root目录下文件的错误
func handleReadRootFilesErr(err error) string {
	if os.IsPermission(err) {
		return util.GetMessageWithTwoParam(util.MSG_READ_FOLDER_IN_ROOT_PATH_ERROR, common.RootFolderPath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))
	}
	return util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName)
}

func saveCipherKey(ck CipherKey) error {
	cprBytes, err := util.ToDefaultStyleByte(ck)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessage(util.MSG_FILE_FORMAT_RETRY_ERROR)))
	}
	if err = os.WriteFile(common.CipherFilePath, cprBytes, 0400); err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_WRITE_FILE_ERROR, common.CipherFilePath, util.HandleOpenFileOrWriteFileByNoStatError(err))))
	}
	return nil
}

func createRootCipher() (bytes.Buffer, [4]string, error) {
	// 定义数组,存储四个根秘钥
	var roots [4]string
	var rootCipherPath bytes.Buffer
	_, err := os.Stat(common.RootFolderPath)
	if err == nil {
		err = os.RemoveAll(common.RootFolderPath)
		if err != nil {
			return rootCipherPath, roots, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_CONFIG_DELETE_OLD_COMPONENT_FILE_ERROR, common.RootFolderPath, util.HandleRemoveAfterOsStatErr(err))))
		}
	}
	if err = util.MakeDirIfNotExist(common.RootFolderPath); err != nil {
		return rootCipherPath, roots, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, err.Error()))
	}

	roots[0] = defaultRootKey
	for i := 1; i < len(roots); i++ {
		path, err := util.GenerateRandomData(cipherPathLen)
		if err != nil {
			return rootCipherPath, roots, util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessage(util.MSG_CONFIG_CREATE_COMPONENT_FILE_RETRY_ERROR)))
		}
		rootCipherPath.WriteString(path + util.RefSeparator)
		file, err := util.GenerateRandomData(cipherPathLen)
		if err != nil {
			return rootCipherPath, roots, util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessage(util.MSG_CONFIG_CREATE_COMPONENT_FILE_RETRY_ERROR)))
		}
		rootCipherPath.WriteString(file + util.Semicolon)
		data, err := util.GenerateRandomData(rootLen)
		if err != nil {
			return rootCipherPath, roots, util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessage(util.MSG_CONFIG_CREATE_COMPONENT_FILE_RETRY_ERROR)))
		}
		roots[i] = data
		err = createRootFile(common.RootFolderPath, path, file, data)
		if err != nil {
			return rootCipherPath, roots, err
		}
	}

	return rootCipherPath, roots, nil
}

func createRootFile(parentPath string, dir string, filename string, data string) error {
	path := filepath.Join(parentPath, dir)
	err := util.MakeDirIfNotExist(path)
	if err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, err.Error()))
	}
	if err = os.WriteFile(filepath.Join(path, filename), []byte(data), 0400); err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessageWithTwoParam(util.MSG_WRITE_FOLDER_IN_ROOT_PATH_ERROR, common.RootPath, util.HandleOpenFileOrWriteFileByNoStatError(err))))
	}
	return nil
}

// UpdateCipher 密匙组件超时时更新密匙
func UpdateCipher(conf *Conf) {
	if _, err := os.Stat(common.CipherFilePath); os.IsNotExist(err) {
		return
	}
	var ck CipherKey
	err := getCipherKeyRoots(common.CipherFilePath, &ck)
	if err != nil {
		return
	}
	// 判断密钥组件是否超时
	createTime := ck.CreateTime
	nowTime := time.Now().Unix()
	if nowTime-createTime < updaterDiff {
		return
	}
	util.CLIDebug("Starting to update configuration file…")
	configPathBak := filepath.Join(common.RootPath, configFileBak)
	rootPathBak := filepath.Join(common.RootPath, rootFolderBak)
	cprFilePathBak := filepath.Join(common.RootPath, cipherFileBak)

	// 如果不存在文件config.json，直接更新密钥文件即可
	if _, err := os.Stat(common.ConfigPath); os.IsNotExist(err) {
		// 更新根密钥
		_, err = resetRootKey()
		if err != nil {
			return
		}
		util.RemovePath(rootPathBak, cprFilePathBak)
		return
	}

	// 备份config.json文件内容
	if err = util.CopyFile(common.ConfigPath, configPathBak); err != nil {
		util.CLIDebug("Failed to copy configuration file. Cause: " + err.Error())
		return
	}
	defer safeDeleteFile(configPathBak)

	// 如果存在文件config.json，先进行解密再重新生成密钥文件
	if conf.GetErr == nil {
		// 更新根密钥
		_, err = resetRootKey()
		if err != nil {
			return
		}
		defer util.RemovePath(rootPathBak, cprFilePathBak)

		if err = saveConfiguration(conf.Configuration); err != nil {
			util.CLIDebug(err.Error())
			rollback()
			return
		}
	}
}

func rollback() {
	configPathBak := filepath.Join(common.RootPath, configFileBak)
	rootFolderPathBak := filepath.Join(common.RootPath, rootFolderBak)
	cprFilePathBak := filepath.Join(common.RootPath, cipherFileBak)

	removeConfigFiles()
	_ = util.RenamePath(configPathBak, common.ConfigPath)
	_ = util.RenamePath(rootFolderPathBak, common.RootFolderPath)
	_ = util.RenamePath(cprFilePathBak, common.CipherFilePath)
}

func resetRootKey() (CipherKey, error) {
	var ck CipherKey
	rfBak := filepath.Join(common.RootPath, rootFolderBak)
	err := os.Rename(common.RootFolderPath, rfBak)
	if err != nil {
		util.CLIDebug("Failed to rename file path. Current name: root")
		return ck, err
	}

	cfBak := filepath.Join(common.RootPath, cipherFileBak)
	err = os.Rename(common.CipherFilePath, cfBak)
	if err != nil {
		util.CLIDebug("Failed to rename file. Current name: cipher.json")
		util.RemovePath(common.RootFolderPath)
		_ = util.RenamePath(rfBak, common.RootFolderPath)
		return ck, err
	}

	ck, err = LoadCipherKey()
	if err != nil {
		util.RemovePath(common.RootFolderPath, common.CipherFilePath)
		_ = util.RenamePath(rfBak, common.RootFolderPath)
		_ = util.RenamePath(cfBak, common.CipherFilePath)
	}
	return ck, err
}
