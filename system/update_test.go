// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"bytes"
	"fmt"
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
	DepositoryUrl = os.Getenv("Depository")
	CliToolUrl = DepositoryUrl + "/cli/"
	OriginRepoUrl = DepositoryUrl + "/openapi-metadata/"
	codelabsDomain = os.Getenv("codelabsDomain")
	codelabsListCodeSamples = codelabsDomain + "/v1/code-samples?product_short=HCloud%20CLI,KooCLI"
	_ = meta.SetCliNameAndDefaultPath()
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
		ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{})
		ctx.Write = write
		UpdateCli(ctx)
		assert.Empty(t, ctx.Write.(*bytes.Buffer).String())
		ctx.InputParams = meta.InputParams{config.ReadTimeoutWithCli: &meta.InputParam{Value: "5", HasParsed: true},
			config.ConnectTimeoutWithCli: &meta.InputParam{Value: "6", HasParsed: true}}

		ctx.Command.Service = model.UpdateOperate
		UpdateCli(ctx)
		util.IsMutual = tempIsMutual
		assert.Empty(t, ctx.Write.(*bytes.Buffer).String())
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
	downloadUrl := CliToolUrl + model.LatestVersion + fileName
	body, err := SendRequestToRemoteRepo(downloadUrl, contentType)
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
		err = unZipCliPkg(fileType, tempPath)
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
	ctx := model.Context{Command: &model.Command{IsHelp: true}, Write: new(bytes.Buffer)}
	result := checkUpdateCmdParam(&ctx)
	assert.True(t, result)

	ctx.Command.IsHelp = false
	ctx.Command.Operation = config.SetOperation
	result = checkUpdateCmdParam(&ctx)
	assert.True(t, result)

	ctx.Command.Operation = util.NullString
	ctx.Command.Service = model.UpdateOperate
	ctx.InputParams = meta.InputParams{
		config.Lang: &meta.InputParam{Value: util.FalseStr, HasParsed: true},
	}
	result = checkUpdateCmdParam(&ctx)
	assert.True(t, result)

	ctx.InputParams = meta.InputParams{
		config.ReadTimeout: &meta.InputParam{Value: "5", HasParsed: true},
	}
	result = checkUpdateCmdParam(&ctx)
	assert.False(t, result)
}

func TestGetUpdateFileNameForStation(t *testing.T) {
	util.Environment = "prod"
	util.Station = "g42"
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

	util.Station = "cae"
	packageName, fileType, contentType = getUpdateFileName()
	if !util.IsWindows() {
		assert.Equal(t, "caecloud-cli-linux-amd64.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "caecloud-cli-windows-amd64.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}

	util.Station = "ecloud"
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

	util.Station = "cn"
	packageName, fileType, contentType = getUpdateFileName()
	if !util.IsWindows() {
		assert.Equal(t, "huaweicloud-cli-linux-amd64.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "huaweicloud-cli-windows-amd64.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}
	util.Environment = "beta"
}

func TestGetUpdateFileNameForEnvironment(t *testing.T) {
	util.Environment = "gamma"
	packageName, fileType, contentType := getUpdateFileName()
	if !util.IsWindows() {
		assert.Equal(t, "huaweicloud-cli-linux-amd64-gamma.tar.gz", packageName)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "huaweicloud-cli-windows-amd64-gamma.zip", packageName)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	}

	util.Environment = "beta"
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

func TestRenameCli(t *testing.T) {
	err := renameCli("testTag", "testOld", "testNew")
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, "testTag", "testOld", "rename testTag testOld"))
	}
	err = createFileForTest("testTag", "test1")
	assert.Nil(t, err)
	err = renameCli("testTag", "testOld", "testNew")
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, "testNew", "testTag", "rename testNew testTag"))
	}
	util.RemovePath("testTag", "testOld", "testNew")
}

func TestCheckUpdateShaValue(t *testing.T) {
	err := checkUpdateShaValue([]byte("test"), "test")
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_UPDATE_GET_SHA_VALUE_ERROR, "Get \"https://test\": http: no Host in request URL")))
	}
}
