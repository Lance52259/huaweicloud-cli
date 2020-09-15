package config

import (
    "encoding/json"
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "os"
    "strings"
    "time"
)

const (
    separator = "/"
    semicolon = ";"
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
        util.CLIDebug("cipherkey.resetRootKey create cipherkey failed")
        return cipherKey, err
    }
    cipherKey.CreateTime = time.Now().Unix()
    cipherKey.CryptComponent = rootCipherPath
    cipherKey.roots = roots
    return cipherKey, nil

}

func LoadCipherKey() (CipherKey, error) {
    var cipherKey CipherKey

    cipherPath := meta.GetRootPath() + cipherFile

    if _, err := os.Stat(cipherPath); os.IsNotExist(err) {
        cipherKey, err = createCipherKey()
        if err != nil {
            util.CLIDebug("cipherkey.loadCipherKey create cipher file failed")
            return cipherKey, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
        }
        err := saveCipherKey(cipherKey)
        if err != nil {
            util.CLIDebug("cipherkey.loadCipherKey save cipher file failed")
            return cipherKey, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
        }

        return cipherKey, nil
    }

    cipherBytes, err := ioutil.ReadFile(cipherPath)
    if err != nil {
        util.CLIDebug("cipherkey.loadCipherKey read cipher file failed")
        return cipherKey, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
    }

    err = json.Unmarshal(cipherBytes, &cipherKey)
    if err != nil {
        return cipherKey, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
    }
    roots, err := readRootKeys(cipherKey)
    if err != nil {
        util.CLIDebug("cipherkey.loadCipherKey read root keys failed")
        return cipherKey, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
    }
    cipherKey.roots = roots
    return cipherKey, nil
}

func getCipherKey() (CipherKey, error) {
    var cipherKey CipherKey

    cipherPath := meta.GetRootPath() + cipherFile
    if _, err := os.Stat(cipherPath); os.IsNotExist(err) {
        util.CLIDebug("cipherkey.getCipherKey cipher file not exist")
        return cipherKey, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
    }

    cipherBytes, err := ioutil.ReadFile(cipherPath)
    if err != nil {
        util.CLIDebug("cipherkey.getCipherKey read cipher file failed")
        return cipherKey, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
    }

    err = json.Unmarshal(cipherBytes, &cipherKey)
    if err != nil {
        util.CLIDebug("cipherkey.getCipherKey read cipher file failed")
        return cipherKey, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
    }
    roots, err := readRootKeys(cipherKey)
    if err != nil {
        util.CLIDebug("cipherkey.getCipherKey read root keys failed")
        return cipherKey, fmt.Errorf(util.GetMessage(util.MSG_CONFIG_CONFIGURATION_LOAD_ERROR, Language))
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

func saveCipherKey(cipherKey CipherKey) (err error) {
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
    path1 := util.GenerateRandomData(8)
    rootCipherPath = path1 + separator
    file1 := util.GenerateRandomData(8)
    rootCipherPath += file1 + semicolon
    path2 := util.GenerateRandomData(8)
    rootCipherPath += path2 + separator
    file2 := util.GenerateRandomData(8)
    rootCipherPath += file2 + semicolon
    path3 := util.GenerateRandomData(8)
    rootCipherPath += path3 + separator
    file3 := util.GenerateRandomData(8)
    rootCipherPath += file3

    data := util.GenerateRandomData(RootLen)
    roots[1] = data
    err = createRootFile(parentPath, path1, file1, data)
    if err != nil {
        return NullString, roots, err
    }
    data = util.GenerateRandomData(RootLen)
    roots[2] = data
    err = createRootFile(parentPath, path2, file2, data)
    if err != nil {
        return NullString, roots, err
    }
    data = util.GenerateRandomData(RootLen)
    roots[3] = data
    err = createRootFile(parentPath, path3, file3, data)
    if err != nil {
        return NullString, roots, err
    }

    return rootCipherPath, roots, nil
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
            util.CLIDebug("cipherkey.Updatecipher save config.json failed")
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
        util.CLIDebug("cipherkey.resetRootKey load cipherkey failed")
        return cipherKey, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOTEXIST_ERROR, Language, rootPath))
    }
    return cipherKey, nil
}
