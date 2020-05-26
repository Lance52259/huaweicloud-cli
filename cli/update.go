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
        if nil != err {
                return os.FileMode(0755)
        }

        return fileInfo.Mode()
}

func getNewCliFileFromZip(reader *zip.ReadCloser, fileMode os.FileMode) error {
        for _, rf := range reader.File {
                r, err := rf.Open()
                if nil != err {
                        return err
                }
                //如果是.doc结尾的开源软件使用声明 或者是.md结尾的用户使用说明则解压到 命令行安装目录
                if strings.HasSuffix(rf.Name, ".doc") || strings.HasSuffix(rf.Name, ".md") {
                        //保存在本地
                        w, err := os.Create(util.CliHome + string(os.PathSeparator) + rf.Name)
                        if err != nil {
                                return err
                        }
                        _, err = io.Copy(w, r)
                        e := r.Close()
                        if nil != err || nil != e {
                                return err
                        }
                } else {
                        //二进制文件 进行升级
                        var opt update.Options
                        opt.TargetPath = util.CliFileAbsPath
                        opt.TargetMode = fileMode
                        err = update.Apply(r, opt)
                        e := r.Close()
                        if nil != err || nil != e {
                                return err
                        }

                }
        }
        return nil
}

func decompressZipFile(zipFileName string) error {
        fileMode := getFileMode(util.CliFileAbsPath)
        reader, err := zip.OpenReader(zipFileName)
        if nil != err {
                fmt.Println(err)
                return err
        }

        defer func() {
                err := reader.Close()
                if nil != err {
                        fmt.Println(err)
                }
        }()

        err = getNewCliFileFromZip(reader, fileMode)
        if nil != err {
                return err
        }

        return nil
}

func getNewCliFileFromGzip(gr *gzip.Reader, fileMode os.FileMode) error {
        tr := tar.NewReader(gr)
        for {
                heard, err := tr.Next()
                if nil != err && io.EOF == err {
                        break
                } else if nil != err {
                        return err
                }
                //如果是.doc结尾的开源软件使用声明 或者是.md结尾的用户使用说明则解压到 命令行安装目录
                if strings.HasSuffix(heard.Name, ".doc") || strings.HasSuffix(heard.Name, ".md") {
                        //保存在本地
                        w, err := os.Create(util.CliHome + string(os.PathSeparator) + heard.Name)
                        if err != nil {
                                return err
                        }
                        _, err = io.Copy(w, tr)
                        if nil != err {
                                return err
                        }
                } else {
                        //二进制文件 进行升级
                        var opt update.Options
                        opt.TargetPath = util.CliFileAbsPath
                        opt.TargetMode = fileMode
                        err = update.Apply(tr, opt)
                        if nil != err {
                                return err
                        }
                }
        }

        return nil
}

func decompressTargzFile(fileName string) error {
        fileMode := getFileMode(util.CliFileAbsPath)
        srcFile, err := os.Open(fileName)
        if nil != err {
                return err
        }
        defer func() {
                if err := srcFile.Close(); nil != err {
                        fmt.Println(err)
                }
        }()

        gr, err := gzip.NewReader(srcFile)
        if nil != err {
                return err
        }
        defer func() {
                if err := gr.Close(); nil != err {
                        fmt.Println(err)
                }
        }()

        err = getNewCliFileFromGzip(gr, fileMode)
        if nil != err {
                return err
        }

        return nil
}

func sendUpdateRequest(url string, contentType string) ([]byte, error) {
        response, err := restInvokeApi(url, "GET", contentType)
        if nil != err {
                fmt.Println(err)
                return nil, err
        }

        body, err := ioutil.ReadAll(response.Body)
        if err != nil {
                fmt.Println(err)
                return nil, err
        }

        defer func() {
                if nil != response {
                        _ = response.Body.Close()
                }
        }()

        if !isSuccess(response.StatusCode) {
                fmt.Println(response.StatusCode)
                return nil, fmt.Errorf(util.GetMessage(util.MSG_UPDATE_REQUEST_FAILED_ERROR,config.Language))
        }

        return body, nil
}

func getShaValue(url, contentType string) (string, error) {
        body, err := sendUpdateRequest(url, contentType)
        if nil != err {
                return "", err
        }

        return strings.Split(string(body), " ")[0], nil
}

func calShaValue(body []byte) (string, error) {
        h := sha256.New()
        _, err := h.Write(body)
        if nil != err {
                return "", err
        }
        calValue := hex.EncodeToString(h.Sum(nil))

        return calValue, nil
}

func checkShaValue(body []byte, url string) error {
        shaValue, err := getShaValue(url, "application/json")
        if nil != err {
                return err
        }

        calValue, err := calShaValue(body)
        if nil != err {
                return err
        }

        if calValue != shaValue {
                util.CLIDebug("sha256 verification failed")
                return fmt.Errorf(util.GetMessage(util.MSG_UPDATE_FAILED_ERROR,config.Language))
        }

        return nil
}

func upgrade(cmd string) (err error) {
        systemType, fileType, contentType := getUpdateParam()
        fileName := "huaweicloud-cli-" + systemType + "-" + runtime.GOARCH + config.Separator + fileType
        url := config.DepositoryUrl + "latest/" + fileName

        body, err := sendUpdateRequest(url, contentType)
        if nil != err {
                fmt.Println(err.Error())
                return
        }

        err = checkShaValue(body, url+".sha256")
        if nil != err {
                return err
        }

        err = ioutil.WriteFile(fileName, body, 0644)
        if nil != err {
                return err
        }
        if "zip" == fileType {
                err = decompressZipFile(fileName)
        } else if "tar.gz" == fileType {
                err = decompressTargzFile(fileName)
        } else {
                util.CLIDebug("unsupport format")
                err = fmt.Errorf(util.GetMessage(util.MSG_UPDATE_FAILED_ERROR,config.Language))
        }

        /* 删除压缩包 */
        _ = os.Remove(fileName)
        if nil != err {
                return err
        } else {
                return nil
        }
}

func checkUpgradeParam(singleCmd []string) error {
        operation := singleCmd[1]
        description := util.GetMessage(util.MSG_UPDATE_USAGE_TIP,config.Language)

        if util.IsHelp(singleCmd) {
                config.SingleCmdHelpWithoutParam(operation, description)
                return fmt.Errorf("this is help")
        }

        if len(singleCmd) != 2 {
                fmt.Println(util.GetMessage1(util.MSG_PARAM_INVALID_ERROR,config.Language, singleCmd[2]))
                config.SingleCmdHelpWithoutParam(operation, description)
                return fmt.Errorf("param error")
        }

        return nil
}

func upgradeStatement() error {
        var inputStr string
        fmt.Println(util.GetMessage(util.MSG_UPDATE_STATEMENT,config.Language))
        _, err := fmt.Scanln(&inputStr)
        if nil != err {
                fmt.Println(err)
                return err
        }

        if "Y" == inputStr || "y" == inputStr {
                return nil
        }

        return fmt.Errorf(util.GetMessage(util.MSG_UPDATE_USER_DISAGREE,config.Language))
}

func checkUpgrade(singleCmd []string) {
        util.CLIDebug(fmt.Sprintf("DepositoryUrl=%v", config.DepositoryUrl))
        util.CLIDebug(fmt.Sprintf("cliHome=%v", util.CliHome))
        util.CLIDebug(fmt.Sprintf("cliFilePath=%v", util.CliFileAbsPath))
        err := checkUpgradeParam(singleCmd)
        if nil != err {
                return
        }

        err = upgradeStatement()
        if nil != err {
                return
        }

        err = upgrade(singleCmd[0])
        if nil != err {
                _ = util.RecordCommand(singleCmd, "failed")
                fmt.Println(util.GetMessage(util.MSG_UPDATE_FAILED_ERROR,config.Language), err.Error())
                return
        }

        _ = util.RecordCommand(singleCmd, "success")
        fmt.Println(util.GetMessage(util.MSG_UPDATE_SUCCESS,config.Language))
}
