package cli

import (
    "archive/tar"
    "archive/zip"
    "compress/gzip"
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "github.com/gookit/color"
    "github.com/inconshreveable/go-update"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "os"
    "runtime"
    "strings"
)

func getUpdateParam() (systemType string, fileType string, contentType string) {
    if util.IsWindows() {
        systemType = "windows"
        fileType = "zip"
        contentType = "application/zip"
    } else if util.IsMacOS() {
        systemType = "mac"
        fileType = "tar.gz"
        contentType = "application/gzip"
    } else {
        systemType = "linux"
        fileType = "tar.gz"
        contentType = "application/gzip"
    }
    return
}

func getFileMode(file string) os.FileMode {
    fileInfo, err := os.Stat(file)
    if err != nil {
        return os.FileMode(0755)
    }

    return fileInfo.Mode()
}

func getNewCliFileFromZip(reader *zip.ReadCloser, fileMode os.FileMode) error {
    for _, rf := range reader.File {
        r, err := rf.Open()
        if err != nil {
            return err
        }
        // 如果是.doc结尾的开源软件使用声明 或者是.md结尾的用户使用说明则解压到 命令行安装目录
        if strings.HasSuffix(rf.Name, ".doc") || strings.HasSuffix(rf.Name, ".md") {
            // 保存在本地
            w, err := os.Create(util.CliHome + string(os.PathSeparator) + rf.Name)
            if err != nil {
                return err
            }
            _, err = io.Copy(w, r)
            e := r.Close()
            if err != nil || e != nil {
                return err
            }
        } else {
            // 二进制文件 进行升级
            var opt update.Options
            opt.TargetPath = util.CliFileAbsPath
            opt.TargetMode = fileMode
            err = update.Apply(r, opt)
            e := r.Close()
            if err != nil || e != nil {
                return err
            }

        }
    }
    return nil
}

func decompressZipFile(zipFileName string) error {
    fileMode := getFileMode(util.CliFileAbsPath)
    reader, err := zip.OpenReader(zipFileName)
    if err != nil {
        color.Red.Println(err)
        return err
    }

    defer func() {
        err := reader.Close()
        if err != nil {
            color.Red.Println(err)
        }
    }()

    err = getNewCliFileFromZip(reader, fileMode)
    if err != nil {
        return err
    }

    return nil
}

func getNewCliFileFromGzip(gr *gzip.Reader, fileMode os.FileMode) error {
    tr := tar.NewReader(gr)
    for {
        heard, err := tr.Next()
        if err != nil && err == io.EOF {
            break
        } else if err != nil {
            return err
        }
        // 如果是.doc结尾的开源软件使用声明 或者是.md结尾的用户使用说明则解压到 命令行安装目录
        if strings.HasSuffix(heard.Name, ".doc") || strings.HasSuffix(heard.Name, ".md") {
            // 保存在本地
            w, err := os.Create(util.CliHome + string(os.PathSeparator) + heard.Name)
            if err != nil {
                return err
            }
            _, err = io.Copy(w, tr)
            if err != nil {
                return err
            }
        } else {
            // 二进制文件 进行升级
            var opt update.Options
            opt.TargetPath = util.CliFileAbsPath
            opt.TargetMode = fileMode
            err = update.Apply(tr, opt)
            if err != nil {
                return err
            }
        }
    }

    return nil
}

func decompressTargzFile(fileName string) error {
    fileMode := getFileMode(util.CliFileAbsPath)
    srcFile, err := os.Open(fileName)
    if err != nil {
        return err
    }
    defer func() {
        if err := srcFile.Close(); err != nil {
            color.Red.Println(err)
        }
    }()

    gr, err := gzip.NewReader(srcFile)
    if err != nil {
        return err
    }
    defer func() {
        if err := gr.Close(); err != nil {
            color.Red.Println(err)
        }
    }()

    err = getNewCliFileFromGzip(gr, fileMode)
    if err != nil {
        return err
    }

    return nil
}

func sendUpdateRequest(url string, contentType string) ([]byte, error) {
    response, err := restInvokeApi(url, getMethod, contentType)
    if err != nil {
        color.Red.Println(err)
        return nil, err
    }

    body, err := ioutil.ReadAll(response.Body)
    if err != nil {
        color.Red.Println(err)
        return nil, err
    }

    defer func() {
        if response != nil {
            _ = response.Body.Close()
        }
    }()

    if !isSuccess(response.StatusCode) {
        fmt.Println(response.StatusCode)
        return nil, fmt.Errorf(util.GetMessage(util.MSG_UPDATE_REQUEST_FAILED_ERROR, config.Language))
    }

    return body, nil
}

func getShaValue(url, contentType string) (string, error) {
    body, err := sendUpdateRequest(url, contentType)
    if err != nil {
        return config.NullString, err
    }

    return strings.Split(string(body), config.OneSpaceStr)[0], nil
}

func calShaValue(body []byte) (string, error) {
    h := sha256.New()
    _, err := h.Write(body)
    if err != nil {
        return config.NullString, err
    }
    calValue := hex.EncodeToString(h.Sum(nil))

    return calValue, nil
}

func checkShaValue(body []byte, url string) error {
    shaValue, err := getShaValue(url, tagApplicationJson)
    if err != nil {
        return err
    }

    calValue, err := calShaValue(body)
    if err != nil {
        return err
    }

    if calValue != shaValue {
        util.CLIDebug("sha256 verification failed")
        return fmt.Errorf(util.GetMessage(util.MSG_UPDATE_FAILED_ERROR, config.Language))
    }

    return nil
}

func upgrade(cmd string) (err error) {
    systemType, fileType, contentType := getUpdateParam()
    var fileName string
    if strings.EqualFold(meta.EnvType, "beta") {
        fileName = "huaweicloud-cli-" + systemType + config.ParamOnePrefix + runtime.GOARCH + config.ParamOnePrefix + meta.EnvType + config.Separator + fileType
    } else {
        fileName = "huaweicloud-cli-" + systemType + config.ParamOnePrefix + runtime.GOARCH + config.Separator + fileType
    }
    url := config.DepositoryUrl + "latest/" + fileName
    body, err := sendUpdateRequest(url, contentType)
    if err != nil {
        fmt.Println(err.Error())
        return
    }

    err = checkShaValue(body, url+".sha256")
    if err != nil {
        return
    }

    err = ioutil.WriteFile(fileName, body, 0644)
    if err != nil {
        return
    }
    if fileType == "zip" {
        err = decompressZipFile(fileName)
    } else if fileType == "tar.gz" {
        err = decompressTargzFile(fileName)
    } else {
        util.CLIDebug("unsupport format")
        err = fmt.Errorf(util.GetMessage(util.MSG_UPDATE_FAILED_ERROR, config.Language))
    }

    // 删除压缩包
    _ = os.Remove(fileName)

    // CLOUD IDE场景下移动除hcloud之外的文件到用户目录下
    homePath := util.GetHomePath()
    if !util.IsWindows() && config.CheckCloudShell() && util.CliHome == homePath+"/bin" {
        renameErr := os.Rename(util.CliHome+refSeparator+"README.md", homePath+refSeparator+"README.md")
        if renameErr != nil {
            util.CLIDebug("remove README failed")
        }
        renameErr = os.Rename(util.CliHome+refSeparator+"OpenSourceSoftwareNotice.doc", homePath+refSeparator+"OpenSourceSoftwareNotice.doc")
        if renameErr != nil {
            util.CLIDebug("remove OpenSourceSoftwareNotice failed")
        }
    }

    return err
}

func checkUpgradeParam(singleCmd []string) error {
    operation := singleCmd[1]
    description := util.GetMessage(util.MSG_UPDATE_USAGE_TIP, config.Language)

    if util.IsHelp(singleCmd) {
        config.SingleCmdHelpWithoutParam(operation, description)
        return fmt.Errorf("this is help")
    }

    if len(singleCmd) != 2 {
        fmt.Println(util.GetMessage1(util.MSG_PARAM_INVALID_ERROR, config.Language, singleCmd[2]))
        config.SingleCmdHelpWithoutParam(operation, description)
        return fmt.Errorf("param error")
    }

    return nil
}

func upgradeStatement() error {
    var inputStr string
    fmt.Println(util.GetMessage(util.MSG_UPDATE_STATEMENT, config.Language))
    _, err := fmt.Scanln(&inputStr)
    if err != nil {
        color.Red.Println(err)
        return err
    }

    if strings.EqualFold(inputStr, config.Yes) {
        return nil
    }

    return fmt.Errorf(util.GetMessage(util.MSG_UPDATE_USER_DISAGREE, config.Language))
}

func checkUpgrade(singleCmd []string) {
    util.CLIDebug(fmt.Sprintf("DepositoryUrl=%v", config.DepositoryUrl))
    util.CLIDebug(fmt.Sprintf("cliHome=%v", util.CliHome))
    util.CLIDebug(fmt.Sprintf("cliFilePath=%v", util.CliFileAbsPath))
    err := checkUpgradeParam(singleCmd)
    if err != nil {
        return
    }

    if !config.IsMutual {
        err = upgradeStatement()
        if err != nil {
            return
        }
    }

    config.IsMutual = false
    // 校验版本，最新版本时返回“当前版本已是最新版本”，否则更新
    isLatest, version := isLatestVersion()
    if isLatest {
        fmt.Println(util.GetMessage1(util.MSG_THE_LATEST_VERSION_TIP, config.Language, version))
        return
    }

    err = upgrade(singleCmd[0])
    if err != nil {
        _ = util.RecordCommand(singleCmd, config.Failed)
        fmt.Println(util.GetMessage(util.MSG_UPDATE_FAILED_ERROR, config.Language), err.Error())
        return
    }
    _ = util.RecordCommand(singleCmd, config.Success)
    fmt.Println(util.GetMessage(util.MSG_UPDATE_SUCCESS, config.Language))
}

func isLatestVersion() (bool, string) {
    url := config.DepositoryUrl + "latest/version.txt"
    var contentType string
    if util.IsWindows() {
        contentType = "application/zip"
    } else {
        contentType = "application/gzip"
    }
    body, err := sendUpdateRequest(url, contentType)
    if nil != err {
        color.Red.Println(err)
        return false, config.NullString
    }
    version := strings.ReplaceAll(string(body), util.NewlineSeparator, config.NullString)
    version = strings.ReplaceAll(version, "\r", config.NullString)
    util.CLIDebug(fmt.Sprintf("currentVersion = %v   toUpdateVersion = %v", config.GetVersion(), version))
    return strings.EqualFold(config.GetVersion(), version), version
}
