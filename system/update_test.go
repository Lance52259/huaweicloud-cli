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
	exitCode := m.Run()
	os.Exit(exitCode)
}

func TestGetFileMode(t *testing.T) {
	result := getFileMode(util.CliShortName + ".exe")
	assert.Equal(t, os.FileMode(0x1ed), result)
}

func TestUpdateCli(t *testing.T) {
	fileType := "zip"
	if !util.IsWindows() {
		fileType = "tar.gz"
	}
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

func getZipOrTarGzForTest(fileType string) (string, error) {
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
	body, err := model.SendUpdateRequest(downloadUrl, contentType, model.DownloadTool)
	if err != nil {
		return util.NullString, err
	}
	return model.WritePackageToTempPath(body, fileName, false)
}

func createOldCLIForTest(fileType string) error {
	cliName := util.CliShortName
	if fileType == "zip" {
		cliName = cliName + ".exe"
	}
	util.CliFileAbsPath = cliName
	return createFileForTest(cliName, "test")
}

func TestDecompressUpdateCLI(t *testing.T) {
	for _, fileType := range []string{"zip", "tar.gz"} {
		err := createOldCLIForTest(fileType)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		tempPath, err := getZipOrTarGzForTest(fileType)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		if fileType == "zip" {
			err = decompressZipUpdateCLI(tempPath)
		} else {
			err = decompressTarGzUpdateCLI(tempPath)
		}
		assert.Nil(t, err)
		model.RemoveTempCompressedPackage(tempPath)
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
