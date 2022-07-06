// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "bufio"
    "fmt"
    "io"
    "io/ioutil"
    "os"
    "path/filepath"
    "strings"
)

// 删除文件/文件夹
func RemovePath(paths ...string) {
    for _, path := range paths {
        if _, err := os.Stat(path); !os.IsNotExist(err) {
            err := os.RemoveAll(path)
            if err != nil {
                CLIDebug("Failed to delete file. File path: " + path)
            }
        }
    }
}

// 重命名文件/文件夹
func RenamePath(oldPath, newPath string) {
    if _, err := os.Stat(oldPath); err == nil {
        if err := os.Rename(oldPath, newPath); err != nil {
            CLIDebug("Failed to rename file. Current name: " + oldPath)
        }
    }
}

// 获取文件目录和文件名
func GetFileDirAndName(paramValue string) (string, string, error) {
    paramValue = filepath.FromSlash(paramValue)
    dir := filepath.Dir(paramValue)
    fileName := filepath.Base(paramValue)
    if dir == Separator {
        filePathTemp, err := os.Getwd()
        if err != nil {
            return dir, fileName, fmt.Errorf(GetMessageWithOneParam(MSG_GET_CURRENT_FILE_PATH_ERROR, err.Error()))
        }
        return filePathTemp, fileName, nil
    }
    return dir, fileName, nil
}

// 判断是否存在该路径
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

// 读取用户输入的 y/N
func ReadUserConfirm() (bool, error) {
    paramValueEncrypt, err := ReadPlainTextInput()
    if err != nil {
        return false, err
    }
    return strings.EqualFold(paramValueEncrypt, "y"), nil
}

// 非匿名方式读取用户输入内容
func ReadPlainTextInput() (string, error) {
    reader := bufio.NewReaderSize(os.Stdin, maxInputCommandLen)
    input, _, err := reader.ReadLine()
    if err != nil {
        return NullString, err
    }
    return strings.TrimSpace(string(input)), nil
}

// 下载response中的文件
func DownloadFileToLocal(fileName string, reader io.Reader) error {
    dir, objectName, err := GetFileDirAndName(fileName)
    if err != nil {
        return UseTagError(err)
    }
    targetPath := filepath.Join(dir, objectName)
    if IsPathExist(targetPath) && !IsMutual {
        WarnWithOutLineWrap(GetMessageWithOneParam(MSG_TEMPLATE_DOWNLOAD_INTERACTIVE_TIP, objectName))
        inputStr, err := ReadUserConfirm()
        if err != nil {
            return UseTagError(GetMessage(MSG_INVALID_PARAMETER))
        }
        if !inputStr {
            Warnln(GetMessage(MSG_FILE_DOWNLOAD_CANCEL_TIP))
            return nil
        }
    }
    IsMutual = false
    bodyByte, err := ioutil.ReadAll(reader)
    if err != nil {
        return CliTagError(GetMessageWithOneParam(MSG_READ_RESPONSE_FAILED, err.Error()))
    }
    err = ioutil.WriteFile(targetPath, bodyByte, 0600)
    if err = HandleDownloadFile(err, dir); err == nil {
        Infoln(GetMessageWithOneParam(MSG_RESPONSE_FILE_DOWNLOAD_SUCCESS_TIP, targetPath))
        return nil
    }
    return err
}

// 处理文件保存到本地时的错误
func HandleDownloadFile(err error, dir string) error {
    if err == nil {
        return nil
    }
    if os.IsPermission(err) {
        return UseTagError(GetMessageWithOneParam(MSG_SAVE_FILE_DIR_PERMISSION_ERROR, dir))
    }
    if os.IsNotExist(err) {
        return UseTagError(GetMessageWithOneParam(MSG_SAVE_FILE_DIR_NOT_EXIST_ERROR, dir))
    }
    if strings.Contains(err.Error(), NoSpaceToWritStr) {
        return UseTagError(GetMessageWithOneParam(MSG_SAVE_FILE_DIR_NO_SPACE_ERROR, dir))
    }
    return UseTagError(GetMessageWithOneParam(MSG_SAVE_FILE_FAILED, err.Error()))
}
