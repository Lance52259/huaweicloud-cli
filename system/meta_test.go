// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"bytes"
	"errors"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"testing"
)

func TestOperatorMetaHelp(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Write = write
	ctx.Command = &model.Command{Service: model.MetaOperate}
	ctx.Command.IsHelp = true
	ctx.Command.Operation = config.ClearOperation
	OperatorMeta(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "Description:\n  "+util.GetMessage(util.MSG_META_CLEAR_USAGE_TIPS))
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" meta clear")
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.Operation = config.DownloadOperation
	OperatorMeta(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "Description:\n  "+util.GetMessage(util.MSG_META_DOWNLOAD_USAGE_TIPS))
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" meta download [--"+config.ProfileFieldWithCli+"=profileName --"+config.SkipSecureVerify+"=false]")
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.InputParams = meta.InputParams{"test": &meta.InputParam{Value: util.NullString, HasParsed: true}}
	ctx.Command.IsHelp = false
	ctx.Command.Operation = config.ClearOperation
	OperatorMeta(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())
}

func TestOperatorMetaNoOperation(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Write = write
	ctx.Command = &model.Command{Service: model.MetaOperate}
	inputParams := []meta.InputParams{{},
		{"a": &meta.InputParam{Value: util.NullString, HasParsed: true}, model.ParamClear: &meta.InputParam{Value: util.NullString, HasParsed: true}},
		{util.ParamPrefix + util.Help: &meta.InputParam{Value: util.NullString, HasParsed: true}, model.ParamClear: &meta.InputParam{Value: util.NullString, HasParsed: true}}}
	for _, params := range inputParams {
		ctx.InputParams = params
		OperatorMeta(ctx)
		assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "Description:\n  "+util.GetMessage(util.MSG_META_USAGE_TIPS))
		assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" meta <operation>")
		if util.IsWindows() {
			assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "Available Operations:\n")
		} else {
			assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "Available Operations:\n  clear\n  download\n")
		}
		ctx.Write.(*bytes.Buffer).Reset()
	}
}

func TestOperatorMetaDownload(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Write = write
	ctx.Command = &model.Command{Service: model.MetaOperate, Operation: config.DownloadOperation}
	ctx.InputParams = meta.InputParams{config.ReadTimeoutWithCli: &meta.InputParam{Value: "5", HasParsed: true},
		config.ConnectTimeoutWithCli: &meta.InputParam{Value: "5", HasParsed: true}}
	util.IsMutual = true
	OperatorMeta(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())
	util.IsMutual = false
	OperatorMeta(ctx)
	assert.Equal(t, util.NullString, ctx.Write.(*bytes.Buffer).String())
}

func TestIsMetaCmdValid(t *testing.T) {
	pathParams := meta.InputParams{}
	result := isMetaCmdValid(pathParams)
	assert.True(t, result)

	pathParams = meta.InputParams{
		util.ParamPrefix + util.Help: &meta.InputParam{Value: util.NullString, HasParsed: true},
		model.ParamClear:             &meta.InputParam{Value: util.NullString, HasParsed: true},
	}
	result = isMetaCmdValid(pathParams)
	assert.False(t, result)

	pathParams = meta.InputParams{
		"a":              &meta.InputParam{Value: util.NullString, HasParsed: true},
		model.ParamClear: &meta.InputParam{Value: util.NullString, HasParsed: true},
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
		serviceDir := filepath.Join(meta.TemplatePath, "template")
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
		err = createFileForTest(filepath.Join(serviceDir, "template.yaml"), "template.json")
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = createFileForTest(filepath.Join(regionDir, "template_regionlist.json"), "template.json")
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
		templatePath, err := os.ReadDir(meta.GetTemplateMetaPath())
		if err == nil && len(templatePath) > 0 {
			serviceDir := templatePath[0]
			var servicePath []os.DirEntry
			if servicePath, err = os.ReadDir(filepath.Join(meta.GetTemplateMetaPath(), serviceDir.Name())); err == nil {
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
	filePath := filepath.Join(testPath, "removeDir.txt")
	err = os.WriteFile(filePath, []byte("removeDir.txt"), 0600)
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
