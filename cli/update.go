// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "archive/tar"
    "archive/zip"
    "compress/gzip"
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "net/http"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strconv"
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
            // 保存在本地
            var w *os.File
            w, err = os.Create(filepath.Join(util.CliHome, rf.Name))
            if err != nil {
                return err
            }
            _, err = io.Copy(w, r)
        } else {
            err = fileUpdate(r, fileMode, util.CliFileAbsPath)
        }
        closeErr := r.Close()
        if err != nil || closeErr != nil {
            return err
        }
    }
    return nil
}

// 二进制文件进行升级
func fileUpdate(fileContent io.Reader, targetFileMode os.FileMode, targetFilePath string) error {
    cliDir := filepath.Dir(targetFilePath)
    cliName := filepath.Base(targetFilePath)
    newCliPath := filepath.Join(cliDir, fmt.Sprintf(".%s.new", cliName))
    cliFile, err := os.OpenFile(newCliPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, targetFileMode)
    if err != nil {
        return err
    }
    _, err = io.Copy(cliFile, fileContent)
    cliFile.Close()
    if err != nil {
        return err
    }

    oldCliPath := filepath.Join(cliDir, fmt.Sprintf(".%s.old", cliName))
    _ = os.Remove(oldCliPath)
    // 备份文件
    if err = os.Rename(targetFilePath, oldCliPath); err != nil {
        return err
    }

    if err = os.Rename(newCliPath, targetFilePath); err != nil {
        if rollbackErr := os.Rename(oldCliPath, targetFilePath); rollbackErr != nil {
            return rollbackErr
        }
        return err
    }

    if os.Remove(oldCliPath) != nil {
        if util.IsWindows() {
            command := exec.Command(util.CliFileAbsPath)
            if command.Start() != nil {
                util.CliLogWarning(util.GetMessage(util.MSG_UPDATE_DELETE_OLD_HCLOUD_FAILED))
            }
        } else {
            util.CliLogWarning(util.GetMessage(util.MSG_UPDATE_DELETE_OLD_HCLOUD_FAILED))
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
            util.CliError.Errorln(err)
        }
    }()

    return getNewCliFileFromZip(reader, fileMode)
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
            w, err := os.Create(filepath.Join(util.CliHome, heard.Name))
            if err != nil {
                return err
            }
            _, err = io.Copy(w, tr)
            if err != nil {
                return err
            }
        } else {
            if err = fileUpdate(tr, fileMode, util.CliFileAbsPath); err != nil {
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
            util.CliError.Errorln(err)
        }
    }()

    gr, err := gzip.NewReader(srcFile)
    if err != nil {
        return err
    }
    defer func() {
        if err := gr.Close(); err != nil {
            util.CliError.Errorln(err)
        }
    }()

    return getNewCliFileFromGzip(gr, fileMode)
}

func sendUpdateRequest(url string, contentType string, step updateStep) ([]byte, error) {
    messageStr, ok := updateErrorPrefix[step]
    if !ok {
        messageStr = util.MSG_UPDATE_FAILED_ERROR
    }
    request, err := http.NewRequest(util.GetMethod, url, nil)
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(messageStr, err.Error()))
    }

    request.URL.Scheme = tagHttps
    request.Header.Add(contentTypeKey, contentType)
    response, err := sendRequest(request, -1)
    if err != nil {
        if err.Error() == fmt.Sprint(util.UseError, util.GetMessage(util.MSG_READ_TIMEOUT_TIP)) {
            return nil, util.CliError.FormatError(util.GetMessageWithOneParam(messageStr, "read timeout."))
        }
        return nil, err
    }

    body, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(messageStr, err.Error()))
    }

    defer func() {
        if response != nil {
            _ = response.Body.Close()
        }
    }()

    if !util.IsSuccess(response.StatusCode) {
        return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(messageStr, "api response status code: "+strconv.Itoa(response.StatusCode)))
    }

    return body, nil
}

func getShaValue(url, contentType string) (string, error) {
    body, err := sendUpdateRequest(url, contentType, checkSha)
    if err != nil {
        return util.NullString, err
    }

    return strings.Split(string(body), util.OneSpaceStr)[0], nil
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
    util.CLIDebug("Checking HCloud CLI integrity…")
    shaValue, err := getShaValue(url, tagApplicationJson)
    if err != nil {
        return err
    }

    calValue, err := calShaValue(body)
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_UPDATE_GET_SHA_VALUE_ERROR, err.Error()))
    }

    if calValue != shaValue {
        return util.CliError.FormatError(util.GetMessage(util.MSG_CHECK_SHA256_VALUE_TIP))
    }

    return nil
}

// cli工具升级：校验sha256文件，替换为最新cli工具
func upgrade() error {
    systemType, fileType, contentType := getUpdateParam()
    fileName := "huaweicloud-cli-" + systemType + util.ParamOnePrefix + runtime.GOARCH + util.Separator + fileType
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        fileName = "huaweicloud-cli-" + systemType + util.ParamOnePrefix + runtime.GOARCH + util.ParamOnePrefix + meta.EnvType + util.Separator + fileType
    }
    url := config.DepositoryUrl + "latest/" + fileName
    util.CLIDebug("Downloading new HCloud CLI version…")
    body, err := sendUpdateRequest(url, contentType, downloadTool)
    if err != nil {
        util.CliLogError(err)
        return err
    }

    if err = checkShaValue(body, url+".sha256"); err != nil {
        util.CliLogError(err)
        return err
    }

    tempPath, err := writeNewHcloudTool(body, fileName)
    if err != nil {
        return err
    }

    if fileType == "zip" {
        err = decompressZipFile(tempPath)
    } else if fileType == "tar.gz" {
        err = decompressTargzFile(tempPath)
    } else {
        err = fmt.Errorf(util.GetMessage(util.MSG_UPDATE_RESPONSE_FAILED_ERROR))
        util.CliLogError(fmt.Sprint(util.CliError, util.GetMessage(util.MSG_UPDATE_RESPONSE_FAILED_ERROR)))
    }

    if err != nil {
        err = util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error()))
    }
    moveFileToUserPath()
    // 删除压缩包
    _ = os.Remove(tempPath)
    _ = os.Remove(filepath.Dir(tempPath))
    return err
}

// CLOUD IDE场景下移动除hcloud之外的文件到用户目录下
func moveFileToUserPath() {
    homePath, _ := util.GetHomePath()
    if !util.IsWindows() && util.CheckCloudShell() && util.CliHome == filepath.Join(homePath, "bin") {
        renameErr := os.Rename(filepath.Join(util.CliHome, "README.md"), filepath.Join(homePath, "README.md"))
        if renameErr != nil {
            util.CLIDebug("Failed to move README file to the user path.")
        }
        renameErr = os.Rename(filepath.Join(util.CliHome, "OpenSourceSoftwareNotice.md"), filepath.Join(homePath, "OpenSourceSoftwareNotice.md"))
        if renameErr != nil {
            util.CLIDebug("Failed to move OpenSourceSoftwareNotice file to the user path.")
        }
    }
}

// 下载压缩包至临时目录
func writeNewHcloudTool(body []byte, fileName string) (string, error) {
    randomString, err := util.GenerateRandomData(12)
    if err != nil {
        randomString = util.HCloud
    }
    tempDir := filepath.Join(os.TempDir(), randomString)
    if err = os.MkdirAll(tempDir, 0755); err != nil {
        tempDir = os.TempDir()
    }
    tempPath := filepath.Join(tempDir, fileName)
    err = ioutil.WriteFile(tempPath, body, 0644)
    if err != nil {
        _ = os.Remove(tempDir)
        if os.IsPermission(err) {
            return util.NullString, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_PERMISSION_ERROR, tempDir))
        }
        if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
            return util.NullString, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_NO_SPACE_ERROR, tempDir))
        }
        return util.NullString, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_WRITE_ERROR, err.Error()))
    }
    return tempPath, nil
}

// 交互式判断是否需要升级
func isNeedUpdate() bool {
    util.WarnWithOutLineWrap(util.GetMessage(util.MSG_UPDATE_STATEMENT))
    inputStr, err := config.ReadUserConfirm()
    if err != nil {
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error()))
        return false
    }

    if inputStr {
        return true
    }

    util.Warnln(util.GetMessage(util.MSG_UPDATE_USER_DISAGREE))
    return false
}

// cli工具版本更新
func updateCli(ctx *Context) {
    if ctx.command == nil {
        return
    }
    util.CLIDebug("DepositoryUrl is " + config.DepositoryUrl)
    util.CLIDebug("CliHome is " + util.CliHome)
    util.CLIDebug("CliFilePath is " + util.CliFileAbsPath)
    if checkUpdateCmdParam(ctx) {
        return
    }
    // 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
    if err := checkTimeoutParams(ctx); err != nil {
        util.Errorln(err)
        return
    }
    // 校验版本,最新版本时返回“当前版本已是最新版本”,否则更新
    isLatest, err := isLatestVersion()
    if err != nil {
        util.Errorln(err)
        util.CliLogError(err)
        return
    }
    if isLatest {
        util.Warnln(util.GetMessageWithOneParam(util.MSG_THE_LATEST_VERSION_TIP, config.GetVersion()))
        util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_THE_LATEST_VERSION_TIP, config.GetVersion()))
        return
    }

    if !config.IsMutual && !isNeedUpdate() {
        return
    }
    config.IsMutual = false

    if err = upgrade(); err != nil {
        util.Errorln(err)
        return
    }
    util.Infoln(util.GetMessage(util.MSG_UPDATE_SUCCESS))
    util.CliLogInfo(util.GetMessage(util.MSG_UPDATE_SUCCESS))
    if util.InteractiveMode {
        util.Warnln(util.GetMessage(util.MSG_UPGRADE_SUCCESS_IN_INTERACTIVE_MODE_TIPS))
        util.CliLogWarning(util.GetMessage(util.MSG_UPGRADE_SUCCESS_IN_INTERACTIVE_MODE_TIPS))
        os.Exit(0)
    }
}

// 判断当前工具是否是最新版本
func isLatestVersion() (bool, error) {
    version, err := getLatestVersion()
    if err != nil {
        return false, err
    }
    util.CLIDebug(fmt.Sprintf("Current version: %v, Latest version: %v", config.GetVersion(), version))
    return strings.EqualFold(config.GetVersion(), version), nil
}

func getLatestVersion() (string, error) {
    var version string
    url := config.DepositoryUrl + "latest/version.txt"
    contentType := "application/gzip"
    if util.IsWindows() {
        contentType = "application/zip"
    }

    util.CLIDebug("Checking current HCloud CLI version…")
    body, err := sendUpdateRequest(url, contentType, checkVersion)
    if nil != err {
        return version, err
    }
    version = strings.ReplaceAll(string(body), util.NewlineSeparator, util.NullString)
    version = strings.ReplaceAll(version, "\r", util.NullString)
    return version, nil
}

func promptUpdate() {
    if !util.InteractiveMode && isAlreadyTimeOut(promptUpdateTag) {
        tempReadTimeout := config.TimeoutMap[config.ReadTimeout]
        tempConnectTimeout := config.TimeoutMap[config.ConnectTimeout]
        config.TimeoutMap[config.ReadTimeout] = time.Second
        config.TimeoutMap[config.ConnectTimeout] = 500 * time.Millisecond
        if latestVersion, err := getLatestVersion(); err == nil {
            if !strings.EqualFold(config.GetVersion(), latestVersion) {
                util.Warnln(util.GetMessageWithOneParam(util.MSG_CAN_UPDATE_TIP, latestVersion))
            }
            saveTimeRecord(promptUpdateTag)
        }
        config.TimeoutMap[config.ReadTimeout] = tempReadTimeout
        config.TimeoutMap[config.ConnectTimeout] = tempConnectTimeout
    }
}

func checkUpdateCmdParam(ctx *Context) bool {
    if ctx.command.isHelp {
        updateOperationHelp(ctx)
        return true
    }
    if ctx.command.operation != util.NullString {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, ctx.command.operation))
        updateOperationHelp(ctx)
        return true
    }
    if err := getParamMapAndCheck(ctx); err != nil {
        util.Errorln(err)
        updateOperationHelp(ctx)
        return true
    }
    return false
}

// update命令的帮助信息
func updateOperationHelp(ctx *Context) {
    config.ShowCliInfo(ctx.Write)
    fmt.Fprintf(ctx.Write, "%s%s\n", config.Operation, config.Colon)
    util.NoteWrite(ctx.Write, util.SpaceStr+updateOperate)
    desc := config.Description + config.Colon
    tip := util.SpaceStr + util.GetMessage(util.MSG_UPDATE_USAGE_TIP)
    usage := config.Usage + config.Colon
    command := "hcloud update [--cli-profile=profileName --cli-skip-secure-verify=false]"
    param := config.Params + config.Colon
    fmt.Fprintf(ctx.Write, "\n%s\n%s\n\n%s\n%s\n\n%s\n", desc, tip, usage, command, param)
    for _, param := range config.UpdateParamForCheck {
        if standardParamWithCli, ok := config.ReservedParamLib[param]; ok {
            param = standardParamWithCli
        }
        if util.IsElemInSlice(param, config.IntTypeParamForHelp) {
            util.WritePrint(ctx.Write, "  --%v\n    optional    int       %v\n", param, util.GetMessage(config.ReservedParamOptions[param]))
        } else if util.IsElemInSlice(param, config.BooleanTypeParamForHelp) {
            util.WritePrint(ctx.Write, "  --%v\n    optional    bool      %v\n", param, util.GetMessage(config.ReservedParamOptions[param]))
        } else {
            util.WritePrint(ctx.Write, "  --%v\n    optional    string    %v\n", param, util.GetMessage(config.ReservedParamOptions[param]))
        }
    }
}
