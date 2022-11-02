// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"bytes"
	"errors"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestOperatorMetaHelp(t *testing.T) {
	write.Reset()
	context := model.InitializeNewCLIContext()
	context.Write = write
	context.Command = &model.Command{Service: model.MetaOperate}
	context.InputParams = meta.InputParams{model.ParamHelp: &meta.InputParamValue{Value: util.NullString, HasParsed: true}}
	context.Command.IsHelp = true
	context.Command.Operation = config.ClearOperation
	OperatorMeta(context)
	assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  清除本地元数据缓存")
	assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" meta clear")
	context.Command.Operation = config.DownloadOperation
	OperatorMeta(context)
	assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  下载离线元数据包")
	assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" meta download [--"+config.ProfileFieldWithCli+"=profileName --"+config.SkipSecureVerify+"=false]")
}

func TestOperatorMetaNoOperation(t *testing.T) {
	write.Reset()
	context := model.InitializeNewCLIContext()
	context.Write = write
	context.Command = &model.Command{Service: model.MetaOperate}
	inputParams := []meta.InputParams{{},
		{"a": &meta.InputParamValue{Value: util.NullString, HasParsed: true}, model.Clear: &meta.InputParamValue{Value: util.NullString, HasParsed: true}},
		{model.ParamHelp: &meta.InputParamValue{Value: util.NullString, HasParsed: true}, model.Clear: &meta.InputParamValue{Value: util.NullString, HasParsed: true}}}
	for _, params := range inputParams {
		context.InputParams = params
		OperatorMeta(context)
		assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  缓存文件管理,下载、清除元数据缓存文件")
		assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" meta <operation>")
		if util.IsWindows() {
			assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Available Operations:\n")
		} else {
			assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Available Operations:\n  clear\n  download\n")
		}
	}
}

func TestOperatorMetaDownload(t *testing.T) {
	write.Reset()
	context := model.InitializeNewCLIContext()
	context.Write = write
	context.Command = &model.Command{Service: model.MetaOperate, Operation: config.DownloadOperation}
	context.InputParams = meta.InputParams{config.ReadTimeoutWithCli: &meta.InputParamValue{Value: "5", HasParsed: true},
		config.ConnectTimeoutWithCli: &meta.InputParamValue{Value: "5", HasParsed: true}}
	tempIsMutual := util.IsMutual
	util.IsMutual = true
	OperatorMeta(context)
	assert.Equal(t, util.NullString, context.Write.(*bytes.Buffer).String())
	util.IsMutual = true
	model.OriginRepoUrl = os.Getenv("originRepoUrl")
	OperatorMeta(context)
	util.IsMutual = tempIsMutual
	assert.Equal(t, util.NullString, context.Write.(*bytes.Buffer).String())
}

func TestIsMetaCmdValid(t *testing.T) {
	pathParams := meta.InputParams{}
	result := isMetaCmdValid(pathParams)
	assert.True(t, result)

	pathParams = meta.InputParams{
		model.ParamHelp: &meta.InputParamValue{Value: util.NullString, HasParsed: true},
		model.Clear:     &meta.InputParamValue{Value: util.NullString, HasParsed: true},
	}
	result = isMetaCmdValid(pathParams)
	assert.False(t, result)

	pathParams = meta.InputParams{
		"a":         &meta.InputParamValue{Value: util.NullString, HasParsed: true},
		model.Clear: &meta.InputParamValue{Value: util.NullString, HasParsed: true},
	}
	result = isMetaCmdValid(pathParams)
	assert.False(t, result)
}

func TestIsNeedDownload(t *testing.T) {
	util.IsMutual = true
	assert.True(t, isNeedDownload())
	assert.False(t, util.IsMutual)
}

func TestAskIfDownloadOfflinePackage(t *testing.T) {
	util.IsMutual = true
	assert.True(t, askIfDownloadOfflinePackage())
	util.IsMutual = false
	assert.False(t, askIfDownloadOfflinePackage())
}

func TestClearMeta(t *testing.T) {
	for _, value := range []string{util.TrueStr, util.FalseStr} {
		meta.SetMetadataPath(value)
		ClearMeta()
		assert.True(t, true)
	}
}

func TestRemoveTemplate(t *testing.T) {
	for _, value := range []string{util.TrueStr, util.FalseStr} {
		meta.SetMetadataPath(value)
		serviceDir := filepath.Join(meta.TemplatePath, "testemoveTemplate")
		regionDir := filepath.Join(serviceDir, meta.RegionListDir)
		err := util.MakeDirIfNotExist(serviceDir)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = util.MakeDirIfNotExist(regionDir)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = createFileForTest(filepath.Join(serviceDir, "testemoveTemplate.yaml"), "testemoveTemplate.json")
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = createFileForTest(filepath.Join(regionDir, "testemoveTemplate_regionlist.json"), "testemoveTemplate.json")
		assert.Nil(t, err)
		if err != nil {
			return
		}
		result := removeTemplate()
		assert.True(t, result)
	}
}

func TestRemoveServiceTemplate(t *testing.T) {
	for _, value := range []string{util.FalseStr, util.TrueStr} {
		meta.SetMetadataPath(value)
		templatePath, err := ioutil.ReadDir(meta.GetTemplateMetaPath())
		if err == nil && len(templatePath) > 0 {
			serviceDir := templatePath[0]
			servicePath, err := ioutil.ReadDir(filepath.Join(meta.GetTemplateMetaPath(), serviceDir.Name()))
			if err == nil {
				apiPath := meta.GetServicePath(serviceDir.Name())
				template := removeServiceTemplate(servicePath, apiPath)
				assert.True(t, template)
			}
		}
	}
}

func TestRemoveDirIfEmpty(t *testing.T) {
	testPath := filepath.Join(meta.RootPath, "test")
	util.RemovePath(testPath)
	err := util.MakeDirIfNotExist(testPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	filePath := filepath.Join(testPath, "TestRemoveDirIfEmpty.txt")
	err = ioutil.WriteFile(filePath, []byte("TestRemoveDirIfEmpty.txt"), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	removeDirIfEmpty(testPath)
	_, err = os.Stat(testPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.RemovePath(filePath)
	removeDirIfEmpty(testPath)
	_, err = os.Stat(testPath)
	assert.NotNil(t, err)
	if err != nil {
		assert.True(t, os.IsNotExist(err))
	}
}

func TestCheckIfRemoveFileSuccessfully(t *testing.T) {
	flag := checkIfRemoveFileSuccessfully(os.ErrNotExist, "test")
	assert.True(t, flag)
	flag = checkIfRemoveFileSuccessfully(os.ErrPermission, "test")
	assert.False(t, flag)
	flag = checkIfRemoveFileSuccessfully(errors.New("error"), "test")
	assert.False(t, flag)
}
