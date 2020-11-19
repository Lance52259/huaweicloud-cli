// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "archive/tar"
    "archive/zip"
    "compress/gzip"
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "github.com/inconshreveable/go-update"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "os"
    "runtime"
    "strings"
    "time"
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
            // 判断文档文件大小
            if int64(rf.UncompressedSize64) > util.MaxUpdateFileSize {
                return fmt.Errorf(util.GetMessage(util.MSG_UPDATE_RESPONSE_FAILED_ERROR, config.Language))
            }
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
            // 判断可执行文件大小
            if int64(rf.UncompressedSize64) > util.MaxUploadFileSize {
                return fmt.Errorf(util.GetMessage(util.MSG_UPDATE_RESPONSE_FAILED_ERROR, config.Language))
            }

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
        return err
    }

    defer func() {
        err := reader.Close()
        if err != nil {
            util.Errorln(err)
        }
    }()

    if len(reader.File) != 3 {
        return fmt.Errorf(util.GetMessage(util.MSG_UPDATE_RESPONSE_FAILED_ERROR, config.Language))
    }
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
            util.Errorln(err)
        }
    }()

    gr, err := gzip.NewReader(srcFile)
    if err != nil {
        return err
    }
    defer func() {
        if err := gr.Close(); err != nil {
            util.Errorln(err)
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
        return nil, err
    }

    body, err := ioutil.ReadAll(response.Body)
    if err != nil {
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
        return util.NullString, err
    }

    return strings.Split(string(body), config.OneSpaceStr)[0], nil
}

func calShaValue(body []byte) (string, error) {
    h := sha256.New()
    _, err := h.Write(body)
    if err != nil {
        return util.NullString, err
    }
    calValue := hex.EncodeToString(h.Sum(nil))

    return calValue, nil
}

// 升级前校验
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
        util.CLIDebug("Failed to verify file integrity.")
        return fmt.Errorf(util.GetMessage(util.MSG_UPDATE_FAILED_ERROR, config.Language))
    }

    return nil
}

// cli工具升级：校验sha256文件，替换为最新cli工具
func upgrade() (err error) {
    systemType, fileType, contentType := getUpdateParam()
    var fileName string
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        fileName = "huaweicloud-cli-" + systemType + config.ParamOnePrefix + runtime.GOARCH + config.ParamOnePrefix + meta.EnvType + util.Separator + fileType
    } else {
        fileName = "huaweicloud-cli-" + systemType + config.ParamOnePrefix + runtime.GOARCH + util.Separator + fileType
    }
    url := config.DepositoryUrl + "latest/" + fileName
    body, err := sendUpdateRequest(url, contentType)
    if err != nil {
        err = fmt.Errorf(util.GetMessage(util.MSG_UPDATE_REQUEST_FAILED_ERROR, config.Language))
        return
    }

    err = checkShaValue(body, url+".sha256")
    if err != nil {
        return
    }

    err = ioutil.WriteFile(fileName, body, 0644)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(util.GetMessage(util.MSG_UPDATE_FAILED_PERMISSION_ERROR, config.Language))
        }
        if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
            return fmt.Errorf(util.GetMessage(util.MSG_UPDATE_FAILED_NO_SPACE_ERROR, config.Language))
        }
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_WRITE_ERROR, config.Language, err.Error()))
    }
    if fileType == "zip" {
        err = decompressZipFile(fileName)
    } else if fileType == "tar.gz" {
        err = decompressTargzFile(fileName)
    } else {
        util.CLIDebug("Unsupport format.")
        err = fmt.Errorf(util.GetMessage(util.MSG_UPDATE_FAILED_ERROR, config.Language))
    }

    // 删除压缩包
    _ = os.Remove(fileName)

    // CLOUD IDE场景下移动除hcloud之外的文件到用户目录下
    homePath := util.GetHomePath()
    if !util.IsWindows() && config.CheckCloudShell() && util.CliHome == homePath+"/bin" {
        renameErr := os.Rename(util.CliHome+refSeparator+"README.md", homePath+refSeparator+"README.md")
        if renameErr != nil {
            util.CLIDebug("Failed to remove README file.")
        }
        renameErr = os.Rename(util.CliHome+refSeparator+"OpenSourceSoftwareNotice.doc", homePath+refSeparator+"OpenSourceSoftwareNotice.doc")
        if renameErr != nil {
            util.CLIDebug("Failed to remove OpenSourceSoftwareNotice file.")
        }
    }

    return err
}

// 交互式判断是否需要升级
func isNeedUpdate() bool {
    var inputStr string
    util.Warnln(util.GetMessage(util.MSG_UPDATE_STATEMENT, config.Language))
    if _, err := fmt.Scanln(&inputStr); err != nil {
        util.Errorln(err)
        return false
    }

    if strings.EqualFold(inputStr, config.Yes) {
        return true
    }

    util.Errorln(fmt.Errorf(util.GetMessage(util.MSG_UPDATE_USER_DISAGREE, config.Language)))
    return false
}

// cli工具版本更新
func updateCli(singleCmd []string) {
    util.CLIDebug(fmt.Sprintf("DepositoryUrl=%v", config.DepositoryUrl))
    util.CLIDebug(fmt.Sprintf("cliHome=%v", util.CliHome))
    util.CLIDebug(fmt.Sprintf("cliFilePath=%v", util.CliFileAbsPath))
    operation := singleCmd[1]
    description := util.GetMessage(util.MSG_UPDATE_USAGE_TIP, config.Language)

    if util.IsHelp(singleCmd) {
        config.SingleCmdHelpWithoutParam(operation, description)
        return
    }

    if len(singleCmd) > 2 {
        util.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, config.Language, singleCmd[2]))
        config.SingleCmdHelpWithoutParam(operation, description)
        return
    }

    if !config.IsMutual && !isNeedUpdate() {
        return
    }

    config.IsMutual = false
    TimeoutMap[config.ReadTimeout] = config.MaxReadTimeout * time.Second
    TimeoutMap[config.ConnectTimeout] = config.MaxConnectTimeout * time.Second
    // 校验版本，最新版本时返回“当前版本已是最新版本”，否则更新
    isLatest, version := isLatestVersion()
    if isLatest {
        util.Warnln(util.GetMessageWithOneParam(util.MSG_THE_LATEST_VERSION_TIP, config.Language, version))
        return
    }

    err := upgrade()
    if err != nil {
        util.Errorln(util.GetMessage(util.MSG_UPDATE_FAILED_ERROR, config.Language), err.Error())
        return
    }
    util.Infoln(util.GetMessage(util.MSG_UPDATE_SUCCESS, config.Language))
}

// 判断当前工具是否是最新版本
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
        util.Errorln(fmt.Errorf(util.GetMessage(util.MSG_UPDATE_REQUEST_FAILED_ERROR, config.Language)))
        return false, util.NullString
    }
    version := strings.ReplaceAll(string(body), util.NewlineSeparator, util.NullString)
    version = strings.ReplaceAll(version, "\r", util.NullString)
    util.CLIDebug(fmt.Sprintf("CurrentVersion = %v ,  ToUpdateVersion = %v", config.GetVersion(), version))
    return strings.EqualFold(config.GetVersion(), version), version
}
