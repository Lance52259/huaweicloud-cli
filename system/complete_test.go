// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io/ioutil"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

var write = new(bytes.Buffer)

func TestOpenAutoComplete(t *testing.T) {
	openAutoComplete()
	closeAutoComplete()
	assert.True(t, true)
}

func createFileForTest(name string, content string) error {
	f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(fmt.Sprintf("%s\n", content))
	return err
}

func TestInstallCompletion(t *testing.T) {
	var bashShell bashInstaller
	err := createFileForTest("testBash.txt", util.CliShortName)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	bashShell.shellPath = "testBash.txt"
	err = bashShell.InstallCompletion("testA", "testB")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = bashShell.InstallCompletion("testA", "testB")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_SETTED_ERROR)))
	util.RemovePath("testBash.txt")

}

func TestUninstallCompletion(t *testing.T) {
	var bashShell bashInstaller

	err := createFileForTest("bashTest.txt", util.CliShortName)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	bashShell.shellPath = "bashTest.txt"
	err = bashShell.InstallCompletion("test1", "test2")
	assert.Nil(t, err)

	err = bashShell.UninstallCompletion("test2", "test1")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, util.CliShortName)))

	err = bashShell.UninstallCompletion("test1", "test2")
	assert.Nil(t, err)
	util.RemovePath("bashTest.txt")
}

func TestCmd(t *testing.T) {
	var bashShell bashInstaller
	assert.Equal(t, "complete -C testB testA", bashShell.cmd("testA", "testB"))
}

func TestGetCliPath(t *testing.T) {
	cliPath, err := getCliPath()
	assert.Nil(t, err)
	assert.NotNil(t, cliPath)
}

func TestGetCompleteBash(t *testing.T) {
	bashShells, err := getCompleteBash()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	if runtime.GOOS != "windows" {
		assert.NotNil(t, bashShells)
	} else {
		homePath, err := util.GetHomePath()
		assert.Nil(t, err)
		path := filepath.Join(homePath, ".bashrc")
		err = createFileForTest(path, "test")
		assert.Nil(t, err)
		if err != nil {
			return
		}
		path = checkAutoCompleteFilePath(homePath, ".bashrc")
		assert.Equal(t, filepath.Join(homePath, ".bashrc"), path)
		inFile := lineInFile(path, "test")
		assert.True(t, inFile)
		bashShells, err = getCompleteBash()
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Len(t, bashShells, 1)
		util.RemovePath(path)
	}
}

func TestAppendContentToFile(t *testing.T) {
	homePath, err := util.GetHomePath()
	assert.Nil(t, err)
	path := filepath.Join(homePath, "test1.txt")
	err = createFileForTest(path, "test1")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = appendContentToFile(path, "test1")
	assert.Nil(t, err)
	result, err := ioutil.ReadFile(path)
	assert.Nil(t, err)
	if err != nil {
		util.RemovePath(path)
	}
	assert.Equal(t, "test1\n\ntest1\n", string(result))
	util.RemovePath(path)
}

func TestRemoveContentFromFile(t *testing.T) {
	homePath, err := util.GetHomePath()
	assert.Nil(t, err)
	path := filepath.Join(homePath, "test2.txt")
	err = createFileForTest(path, "test2")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = removeContentFromFile(path, "test2")
	assert.Nil(t, err)
	result, err := ioutil.ReadFile(path)
	assert.Nil(t, err)
	if err != nil {
		util.RemovePath(path)
	}
	assert.Equal(t, util.NullString, string(result))
	util.RemovePath(path)
}

func TestAutoCompleteOperationHelp(t *testing.T) {
	write.Reset()
	autoCompleteOperationHelp(config.On, write)
	assert.Contains(t, write.String(), "开启自动补全功能")
	assert.Contains(t, write.String(), util.CliShortName+" auto-complete on")

	write.Reset()
	autoCompleteOperationHelp(config.Off, write)
	assert.Contains(t, write.String(), "关闭自动补全功能")
	assert.Contains(t, write.String(), util.CliShortName+" auto-complete off")
}

func TestAutoCompleteHelp(t *testing.T) {
	write.Reset()
	autoCompleteHelp(write)
	assert.Contains(t, write.String(), "Description:\n  开启和关闭自动补全")
	assert.Contains(t, write.String(), "Usage:\n  "+util.CliShortName+" auto-complete <operation>")
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "Available Operations:\n  on\n  off\n")
	}
}

func TestDoAutoCompleteCmd(t *testing.T) {
	write.Reset()
	context := model.InitializeNewCLIContext()
	context.Write = write
	DoAutoCompleteCmd(context)
	context.Command = &model.Command{Service: model.AutoCompleteOperate}
	params := []meta.InputParams{{}, {model.ParamHelp: &meta.InputParamValue{Value: util.NullString, HasParsed: true}},
		{model.Clear: &meta.InputParamValue{Value: util.NullString, HasParsed: true}}}
	for _, param := range params {
		context.InputParams = param
		DoAutoCompleteCmd(context)
		assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  开启和关闭自动补全")
		assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" auto-complete <operation>")
		if !util.IsWindows() {
			assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Available Operations:\n  on\n  off\n")
		}
	}

	context.Write.(*bytes.Buffer).Reset()
	context.Command.Operation = config.On
	context.InputParams = meta.InputParams{}
	DoAutoCompleteCmd(context)
	assert.Equal(t, util.NullString, write.String())

	context.Write.(*bytes.Buffer).Reset()
	context.Command.Operation = config.Off
	DoAutoCompleteCmd(context)
	assert.Equal(t, util.NullString, context.Write.(*bytes.Buffer).String())

	context.Write.(*bytes.Buffer).Reset()
	context.Command.Operation = config.On
	context.Command.IsHelp = true
	DoAutoCompleteCmd(context)
	assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  开启自动补全功能")
	assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" auto-complete on")

	context.Write.(*bytes.Buffer).Reset()
	context.Command.Operation = config.Off
	DoAutoCompleteCmd(context)
	assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Description:\n  关闭自动补全功能")
	assert.Contains(t, context.Write.(*bytes.Buffer).String(), "Usage:\n  "+util.CliShortName+" auto-complete off")

	context.Write.(*bytes.Buffer).Reset()
	context.Command.IsHelp = false
	context.InputParams = meta.InputParams{"test": &meta.InputParamValue{Value: "test", HasParsed: true}}
	DoAutoCompleteCmd(context)
	assert.Equal(t, util.NullString, context.Write.(*bytes.Buffer).String())
}
