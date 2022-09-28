// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	config.DepositoryUrl = os.Getenv("Depository")
	codelabsListCodeSamples = os.Getenv("codelabsListCodeSamples")
	_ = meta.SetDefaultPath()
	_ = m.Run()
}

func TestGetFileMode(t *testing.T) {
	result := getCliMode(util.CliShortName + ".exe")
	assert.Equal(t, os.FileMode(0700), result)
}

func TestUpdateCli(t *testing.T) {
	for _, fileType := range []string{"zip", "tar.gz"} {
		err := createOldCLIForTest(fileType)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		tempIsMutual := util.IsMutual
		util.IsMutual = true
		write := new(bytes.Buffer)
		context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn, Configuration: &config.Configuration{}}, &config.Profile{})
		context.Write = write
		UpdateCli(context)
		assert.Equal(t, util.NullString, context.Write.(*bytes.Buffer).String())
		context.InputParams = meta.UserParams{config.ReadTimeoutWithCli: &meta.UserParamValue{Value: "5", HasParsed: true},
			config.ConnectTimeoutWithCli: &meta.UserParamValue{Value: "6", HasParsed: true}}

		context.Command.Service = model.UpdateOperate
		UpdateCli(context)
		util.IsMutual = tempIsMutual
		assert.Equal(t, util.NullString, context.Write.(*bytes.Buffer).String())
		util.RemovePath("OpenSourceSoftwareNotice.md", "README.md", util.CliFileAbsPath)
	}
}

func getZipOrTarGzForUpdateTest(fileType string) (string, error) {
	fileName, originFileType, contentType := getUpdateFileName()
	if util.IsWindows() {
		if fileType == "tar.gz" {
			fileName = strings.ReplaceAll(fileName, "windows", "linux")
			fileName = strings.ReplaceAll(fileName, originFileType, fileType)
			contentType = "application/gzip"
		}
	} else if fileType == "zip" {
		fileName = strings.ReplaceAll(fileName, "linux", "windows")
		fileName = strings.ReplaceAll(fileName, originFileType, fileType)
		contentType = "application/zip"
	}
	downloadUrl := config.DepositoryUrl + model.LatestVersion + fileName
	body, err := SendUpdateRequest(downloadUrl, contentType, downloadTool)
	if err != nil {
		return util.NullString, err
	}
	return WritePackageToTempPath(body, fileName, true)
}

func createOldCLIForTest(fileType string) error {
	cliName := util.CliShortName
	if fileType == "zip" {
		cliName = cliName + ".exe"
	}
	util.CliFileAbsPath = cliName
	return createFileForTest(cliName, "test")
}

func TestDecompressCli(t *testing.T) {
	for _, fileType := range []string{"zip", "tar.gz", "test"} {
		err := createOldCLIForTest(fileType)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		tempPath, err := getZipOrTarGzForUpdateTest(fileType)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = decompressCliPkg(fileType, tempPath)
		if fileType == "test" {
			util.EqualError(t, err, util.GetMessage(util.MSG_UPDATE_RESPONSE_FAILED_ERROR))
		} else {
			assert.Nil(t, err)
		}
		RemoveTempCompressedPackage(tempPath)
		util.RemovePath("OpenSourceSoftwareNotice.md", "README.md", util.CliFileAbsPath)
	}
}

func TestCheckUpdateCmdParam(t *testing.T) {
	context := model.Context{Command: &model.Command{IsHelp: true}, Write: new(bytes.Buffer)}
	result := checkUpdateCmdParam(&context)
	assert.True(t, result)

	context.Command.IsHelp = false
	context.Command.Operation = config.SetOperation
	result = checkUpdateCmdParam(&context)
	assert.True(t, result)

	context.Command.Operation = util.NullString
	context.Command.Service = model.UpdateOperate
	context.InputParams = meta.UserParams{
		config.Lang: &meta.UserParamValue{Value: util.FalseStr, HasParsed: true},
	}
	result = checkUpdateCmdParam(&context)
	assert.True(t, result)

	context.InputParams = meta.UserParams{
		config.ReadTimeout: &meta.UserParamValue{Value: "5", HasParsed: true},
	}
	result = checkUpdateCmdParam(&context)
	assert.False(t, result)
}

func TestGetUpdateFileName(t *testing.T) {
	util.Environment = util.G42Env
	packageName, fileType, contentType := getUpdateFileName()
	if !util.IsWindows() {
		assert.Equal(t, "g42cloud-cli-linux-amd64.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "g42cloud-cli-windows-amd64.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}
	util.Environment = util.ECloudEnv
	packageName, fileType, contentType = getUpdateFileName()
	if !util.IsWindows() {
		assert.Equal(t, "ecloud-cli-linux-amd64.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "ecloud-cli-windows-amd64.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}
	util.Environment = util.BetaEnv
	packageName, fileType, contentType = getUpdateFileName()
	if !util.IsWindows() {
		assert.Equal(t, "huaweicloud-cli-linux-amd64-beta.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "huaweicloud-cli-windows-amd64-beta.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}

}

func TestUpgrade(t *testing.T) {
	fileType := "zip"
	if !util.IsWindows() {
		fileType = "tar.gz"
	}
	err := createOldCLIForTest(fileType)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = upgrade()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.RemovePath("OpenSourceSoftwareNotice.md", "README.md", util.CliFileAbsPath)
}

func TestIsNeedUpdate(t *testing.T) {
	result := isNeedUpdate()
	assert.False(t, result)
}
