// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func getCliMode(file string) os.FileMode {
	fileInfo, err := os.Stat(file)
	if err != nil {
		return os.FileMode(0700)
	}

	return fileInfo.Mode()
}

// 从zip中解压二进制文件进行升级
func copyZipCli(rdFile *zip.File, tgPath string, perm os.FileMode) (int64, error) {
	var writtenSize int64
	newCliPath, oldCliPath, err := prepareUpdateCliPath(tgPath)
	if err != nil {
		return writtenSize, err
	}
	writtenSize, err = copyZipFile(rdFile, newCliPath, perm)
	if err != nil {
		return writtenSize, err
	}
	return writtenSize, renameCli(tgPath, oldCliPath, newCliPath)
}

// 为升级准备所需路径
func prepareUpdateCliPath(tgPath string) (string, string, error) {
	cliDir := filepath.Dir(tgPath)
	cliName := filepath.Base(tgPath)
	newCliPath := filepath.Join(cliDir, fmt.Sprintf(".%s.new", cliName))
	oldCliPath := filepath.Join(cliDir, fmt.Sprintf(util.CliOld, cliName))
	// 检查输出到目标路径
	if !strings.HasPrefix(newCliPath, cliDir) {
		return newCliPath, oldCliPath, errors.New(util.GetMessage(util.MSG_COMPRESSING_FILE_PATH_INVALID_ERROR))
	}
	return newCliPath, oldCliPath, nil
}

// 从tar.gz中解压二进制文件进行升级
func copyGZipCli(rsReader io.Reader, tgPath string, writtenSize int64, perm os.FileMode) error {
	newCliPath, oldCliPath, err := prepareUpdateCliPath(tgPath)
	if err != nil {
		return err
	}
	err = copyGzipFile(rsReader, newCliPath, writtenSize, perm)
	if err != nil {
		return err
	}
	return renameCli(tgPath, oldCliPath, newCliPath)
}

// 重命名新cli包，删除旧包
func renameCli(tgPath, oldCliPath, newCliPath string) error {
	util.RemovePath(oldCliPath)
	// 备份文件
	err := os.Rename(tgPath, oldCliPath)
	if err != nil {
		return errors.New(util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, tgPath, oldCliPath, util.HandleRenameAfterSaveErr(err)))
	}
	if err = os.Rename(newCliPath, tgPath); err != nil {
		if rollbackErr := os.Rename(oldCliPath, tgPath); rollbackErr != nil {
			return errors.New(util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, oldCliPath, tgPath, util.HandleRenameAfterSaveErr(err)))
		}
		return errors.New(util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, newCliPath, tgPath, util.HandleRenameAfterSaveErr(err)))
	}
	if os.Remove(oldCliPath) != nil {
		if util.IsWindows() {
			command := exec.Command(util.CliFileAbsPath)
			if command.Start() != nil {
				util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_UPDATE_DELETE_OLD_HCLOUD_FAILED, oldCliPath))
			}
		} else {
			util.CliLogWarning(util.GetMessageWithOneParam(util.MSG_UPDATE_DELETE_OLD_HCLOUD_FAILED, oldCliPath))
		}
	}
	return nil
}

func unTarGzPkg(z zipData, fileName string) error {
	srcFile, err := os.Open(fileName)
	if err != nil {
		return errors.New(util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, fileName, util.HandleOpenOrReadAfterOsStatErr(err)))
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
	z.setGReader(gr)
	return z.unGzip()
}

func (z *updateZip) setGReader(gr *gzip.Reader) {
	z.readers.gReader = gr
}

func (z *updateZip) unGzip() error {
	tr := tar.NewReader(z.readers.gReader)
	var totalFiles int
	var tgPath string
	for {
		readerHeader, err := tr.Next()
		if err != nil && err == io.EOF {
			break
		} else if err != nil {
			return err
		}
		totalFiles++
		// 解压文件的数量限制(最大为1024)，防止内存耗尽
		if totalFiles > tooManyFiles {
			return util.CliTagError(util.GetMessage(util.MSG_UPDATE_COMPRESSED_PKG_TOO_MANY_FILES_ERROR))
		}
		// 检查累计文件大小
		if z.totalSize > tooBigTotalSize {
			return util.CliTagError(util.GetMessage(util.MSG_UPDATE_COMPRESSED_PKG_TOO_BIG_ERROR))
		}
		// 如果是.doc结尾的开源软件使用声明 或者是.md结尾的用户使用说明则解压到 命令行安装目录
		if strings.HasSuffix(readerHeader.Name, ".doc") || strings.HasSuffix(readerHeader.Name, ".md") {
			tgPath = filepath.Join(z.mdPath, readerHeader.Name)
			// 检查输出到目标路径
			if !strings.HasPrefix(tgPath, z.mdPath) {
				return util.CliTagError(util.GetMessage(util.MSG_COMPRESSING_FILE_PATH_INVALID_ERROR))
			}
			err = copyGzipFile(tr, tgPath, readerHeader.Size, 0600)
			if err != nil {
				util.Warnln(err.Error())
				continue
			}
		} else {
			err = copyGZipCli(tr, z.cliPath, readerHeader.Size, z.fileMode)
			if err != nil {
				return err
			}
		}
		z.totalSize += readerHeader.Size
	}
	return nil
}

func unZipPkg(z zipData, zipFileName string) error {
	reader, err := zip.OpenReader(zipFileName)
	if err != nil {
		return errors.New(util.GetMessageWithTwoParam(util.MSG_READ_FILE_ERROR, zipFileName, util.HandleOpenOrReadAfterOsStatErr(err)))
	}
	defer func() {
		err := reader.Close()
		if err != nil {
			util.Errorln(util.CliTagError(err))
		}
	}()
	z.setZReader(reader)
	return z.unZip()
}

func (z *updateZip) setZReader(zr *zip.ReadCloser) {
	z.readers.zReader = zr
}

func (z *updateZip) unZip() error {
	var err error
	var writtenSize int64
	var tgPath string
	// 解压文件的数量限制(最大为1024)，防止内存耗尽
	if len(z.readers.zReader.File) > tooManyFiles {
		return util.CliTagError(util.GetMessage(util.MSG_UPDATE_COMPRESSED_PKG_TOO_MANY_FILES_ERROR))
	}
	for _, readerFile := range z.readers.zReader.File {
		// 检查累计文件大小
		if z.totalSize > tooBigTotalSize {
			return util.CliTagError(util.GetMessage(util.MSG_UPDATE_COMPRESSED_PKG_TOO_BIG_ERROR))
		}
		// 如果是.doc结尾的开源软件使用声明 或者是.md结尾的用户使用说明则解压到 命令行安装目录
		if strings.HasSuffix(readerFile.Name, ".doc") || strings.HasSuffix(readerFile.Name, ".md") {
			// 检查输出到目标路径
			tgPath = filepath.Join(z.mdPath, readerFile.Name)
			if !strings.HasPrefix(tgPath, z.mdPath) {
				return util.CliTagError(util.GetMessage(util.MSG_COMPRESSING_FILE_PATH_INVALID_ERROR))
			}
			writtenSize, err = copyZipFile(readerFile, tgPath, 0600)
			if err != nil {
				util.Warnln(err.Error())
				continue
			}
		} else {
			writtenSize, err = copyZipCli(readerFile, z.cliPath, z.fileMode)
			if err != nil {
				return err
			}
		}
		z.totalSize += writtenSize
	}
	return nil
}

// 升级前校验
func checkUpdateShaValue(body []byte, url string) error {
	util.CLIDebug(fmt.Sprintf("Checking %s integrity…", util.CliName))
	shaValue, err := GetShaValue(url, model.TagApplicationJson)
	if err != nil {
		return util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_UPDATE_GET_SHA_VALUE_ERROR, err.Error()))
	}

	calValue, err := CalShaValue(body)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_GET_SHA_VALUE_ERROR, err.Error()))
	}

	if calValue != shaValue {
		return util.CliTagError(util.GetMessage(util.MSG_CHECK_INTEGRITY_VALUE_TIP))
	}

	return nil
}

func getUpdateFileName() (string, string, string) {
	systemType, fileType, contentType := GetDownloadParam()
	packageNamePrefix, ok := util.PackageNamePrefixMap[util.Station]
	if !ok {
		packageNamePrefix = "huaweicloud"
	}
	if util.IsBetaEnvironment() {
		return fmt.Sprintf("%s-cli-%s-%s-beta.%s", packageNamePrefix, systemType, runtime.GOARCH, fileType), fileType, contentType
	} else if util.IsGammaEnvironment() {
		return fmt.Sprintf("%s-cli-%s-%s-gamma.%s", packageNamePrefix, systemType, runtime.GOARCH, fileType), fileType, contentType
	}
	return fmt.Sprintf("%s-cli-%s-%s.%s", packageNamePrefix, systemType, runtime.GOARCH, fileType), fileType, contentType
}

// cli工具升级：校验sha256文件，替换为最新cli工具
func upgrade() error {
	fileName, fileType, contentType := getUpdateFileName()
	url := CliToolUrl + model.LatestVersion + fileName
	util.CLIDebug(fmt.Sprintf("Downloading new %s version…", util.CliName))
	body, err := SendRequestToRemoteRepo(url, contentType)
	if err != nil {
		return util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_UPDATE_DOWNLOAD_HCLOUD_ERROR, err.Error()))
	}

	if err = checkUpdateShaValue(body, url+model.ShaSuffix); err != nil {
		return err
	}

	tempPath, err := WritePackageToTempPath(body, fileName, true)
	if err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error()))
	}
	if err = unZipCliPkg(fileType, tempPath); err != nil {
		err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error()))
	}
	moveFileToUserPath()
	// 删除压缩包
	RemoveTempCompressedPackage(tempPath)
	return err
}

// 解压cli更新包
func unZipCliPkg(fileType, tempPath string) error {
	upZip := &updateZip{mdPath: util.CliHome, cliPath: util.CliFileAbsPath, fileMode: getCliMode(util.CliFileAbsPath)}
	if fileType == "zip" {
		return unZipPkg(upZip, tempPath)
	} else if fileType == "tar.gz" {
		return unTarGzPkg(upZip, tempPath)
	} else {
		return errors.New(util.GetMessage(util.MSG_UPDATE_RESPONSE_FAILED_ERROR))
	}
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
	util.InteractWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_UPDATE_STATEMENT, util.CliName))
	inputStr, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error())))
		return false
	}

	if inputStr {
		return true
	}

	util.Infoln(util.GetMessage(util.MSG_UPDATE_USER_DISAGREE))
	return false
}

// cli工具版本更新
func UpdateCli(ctx *model.Context) {
	if ctx.Command == nil {
		return
	}
	util.CLIDebug("DepositoryUrl is " + CliToolUrl)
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
		util.Infoln(util.GetMessageWithOneParam(util.MSG_THE_LATEST_VERSION_TIP, util.CliVersion))
		util.CliLogInfo(util.GetMessageWithOneParam(util.MSG_THE_LATEST_VERSION_TIP, util.CliVersion))
		return
	}

	if !util.IsMutual && !isNeedUpdate() {
		return
	}
	util.IsMutual = false

	if err = upgrade(); err != nil {
		util.Errorln(err)
		util.Infoln(fmt.Sprintf("\n%s", util.GetMessageWithOneParam(util.MSG_DOWNLOAD_LATEST_PKG_IN_WEB_TIP, util.GetSupportUrl(util.DownloadSupport))))
		return
	}
	util.Infoln(util.GetMessage(util.MSG_UPDATE_SUCCESS))
	util.CliLogInfo(util.GetMessage(util.MSG_UPDATE_SUCCESS))
	if util.InteractiveMode {
		util.Infoln(util.GetMessage(util.MSG_UPGRADE_SUCCESS_IN_INTERACTIVE_MODE_TIPS))
		util.CliLogInfo(util.GetMessage(util.MSG_UPGRADE_SUCCESS_IN_INTERACTIVE_MODE_TIPS))
	}
}

func GetLatestVersion() (string, error) {
	var version string
	url := CliToolUrl + "latest/version.txt"
	contentType := "application/gzip"
	if util.IsWindows() {
		contentType = "application/zip"
	}

	util.CLIDebug(fmt.Sprintf("Checking current %s version…", util.CliName))
	body, err := SendRequestToRemoteRepo(url, contentType)
	if nil != err {
		return version, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_UPDATE_GET_NEW_VERSION_ERROR, err.Error()))
	}
	version = strings.ReplaceAll(string(body), util.NewlineSeparator, util.NullString)
	version = strings.ReplaceAll(version, "\r", util.NullString)
	return version, nil
}

// 判断当前工具是否是最新版本
func isLatestVersion() (bool, error) {
	version, err := GetLatestVersion()
	if err != nil {
		return false, util.UseTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_ERROR, err.Error()))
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
