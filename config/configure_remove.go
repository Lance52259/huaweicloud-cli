// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package config

import (
	"crypto/rand"
	"io"
	"os"
	"strings"

	"hwcloudcli/common"
	"hwcloudcli/securekey"
	"hwcloudcli/util"
)

type contentWriter interface {
	writeContent(file *os.File, size int) error
}

type fixedContentWriter struct {
	content string
}

type randomContentWriter struct{}

func writeContentToFile(cw contentWriter, filepath string) {
	info, err := os.Stat(filepath)
	if err != nil {
		return
	}
	fileSize := info.Size()
	targetFile, err := os.OpenFile(filepath, os.O_WRONLY|os.O_TRUNC, info.Mode())
	if err != nil {
		return
	}
	defer targetFile.Close()
	if _, err = targetFile.Seek(0, io.SeekStart); err != nil {
		return
	}
	// 分次写入，每次写入1KB大小的内容
	blockSize := 1024
	count := int(fileSize) / blockSize
	for i := 0; i < count; i++ {
		if err = cw.writeContent(targetFile, blockSize); err != nil {
			return
		}
	}
	remains := int(fileSize) % blockSize
	if remains > 0 {
		if err = cw.writeContent(targetFile, remains); err != nil {
			return
		}
	}
}

func (w fixedContentWriter) writeContent(file *os.File, size int) error {
	_, err := file.Write([]byte(strings.Repeat(w.content, size)))
	return err
}

func (w randomContentWriter) writeContent(file *os.File, size int) error {
	block := make([]byte, size)
	_, err := rand.Read(block)
	if err == nil {
		_, err = file.Write(block)
	}
	return err
}

func safeDeleteFile(filepath string) {
	writeContentToFile(fixedContentWriter{content: "0"}, filepath)
	writeContentToFile(fixedContentWriter{content: "1"}, filepath)
	writeContentToFile(randomContentWriter{}, filepath)
	util.RemovePath(filepath)
}

func removeConfigFiles() {
	safeDeleteFile(common.ConfigPath)
	safeDeleteFile(common.ConfigExtPath)
	cleanupV2Keychain()
	cleanupV1LegacyFiles()
}

func cleanupV2Keychain() {
	cleanupV2KeychainWithBackend(&securekey.DefaultKeychainBackend{})
}

// CleanupV2Keychain 删除 keychain 中的 V2 MasterKey 条目
func CleanupV2Keychain() {
	cleanupV2Keychain()
}

func cleanupV2KeychainWithBackend(backend securekey.KeychainBackend) {
	mgr := securekey.NewMasterKeyManager(backend)
	if err := mgr.Delete(); err != nil {
		util.CLIDebug("Keychain cleanup: " + err.Error())
	}
}

func cleanupV1LegacyFiles() {
	safeDeleteFile(common.V1CipherFilePath)
	if err := os.RemoveAll(common.V1RootFolderPath); err != nil {
		util.CLIDebug("Failed to remove V1 legacy directory: " + err.Error())
	}
}
