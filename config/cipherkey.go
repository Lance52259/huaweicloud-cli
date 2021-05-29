// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package config

import (
    "encoding/json"
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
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
    var cipherKey CipherKey
    rootCipherPath, roots, err := createRootCipher()
    if err != nil {
        return cipherKey, err
    }
    cipherKey.CreateTime = time.Now().Unix()
    cipherKey.CryptComponent = rootCipherPath
    cipherKey.roots = roots
    return cipherKey, nil

}

// 获取根密匙
func LoadCipherKey() (CipherKey, error) {
    var cipherKey CipherKey

    cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)

    if _, err := os.Stat(cipherPath); os.IsNotExist(err) {
        cipherKey, err = createCipherKey()
        if err != nil {
            util.CLIDebug("Failed to create the configuration file.")
            return cipherKey, err
        }
        err := saveCipherKey(cipherKey)
        if err != nil {
            util.CLIDebug("Failed to save the configuration file.")
            return cipherKey, err
        }

        return cipherKey, nil
    }

    cipherBytes, err := ioutil.ReadFile(cipherPath)
    if err != nil {
        if os.IsPermission(err) {
            return cipherKey, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_OTHER_FILE_PERMISSION_ERROR, meta.GetRootPath()))
        }
        return cipherKey, util.UseError.FormatError(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }

    err = json.Unmarshal(cipherBytes, &cipherKey)
    if err != nil {
        return cipherKey, util.UseError.FormatError(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_FORMAT_DESTROYED_ERROR))
    }
    roots, err := readRootKeys(cipherKey)
    if err != nil {
        util.CLIDebug("Failed to read the configuration path.")
        return cipherKey, err
    }
    cipherKey.roots = roots
    return cipherKey, nil
}

func getCipherKey() (CipherKey, error) {
    var cipherKey CipherKey

    cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)
    if _, err := os.Stat(cipherPath); err != nil {
        if os.IsPermission(err) {
            return cipherKey, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_OTHER_FILE_DIR_PERMISSION_ERROR, meta.GetRootPath()))
        }
        return cipherKey, util.UseError.FormatError(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR))
    }

    cipherBytes, err := ioutil.ReadFile(cipherPath)
    if err != nil {
        if os.IsPermission(err) {
            return cipherKey, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_OTHER_FILE_PERMISSION_ERROR, meta.GetRootPath()))
        }
        return cipherKey, util.UseError.FormatError(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
    }

    err = json.Unmarshal(cipherBytes, &cipherKey)
    if err != nil {
        return cipherKey, util.UseError.FormatError(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_FORMAT_DESTROYED_ERROR))
    }
    roots, err := readRootKeys(cipherKey)
    if err != nil {
        return cipherKey, err
    }
    cipherKey.roots = roots
    return cipherKey, nil
}

// 读取root文件夹下的密钥对roots字段进行赋值
func readRootKeys(cipherKey CipherKey) ([4]string, error) {
    var roots [4]string
    roots[0] = DefaultRootKey

    rootPaths := strings.Split(cipherKey.CryptComponent, util.Semicolon)
    for index := 0; index < len(rootPaths); index++ {
        path := rootPaths[index]
        rootFile := filepath.Join(meta.GetRootPath(), cipherRoot, path)
        rootKey, err := ioutil.ReadFile(rootFile)
        if err != nil {
            if os.IsPermission(err) {
                return roots, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_OTHER_FILE_PERMISSION_ERROR, meta.GetRootPath()))
            }
            return roots, util.UseError.FormatError(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR))
        }
        if len(rootKey) != RootLen {
            return roots, util.UseError.FormatError(util.GetMessage(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR))
        }
        roots[index+1] = string(rootKey)
    }
    return roots, nil
}

func saveCipherKey(cipherKey CipherKey) error {
    cipherBytes, err := json.MarshalIndent(cipherKey, util.NullString, util.Tabs)
    if err != nil {
        util.CliLogError(fmt.Sprint(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_FORMAT_ERROR)))
        return util.CliError.FormatError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_FORMAT_ERROR))
    }
    path := filepath.Join(meta.GetRootPath(), cipherFile)
    return writeConfigureFileToLocal(path, cipherBytes, 0400)
}

func createRootCipher() (string, [4]string, error) {
    parentPath := filepath.Join(meta.GetRootPath(), cipherRoot)
    var roots [4]string
    _, err := os.Stat(parentPath)
    if err == nil {
        err = os.RemoveAll(parentPath)
        if err != nil {
            if os.IsPermission(err) {
                return util.NullString, roots, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_PERMISSION_ERROR, meta.GetRootPath()))
            }
            return util.NullString, roots, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_CONFIG_CONFIGURATION_DIR_DELETE_ERROR, err.Error()))
        }
    }
    if err = util.MakeDirIfNotExist(parentPath); err != nil {
        return util.NullString, roots, util.UseError.FormatError(err)
    }

    roots[0] = DefaultRootKey
    var rootCipherPath string
    for i := 1; i < len(roots); i++ {
        path, err := util.GenerateRandomData(cipherPathLen)
        if err != nil {
            util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_COMPONENT_ERROR)))
            return util.NullString, roots, util.CliError.FormatError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_COMPONENT_ERROR))
        }
        rootCipherPath += path + util.RefSeparator
        file, err := util.GenerateRandomData(cipherPathLen)
        if err != nil {
            util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_COMPONENT_ERROR)))
            return util.NullString, roots, util.CliError.FormatError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_COMPONENT_ERROR))
        }
        rootCipherPath += file + util.Semicolon
        data, err := util.GenerateRandomData(RootLen)
        if err != nil {
            util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_COMPONENT_ERROR)))
            return util.NullString, roots, util.CliError.FormatError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_COMPONENT_ERROR))
        }
        roots[i] = data
        err = createRootFile(parentPath, path, file, data)
        if err != nil {
            return util.NullString, roots, err
        }
    }

    return rootCipherPath[:len(rootCipherPath)-1], roots, nil
}

func createRootFile(parentPath string, dir string, filename string, data string) error {
    path := filepath.Join(parentPath, dir)
    if err := util.MakeDirIfNotExist(path); err != nil {
        return util.UseError.FormatError(err)
    }
    fileName := filepath.Join(path, filename)
    return writeConfigureFileToLocal(fileName, []byte(data), 0400)
}

// 密匙组件超时时更新密匙
func UpdateCipher() {
    cipherPath := filepath.Join(meta.GetRootPath(), cipherFile)
    if _, err := os.Stat(cipherPath); os.IsNotExist(err) {
        return
    }

    // 判断密钥组件是否超时
    cipherKey, err := getCipherKey()
    if err != nil {
        return
    }

    createTime := cipherKey.CreateTime
    nowTime := time.Now().Unix()
    if nowTime-createTime < UpdaterDiff {
        return
    }
    util.CLIDebug("Starting to update the configuration file…")
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    configPathBak := filepath.Join(meta.GetRootPath(), configFileBak)

    rootPathBak := filepath.Join(meta.GetRootPath(), cipherRootBak)
    cipherFilePathBak := filepath.Join(meta.GetRootPath(), cipherFileBak)

    // 如果不存在文件config.json，直接更新密钥文件即可
    if _, err := os.Stat(configPath); os.IsNotExist(err) {
        // 更新根密钥
        _, err = resetRootKey()
        if err != nil {
            return
        }
        util.RemovePath(rootPathBak, cipherFilePathBak)
        return
    }

    // 备份config.json文件内容
    if err = util.CopyFile(configPath, configPathBak); err != nil {
        util.CLIDebug("Failed to copy the configuration file: " + err.Error())
        return
    }
    defer util.RemovePath(configPathBak)

    // 如果存在文件config.json，先进行解密再重新生成密钥文件
    configuration, err := GetConfiguration()
    if err == nil {
        // 更新根密钥
        _, err = resetRootKey()
        if err != nil {
            return
        }
        defer util.RemovePath(rootPathBak, cipherFilePathBak)

        if err = saveConfiguration(configuration); err != nil {
            util.CLIDebug(err.Error())
            rollback()
            return
        }
    }
}

func rollback() {
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    configPathBak := filepath.Join(meta.GetRootPath(), configFileBak)

    rootPath := filepath.Join(meta.GetRootPath(), cipherRoot)
    rootPathBak := filepath.Join(meta.GetRootPath(), cipherRootBak)

    cipherFilePath := filepath.Join(meta.GetRootPath(), cipherFile)
    cipherFilePathBak := filepath.Join(meta.GetRootPath(), cipherFileBak)

    util.RemovePath(configPath)
    util.RenamePath(configPathBak, configPath)
    util.RemovePath(rootPath)
    util.RenamePath(rootPathBak, rootPath)
    util.RemovePath(cipherFilePath)
    util.RenamePath(cipherFilePathBak, cipherFilePath)
}

func resetRootKey() (CipherKey, error) {
    var cipherKey CipherKey
    rootPath := filepath.Join(meta.GetRootPath(), cipherRoot)
    rootPathBak := filepath.Join(meta.GetRootPath(), cipherRootBak)
    err := os.Rename(rootPath, rootPathBak)
    if err != nil {
        util.CLIDebug("Failed to rename the file named " + cipherRoot)
        return cipherKey, err
    }

    cipherFilePath := filepath.Join(meta.GetRootPath(), cipherFile)
    cipherFilePathBak := filepath.Join(meta.GetRootPath(), cipherFileBak)
    err = os.Rename(cipherFilePath, cipherFilePathBak)
    if err != nil {
        util.CLIDebug("Failed to rename the file named " + cipherFile)
        util.RemovePath(rootPath)
        util.RenamePath(rootPathBak, rootPath)
        return cipherKey, err
    }

    cipherKey, err = LoadCipherKey()
    if err != nil {
        util.RemovePath(rootPath)
        util.RenamePath(rootPathBak, rootPath)
        util.RemovePath(cipherFilePath)
        util.RenamePath(cipherFilePathBak, cipherFilePath)
    }
    return cipherKey, err
}
