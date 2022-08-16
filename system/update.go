// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func getFileMode(file string) os.FileMode {
	fileInfo, err := os.Stat(file)
	if err != nil {
		return os.FileMode(0755)
	}

	return fileInfo.Mode()
}

func copyMds(resourceReader io.Reader, targetFile string) error {
	// 保存在本地
	var w *os.File
	w, err := os.Create(targetFile)
	if err != nil {
		return err
	}
	defer w.Close()
	err = w.Chmod(0640)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, resourceReader)
	return err
}

func getNewCliFileFromZip(reader *zip.ReadCloser, fileMode os.FileMode) error {
	for _, rf := range reader.File {
		r, err := rf.Open()
		if err != nil {
			return err
		}

		// 如果是.doc结尾的开源软件使用声明 或者是.md结尾的用户使用说明则解压到 命令行安装目录
		if strings.HasSuffix(rf.Name, ".doc") || strings.HasSuffix(rf.Name, ".md") {
			err = copyMds(r, filepath.Join(util.CliHome, rf.Name))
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
	closeErr := cliFile.Close()
	if closeErr != nil {
		return closeErr
	}
	if err != nil {
		return err
	}

	oldCliPath := filepath.Join(cliDir, fmt.Sprintf(".%s.old", cliName))
	util.RemovePath(oldCliPath)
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
				util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_UPDATE_DELETE_OLD_HCLOUD_FAILED, util.CliShortName))
			}
		} else {
			util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_UPDATE_DELETE_OLD_HCLOUD_FAILED, util.CliShortName))
		}
	}

	return nil
}

func decompressTarGzUpdateCLI(fileName string) error {
	srcFile, err := os.Open(fileName)
	if err != nil {
		return err
	}
	defer func() {
		if err := srcFile.Close(); err != nil {
			util.Errorln(util.CliTagError(err))
		}
	}()

	gr, err := gzip.NewReader(srcFile)
	if err != nil {
		return err
	}
	defer func() {
		if err := gr.Close(); err != nil {
			util.Errorln(util.CliTagError(err))
		}
	}()
	return getNewCliFileFromGzip(gr, getFileMode(util.CliFileAbsPath))
}

func decompressZipUpdateCLI(zipFileName string) error {
	reader, err := zip.OpenReader(zipFileName)
	if err != nil {
		return err
	}
	defer func() {
		err := reader.Close()
		if err != nil {
			util.Errorln(util.CliTagError(err))
		}
	}()
	return getNewCliFileFromZip(reader, getFileMode(util.CliFileAbsPath))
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
			err = copyMds(tr, filepath.Join(util.CliHome, heard.Name))
		} else {
			err = fileUpdate(tr, fileMode, util.CliFileAbsPath)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// 升级前校验
func checkUpdateShaValue(body []byte, url string) error {
	util.CLIDebug(fmt.Sprintf("Checking %s integrity…", util.CliName))
	shaValue, err := model.GetShaValue(url, model.TagApplicationJson, model.CheckUpdateSha)
	if err != nil {
		return err
	}

	calValue, err := model.CalShaValue(body)
	if err != nil {
		return util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_UPDATE_GET_SHA_VALUE_ERROR, err.Error()))
	}

	if calValue != shaValue {
		return util.CliTagError(util.GetMessage(util.MSG_CHECK_SHA256_VALUE_TIP))
	}

	return nil
}

func getUpdateFileName() (string, string, string) {
	systemType, fileType, contentType := model.GetDownloadParam()
	packageName := "huawei"
	if config.IsG42Environment() {
		packageName = "g42"
	}
	fileName := fmt.Sprintf("%scloud-cli-%s-%s.%s", packageName, systemType, runtime.GOARCH, fileType)
	if meta.IsBetaEnv() {
		fileName = fmt.Sprintf("%scloud-cli-%s-%s-beta.%s", packageName, systemType, runtime.GOARCH, fileType)
	}
	return fileName, fileType, contentType
}

// cli工具升级：校验sha256文件，替换为最新cli工具
func upgrade() error {
	fileName, fileType, contentType := getUpdateFileName()
	url := config.DepositoryUrl + model.LatestVersion + fileName
	util.CLIDebug(fmt.Sprintf("Downloading new %s version…", util.CliName))
	body, err := model.SendUpdateRequest(url, contentType, model.DownloadTool)
	if err != nil {
		return err
	}

	if err = checkUpdateShaValue(body, url+model.ShaSuffix); err != nil {
		return err
	}

	tempPath, err := model.WritePackageToTempPath(body, fileName, true)
	if err != nil {
		return err
	}

	if fileType == "zip" {
		err = decompressZipUpdateCLI(tempPath)
	} else if fileType == "tar.gz" {
		err = decompressTarGzUpdateCLI(tempPath)
	} else {
		err = fmt.Errorf(util.GetMessage(util.MSG_UPDATE_RESPONSE_FAILED_ERROR))
	}

	if err != nil {
		err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error()))
	}
	moveFileToUserPath()
	// 删除压缩包
	model.RemoveTempCompressedPackage(tempPath)
	return err
}

// CLOUD IDE场景下移动除cli二进制工具之外的文件到用户目录下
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

// 交互式判断是否需要升级
func isNeedUpdate() bool {
	util.WarnWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_UPDATE_STATEMENT, util.CliName))
	inputStr, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error())))
		return false
	}

	if inputStr {
		return true
	}

	util.Warnln(util.GetMessage(util.MSG_UPDATE_USER_DISAGREE))
	return false
}

// cli工具版本更新
func UpdateCli(ctx *model.Context) {
	if ctx.Command == nil {
		return
	}
	util.CLIDebug("DepositoryUrl is " + config.DepositoryUrl)
	util.CLIDebug("CliHome is " + util.CliHome)
	util.CLIDebug("CliFilePath is " + util.CliFileAbsPath)
	if checkUpdateCmdParam(ctx) {
		return
	}
	// 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
	if err := model.CheckTimeoutParams(ctx); err != nil {
		util.Errorln(err)
		return
	}
	// 校验版本,最新版本时返回“当前版本已是最新版本”,否则更新
	isLatest, err := isLatestVersion()
	if err != nil {
		util.Errorln(err)
		return
	}
	if isLatest {
		util.Warnln(util.GetMessageWithOneParam(util.MSG_THE_LATEST_VERSION_TIP, util.CliVersion))
		util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_THE_LATEST_VERSION_TIP, util.CliVersion))
		return
	}

	if !util.IsMutual && !isNeedUpdate() {
		return
	}
	util.IsMutual = false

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

func GetLatestVersion() (string, error) {
	var version string
	url := config.DepositoryUrl + "latest/version.txt"
	contentType := "application/gzip"
	if util.IsWindows() {
		contentType = "application/zip"
	}

	util.CLIDebug(fmt.Sprintf("Checking current %s version…", util.CliName))
	body, err := model.SendUpdateRequest(url, contentType, model.CheckVersion)
	if nil != err {
		return version, err
	}
	version = strings.ReplaceAll(string(body), util.NewlineSeparator, util.NullString)
	version = strings.ReplaceAll(version, "\r", util.NullString)
	return version, nil
}

// 判断当前工具是否是最新版本
func isLatestVersion() (bool, error) {
	version, err := GetLatestVersion()
	if err != nil {
		return false, err
	}
	util.CLIDebug(fmt.Sprintf("Current version: %v, Latest version: %v", util.CliVersion, version))
	return strings.EqualFold(util.CliVersion, version), nil
}

func checkUpdateCmdParam(ctx *model.Context) bool {
	if ctx.Command.IsHelp {
		updateOperationHelp(ctx)
		return true
	}
	if ctx.Command.Operation != util.NullString {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, ctx.Command.Operation)))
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
