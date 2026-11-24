// Package util
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// RemovePath 删除文件/文件夹
func RemovePath(paths ...string) {
	for _, path := range paths {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			if err = os.RemoveAll(path); err != nil {
				CLIDebug("Failed to delete file. File path: " + path)
			}
		}
	}
}

// RenamePath 重命名文件/文件夹
func RenamePath(oldPath, newPath string) error {
	if _, err := os.Stat(oldPath); err == nil {
		if err = os.Rename(oldPath, newPath); err != nil {
			CLIDebug("Failed to rename file. Current name: " + oldPath)
			return errors.New(GetMessageWithThreeParam(MSG_RENAME_FILE_ERROR, oldPath, newPath, HandleRenameAfterSaveErr(err)))
		}
	}
	return nil
}

// GetFileDirAndName 获取用户输入的文件目录和文件名
func GetFileDirAndName(paramValue string) (string, string, error) {
	paramValue = filepath.FromSlash(paramValue)
	dir := filepath.Dir(paramValue)
	fileName := filepath.Base(paramValue)
	if dir == Separator {
		filePathTemp, err := os.Getwd()
		if err != nil {
			return dir, fileName, UseTagError(GetMessageWithOneParam(MSG_GET_CURRENT_FILE_PATH_ERROR, err.Error()))
		}
		return filePathTemp, fileName, nil
	}
	return dir, fileName, nil
}

// IsPathExist 判断是否存在该路径
func IsPathExist(paths ...string) bool {
	for _, path := range paths {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			if err != nil {
				CLIDebug("Failed to check whether the file path exists.")
			}
			return true
		}
	}
	return false
}

// stdinReader 全局共享的 stdin 缓冲 reader，避免多次创建 reader 导致数据丢失
var stdinReader = bufio.NewReaderSize(os.Stdin, maxInputCommandLen)

// SetStdinReader 替换全局 stdinReader，仅供测试使用，返回替换前的 reader 以便测试结束后还原
func SetStdinReader(r *bufio.Reader) *bufio.Reader {
	oldReader := stdinReader
	stdinReader = r
	return oldReader
}

// ReadUserConfirm 读取用户输入的 y/N
func ReadUserConfirm() (bool, error) {
	paramValueEncrypt, err := ReadPlainTextInput()
	if err != nil {
		return false, UseTagError(GetMessage(MSG_INVALID_PARAMETER))
	}
	return strings.EqualFold(paramValueEncrypt, "y"), nil
}

// ReadPlainTextInput 非匿名方式读取用户输入内容
func ReadPlainTextInput() (string, error) {
	input, _, err := stdinReader.ReadLine()
	if err != nil {
		return NullString, err
	}
	return strings.TrimSpace(string(input)), nil
}

// DownloadRspFileToLocal 下载response中的文件
func DownloadRspFileToLocal(fileName string, reader io.Reader) error {
	dir, objectName, err := GetFileDirAndName(fileName)
	if err != nil {
		return UseTagError(GetMessageWithTwoParam(MSG_RESPONSE_FILE_DOWNLOAD_FAILED, fileName, err.Error()))
	}
	targetPath := filepath.Join(dir, objectName)
	if IsPathExist(targetPath) && !IsMutual {
		ConfirmationWithOutLineWrap(GetMessageWithTwoParam(MSG_FILE_DOWNLOAD_INTERACTIVE_TIPS, dir, objectName))
		var inputFlag bool
		if inputFlag, err = ReadUserConfirm(); err != nil {
			return err
		}
		if !inputFlag {
			Infoln(GetMessage(MSG_FILE_DOWNLOAD_CANCELED_TIPS))
			return nil
		}
	}
	IsMutual = false
	var bodyByte []byte
	if bodyByte, err = io.ReadAll(reader); err != nil {
		return CliTagError(GetMessageWithTwoParam(MSG_RESPONSE_FILE_DOWNLOAD_FAILED, fileName,
			GetMessageWithOneParam(MSG_READ_RESPONSE_FAILED, err.Error())))
	}
	if err = os.WriteFile(targetPath, bodyByte, 0600); err != nil {
		return UseTagError(GetMessageWithTwoParam(MSG_RESPONSE_FILE_DOWNLOAD_FAILED, objectName,
			GetMessageWithTwoParam(MSG_WRITE_FILE_ERROR, targetPath, HandleOpenFileOrWriteFileByNoStatError(err))))
	}
	Infoln(GetMessageWithOneParam(MSG_RESPONSE_FILE_DOWNLOAD_SUCCESS_TIPS, targetPath))
	return nil
}

// MakeDirIfNotExist 当不存在dir时创建一个名为dir的目录
func MakeDirIfNotExist(dirs ...string) error {
	for _, dir := range dirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			// 给当前用户读写执行权限，不给group和other任何权限
			if err = os.MkdirAll(dir, 0700); err != nil {
				return errors.New(GetMessageWithTwoParam(MSG_MAKE_DIR_ERROR, dir, HandleMakeDirError(err)))
			}
		}
	}
	return nil
}

// HandleMakeDirError 根据error的不同提示不同的错误
func HandleMakeDirError(err error) string {
	if os.IsPermission(err) {
		return GetMessage(MSG_FILE_PERMISSION_ERROR)
	}
	if strings.Contains(err.Error(), NoSpaceToWritStr) {
		return GetMessage(MSG_DIR_NO_SPACE_ERROR)
	}
	return err.Error()
}

// ReadMetadataFileWithLock 加锁读取本地metadata文件
func ReadMetadataFileWithLock(filepath string) ([]byte, error) {
	info, err := os.Stat(filepath)
	if err != nil {
		return nil, errors.New(HandleStatErr(err))
	}
	if info.Size() > MaxMetadataFileSize {
		return nil, errors.New(GetMessage(MSG_FILE_OVERSIZE_ERROR))
	}
	return ReadFileWithLock(filepath)
}

// ReadFileWithLock 加锁读取文件
func ReadFileWithLock(filepath string) ([]byte, error) {
	fd, err := os.Open(filepath)
	if err != nil {
		return nil, errors.New(HandleOpenOrReadAfterOsStatErr(err))
	}
	defer fd.Close()

	if err = GetFileLock(fd); err != nil {
		return nil, err
	}
	defer func() {
		if err = ReleaseFileLock(fd); err != nil {
			CLIDebug(GetMessageWithOneParam(MSG_RELEASE_FILE_LOCK_ERROR, err.Error()))
		}
	}()

	var bs []byte
	if bs, err = io.ReadAll(fd); err != nil {
		return nil, errors.New(HandleOpenOrReadAfterOsStatErr(err))
	}
	return bs, nil
}

// HandleStatErr 处理调用os.Stat的错误
func HandleStatErr(err error) string {
	if os.IsPermission(err) {
		return GetMessage(MSG_FILE_PERMISSION_ERROR)
	}
	if os.IsNotExist(err) {
		return GetMessage(MSG_FILE_NOT_EXIST_ERROR)
	}
	return err.Error()
}

// HandleOpenFileOrWriteFileByNoStatError 处理未调用os.Stat,直接为写入而打开文件的错误,如调用:os.OpenFile、os.WriteFile
func HandleOpenFileOrWriteFileByNoStatError(err error) string {
	if os.IsPermission(err) {
		return GetMessage(MSG_FILE_PERMISSION_ERROR)
	}
	if os.IsNotExist(err) {
		// 因所调用方法支持在文件不存在时，自动创建文件，故此错误实际是文件目录不存在
		return GetMessage(MSG_DIR_NOT_EXIST_ERROR)
	}
	if strings.Contains(err.Error(), NoSpaceToWritStr) {
		return GetMessage(MSG_DIR_NO_SPACE_ERROR)
	}
	return err.Error()
}

// HandleWriteOrCopyToOpenFileByNoStatError 处理未调用os.Stat,为写入而打开文件后,写入文件内容时的错误,如调用:xx.Write、xx.WriteString、io.Copy、io.CopyN
func HandleWriteOrCopyToOpenFileByNoStatError(err error) string {
	if os.IsPermission(err) {
		return GetMessage(MSG_FILE_PERMISSION_ERROR)
	}
	if os.IsNotExist(err) {
		return GetMessage(MSG_FILE_NOT_EXIST_ERROR)
	}
	if strings.Contains(err.Error(), NoSpaceToWritStr) {
		return GetMessage(MSG_DIR_NO_SPACE_ERROR)
	}
	return err.Error()
}

// HandleOpenOrReadByNoStatError 处理未调用os.Stat确定文件存在,直接读取文件、为读取而打开文件的错误,如调用:os.Open
func HandleOpenOrReadByNoStatError(err error) string {
	if os.IsPermission(err) {
		return GetMessage(MSG_FILE_PERMISSION_ERROR)
	}
	if os.IsNotExist(err) {
		return GetMessage(MSG_FILE_NOT_EXIST_ERROR)
	}
	return err.Error()
}

// HandleOpenOrReadAfterOsStatErr 处理已调用os.Stat确定文件存在后,读取文件、为读取而打开文件的错误,如调用:os.Open、io.ReadAll、os.ReadFile
func HandleOpenOrReadAfterOsStatErr(err error) string {
	if os.IsPermission(err) {
		return GetMessage(MSG_FILE_PERMISSION_ERROR)
	}
	return err.Error()
}

// HandleRemoveAfterOsStatErr 处理已调用os.Stat确定文件存在后,删除文件的错误,如调用:os.RemoveAll
func HandleRemoveAfterOsStatErr(err error) string {
	if os.IsPermission(err) {
		return GetMessage(MSG_FILE_PERMISSION_ERROR)
	}
	return err.Error()
}

// HandleRenameAfterSaveErr 处理已保存文件到本地后,重命名文件的错误,如调用:os.Rename
func HandleRenameAfterSaveErr(err error) string {
	if os.IsPermission(err) {
		return GetMessage(MSG_FILE_PERMISSION_ERROR)
	}
	return err.Error()
}

// WriteFileWithLock 加锁写入文件
func WriteFileWithLock(filename string, data []byte) error {
	fd, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return errors.New(HandleOpenFileOrWriteFileByNoStatError(err))
	}
	defer fd.Close()

	if err = GetFileLock(fd); err != nil {
		return err
	}
	defer func() {
		if err = ReleaseFileLock(fd); err != nil {
			CLIDebug(GetMessageWithOneParam(MSG_RELEASE_FILE_LOCK_ERROR, err.Error()))
		}
	}()

	var n int
	if n, err = fd.Write(data); err != nil {
		return errors.New(HandleWriteOrCopyToOpenFileByNoStatError(err))
	}
	if n < len(data) {
		return errors.New(GetMessage(MSG_WRITE_CONTENT_TO_FILE_ERROR))
	}
	return nil
}

// CopyFile 拷贝文件
func CopyFile(srcPath, dstPath string) error {
	in, err := os.Open(srcPath)
	if err != nil {
		return errors.New(HandleOpenOrReadByNoStatError(err))
	}
	defer in.Close()
	var info os.FileInfo
	info, err = in.Stat()
	if err != nil {
		return errors.New(HandleStatErr(err))
	}
	var out *os.File
	out, err = os.OpenFile(dstPath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, info.Mode())
	if err != nil {
		return errors.New(HandleOpenFileOrWriteFileByNoStatError(err))
	}
	defer out.Close()
	if _, err = io.Copy(out, in); err != nil {
		return errors.New(HandleWriteOrCopyToOpenFileByNoStatError(err))
	}
	return nil
}

// GetDownloadPath 构建待下载文件的全路径
func GetDownloadPath(dirPath, fileName, fileSuffix string) (string, error) {
	var err error
	if dirPath == NullString {
		dirPath, err = os.Getwd()
		if err != nil {
			return NullString, err
		}
	}
	filePath := joinDirAndFileName(dirPath, fileName, fileSuffix)
	if _, err = os.Stat(filePath); !os.IsNotExist(err) {
		ConfirmationWithOutLineWrap(GetMessageWithTwoParam(MSG_FILE_DOWNLOAD_INTERACTIVE_TIPS, dirPath, filepath.Base(filePath)))
		if inputStr, err := ReadUserConfirm(); err != nil || !inputStr {
			return NullString, err
		}
	}
	return filePath, nil
}

func joinDirAndFileName(dirPath, fileName, fileSuffix string) string {
	now := time.Now().Format(BasicDateFormat)
	return filepath.Join(dirPath, fileName+ParamOnePrefix+now+fileSuffix)
}
