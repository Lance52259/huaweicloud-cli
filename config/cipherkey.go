/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
package config

import (
    "encoding/json"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "os"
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

    cipherPath := meta.GetRootPath() + cipherFile

    if _, err := os.Stat(cipherPath); os.IsNotExist(err) {
        cipherKey, err = createCipherKey()
        if err != nil {
            util.CLIDebug("cli.loadFiles create config file failed")
            return cipherKey, err
        }
        err := saveCipherKey(cipherKey)
        if err != nil {
            util.CLIDebug("cli.loadFiles save config file failed")
            return cipherKey, err
        }

        return cipherKey, nil
    }

    cipherBytes, err := ioutil.ReadFile(cipherPath)
    if err != nil {
        util.CLIDebug("cli.loadFiles read config file failed")
        return cipherKey, err
    }

    err = json.Unmarshal(cipherBytes, &cipherKey)
    if err != nil {
        return cipherKey, err
    }
    roots, err := readRootKeys(cipherKey)
    if err != nil {
        util.CLIDebug("cli.loadFiles read config path failed")
        return cipherKey, err
    }
    cipherKey.roots = roots
    return cipherKey, nil
}

func getCipherKey() (CipherKey, error) {
    var cipherKey CipherKey

    cipherPath := meta.GetRootPath() + cipherFile
    if _, err := os.Stat(cipherPath); os.IsNotExist(err) {
        util.CLIDebug("cli.getFiles config file not exist")
        return cipherKey, err
    }

    cipherBytes, err := ioutil.ReadFile(cipherPath)
    if err != nil {
        util.CLIDebug("cli.getFiles read config file failed")
        return cipherKey, err
    }

    err = json.Unmarshal(cipherBytes, &cipherKey)
    if err != nil {
        util.CLIDebug("cli.getFiles parser config file failed")
        return cipherKey, err
    }
    roots, err := readRootKeys(cipherKey)
    if err != nil {
        util.CLIDebug("cli.getFiles read config path failed")
        return cipherKey, err
    }
    cipherKey.roots = roots
    return cipherKey, nil
}

// 读取root文件夹下的密钥对roots字段进行赋值
func readRootKeys(cipherKey CipherKey) ([4]string, error) {
    var roots [4]string
    roots[0] = DefaultRootKey

    rootPaths := strings.Split(cipherKey.CryptComponent, semicolon)
    for index := 0; index < len(rootPaths); index++ {
        path := rootPaths[index]
        rootFile := meta.GetRootPath() + cipherRoot + separator + path
        rootKey, err := ioutil.ReadFile(rootFile)
        if err != nil {
            return roots, err
        }
        roots[index+1] = string(rootKey)
    }
    return roots, nil
}

func saveCipherKey(cipherKey CipherKey) error {
    cipherBytes, err := json.MarshalIndent(cipherKey, NullString, "\t")
    if err != nil {
        return err
    }
    path := meta.GetRootPath() + cipherFile
    err = ioutil.WriteFile(path, cipherBytes, 0600)
    if err != nil {
        return err
    }
    return nil
}

func createRootCipher() (string, [4]string, error) {
    parentPath := meta.GetRootPath() + cipherRoot
    var roots [4]string
    _, err := os.Stat(parentPath)
    if err == nil {
        err = os.RemoveAll(parentPath)
        if err != nil {
            return NullString, roots, err
        }
    }
    if err = os.Mkdir(parentPath, 0777); err != nil {
        return NullString, roots, err
    }

    roots[0] = DefaultRootKey
    var rootCipherPath string
    for i := 1; i < len(roots); i++ {
        path, err := util.GenerateRandomData(cipherPathLen)
        if err != nil {
            return NullString, roots, err
        }
        rootCipherPath += path + separator
        file, err := util.GenerateRandomData(cipherPathLen)
        if err != nil {
            return NullString, roots, err
        }
        rootCipherPath += file + semicolon
        data, err := util.GenerateRandomData(RootLen)
        if err != nil {
            return NullString, roots, err
        }
        roots[i] = data
        err = createRootFile(parentPath, path, file, data)
        if err != nil {
            return NullString, roots, err
        }
    }

    return rootCipherPath[:len(rootCipherPath)-1], roots, nil
}

func createRootFile(parentPath string, dir string, filename string, data string) error {
    path := parentPath + separator + dir
    err := os.Mkdir(path, 0777)
    if err != nil {
        return err
    }
    fileName := path + separator + filename
    fp, err := os.Create(fileName)
    if err != nil {
        return err
    }
    defer fp.Close()
    return write(fp, data)
}

func write(fp *os.File, data string) error {
    _, err := fp.WriteString(data)
    if err != nil {
        return err
    }
    err = fp.Sync()
    if err != nil {
        return err
    }
    return nil
}

// 密匙组件超时时更新密匙
func UpdateCipher() {
    cipherPath := meta.GetRootPath() + cipherFile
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

    configPath := meta.GetRootPath() + configFile
    configPathBak := meta.GetRootPath() + configFileBak

    rootPathBak := meta.GetRootPath() + cipherRootBak
    cipherFilePathBak := meta.GetRootPath() + cipherFileBak

    // 如果存在文件config.json，先进行解密再重新生成密钥文件cipher.json
    if _, err := os.Stat(configPath); os.IsNotExist(err) {
        // 更新根密钥
        _, err = resetRootKey()
        if err != nil {
            return
        }
        defer util.RemovePath(rootPathBak, cipherFilePathBak)
        return
    }
    // 备份config.json文件内容
    _, err = util.CopyFile(configPathBak, configPath)
    if err != nil {
        return
    }
    defer util.RemovePath(configPathBak)
    configuration, err := GetConfiguration()

    if err == nil {
        // 更新根密钥
        _, err = resetRootKey()
        if err != nil {
            return
        }
        defer util.RemovePath(rootPathBak, cipherFilePathBak)

        if err = saveConfiguration(configuration); err != nil {
            util.CLIDebug("cli.UpdateFiles save config file failed")
            rollback()
            return
        }
    }
}

func rollback() {
    configPath := meta.GetRootPath() + configFile
    configPathBak := meta.GetRootPath() + configFileBak

    rootPath := meta.GetRootPath() + cipherRoot
    rootPathBak := meta.GetRootPath() + cipherRootBak

    cipherFilePath := meta.GetRootPath() + cipherFile
    cipherFilePathBak := meta.GetRootPath() + cipherFileBak

    util.RemovePath(configPath)
    util.RenamePath(configPathBak, configPath)
    util.RemovePath(rootPath)
    util.RenamePath(rootPathBak, rootPath)
    util.RemovePath(cipherFilePath)
    util.RenamePath(cipherFilePathBak, cipherFilePath)
}

func resetRootKey() (CipherKey, error) {
    var cipherKey CipherKey
    rootPath := meta.GetRootPath() + cipherRoot
    rootPathTemp := meta.GetRootPath() + cipherRootBak
    err := os.Rename(rootPath, rootPathTemp)
    if err != nil {
        return cipherKey, err
    }

    cipherFilePath := meta.GetRootPath() + cipherFile
    cipherFilePathTemp := meta.GetRootPath() + cipherFileBak
    err = os.Rename(cipherFilePath, cipherFilePathTemp)
    if err != nil {
        util.RemovePath(rootPath)
        util.RenamePath(rootPathTemp, rootPath)
        return cipherKey, err
    }

    cipherKey, err = LoadCipherKey()
    if err != nil {
        util.RemovePath(rootPath)
        util.RenamePath(rootPathTemp, rootPath)
        util.RemovePath(cipherFilePath)
        util.RenamePath(cipherFilePathTemp, cipherFilePath)
        return cipherKey, err
    }
    return cipherKey, nil
}
