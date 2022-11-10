// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"github.com/c-bata/go-prompt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strings"
	"testing"
)

func TestIsServiceValid(t *testing.T) {
	command := &model.Command{IsAutoComplete: false, Service: "hwcloudclitest", Conf: &config.Conf{Language: util.LangCn}}
	var err error
	for _, offline := range []string{util.TrueStr, util.FalseStr} {
		command.Conf.Offline = offline
		meta.SetMetadataPath(offline)
		err = isServiceValid(command)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, "HWCloudCliTest", command.Service)
		assert.Contains(t, command.ServiceCategory, "测试")
	}
}

func TestIsServiceValidForOffline(t *testing.T) {
	command := &model.Command{IsAutoComplete: false, Service: "hwcloudclitest"}
	setOfflineModeForTest()
	err := isServiceValidForOffline(command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "HWCloudCliTest", command.Service)
	assert.Contains(t, command.ServiceCategory, "测试")
	command.Service = "test"
	err = isServiceValidForOffline(command)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, command.Service)))
	setOnlineModeForTest()
}

func TestIsServiceValidForOnline(t *testing.T) {
	setOnlineModeForTest()
	util.RemovePath(meta.GetServicesMetaPath(false))
	command := &model.Command{IsAutoComplete: false}
	var err error
	for _, service := range []string{"hwcloudclitest", "HWCloudCliTest"} {
		command.Service = service
		err = isServiceValidForOnline(command)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, "HWCloudCliTest", command.Service)
		assert.Contains(t, command.ServiceCategory, "测试")
	}
	command.Service = "test"
	err = isServiceValidForOnline(command)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, command.Service)))
}

func TestMatchService(t *testing.T) {
	serviceDefinition := []meta.ServiceDefinition{
		{Service: prompt.Suggest{Text: "HWCloudCliTest"}, Category: "Test", IsGlobal: false},
		{Service: prompt.Suggest{Text: "VPC"}, Category: "网络", IsGlobal: false},
		{Service: prompt.Suggest{Text: "IAM"}, Category: "管理与部署", IsGlobal: true},
	}
	tempGlobal := config.IsGlobalService
	command := &model.Command{Service: "hwcloudclitest"}
	err := matchService(command, serviceDefinition)
	assert.Equal(t, "HWCloudCliTest", command.Service)
	assert.Equal(t, "Test", command.ServiceCategory)
	assert.Nil(t, err)
	assert.False(t, config.IsGlobalService)
	command = &model.Command{Service: "hwcloud"}
	err = matchService(command, serviceDefinition)
	assert.Equal(t, "hwcloud", command.Service)
	assert.Empty(t, command.ServiceCategory)
	assert.NotNil(t, err)
	assert.False(t, config.IsGlobalService)
	command = &model.Command{Service: "IAM"}
	err = matchService(command, serviceDefinition)
	assert.Equal(t, "IAM", command.Service)
	assert.Equal(t, "管理与部署", command.ServiceCategory)
	assert.Nil(t, err)
	assert.True(t, config.IsGlobalService)
	config.IsGlobalService = tempGlobal
}

func TestIsOperationValid(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest", Operation: "CreateDCSInstance", Conf: &config.Conf{Language: util.LangCn}}
	var err error
	for _, offline := range []string{util.TrueStr, util.FalseStr} {
		meta.SetMetadataPath(offline)
		command.Conf.Offline = offline
		_, err = isOperationValid(command)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, "CreateDCSInstance", strings.Split(command.Operation, util.RefSeparator)[0])
		assert.True(t, command.IsMultipleVersion)
	}
}

func TestIsOperationValidForOffline(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest", Operation: "CreateDCSInstance"}
	setOfflineModeForTest()
	_, err := isOperationValidForOffline(command)
	assert.Nil(t, err)
	command.Operation = "CreatedCS"
	_, err = isOperationValidForOffline(command)
	assert.NotNil(t, err)
	setOnlineModeForTest()
}

func TestIsOperationValidForOnline(t *testing.T) {
	apisName := meta.GetOperationsMetaPath("hwcloudclitesttriple", false)
	util.RemovePath(apisName)
	command := &model.Command{Service: "HWCloudCliTestTriple", Operation: "createfile"}
	_, err := isOperationValidForOnline(command)
	assert.Nil(t, err)
	assert.Equal(t, "CreateFile", command.Operation)
	assert.False(t, command.IsMultipleVersion)
	command.Operation = "createfile/v1"
	_, err = isOperationValidForOnline(command)
	assert.Nil(t, err)
	assert.Equal(t, "CreateFile", strings.Split(command.Operation, util.RefSeparator)[0])
	assert.False(t, command.IsMultipleVersion)

	command.Operation = "CreateFi"
	_, err = isOperationValidForOnline(command)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.Operation)))
	assert.False(t, command.IsMultipleVersion)

	util.RemovePath(apisName)
	command.Operation = "CreateFi"
	_, err = isOperationValidForOnline(command)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.Operation)))
	assert.False(t, command.IsMultipleVersion)
}

func TestMatchOperation(t *testing.T) {
	testCommand := buildCommandForTest()
	for _, service := range []string{"HWCloudCliTest", "HWCloudCliTestTriple"} {
		testCommand.Service = service
		operations, err := getServiceOperations(testCommand)
		assert.Nil(t, err)
		assert.NotNil(t, operations)
		if err != nil || len(operations.ApiList) == 0 {
			return
		}
		var api string
		var version string
		for operation, definition := range operations.ApiList {
			api = operation
			version = definition.Versions[0]
			break
		}
		testCommand.Operation = api
		err = matchOperation(testCommand, operations)
		assert.Nil(t, err)
		if testCommand.IsMultipleVersion {
			assert.Equal(t, api+util.RefSeparator+version, strings.ToLower(testCommand.Operation))
		} else {
			assert.Equal(t, api, strings.ToLower(testCommand.Operation))
		}
		testCommand.Operation = api + util.RefSeparator + version
		err = matchOperation(testCommand, operations)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, api+util.RefSeparator+version, strings.ToLower(testCommand.Operation))
	}
}

func TestCheckServiceAndOperation(t *testing.T) {
	context := model.InitializeNewCLIContext()
	context.Write = write
	flag := checkServiceAndOperation(context)
	assert.False(t, flag)
	assert.False(t, context.Command.IsMultipleVersion)

	context.Command.Service = "asdf"
	context.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(context)
	assert.False(t, flag)
	assert.False(t, context.Command.IsMultipleVersion)

	context.Command.Service = "HWCloudCliTest"
	context.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(context)
	assert.False(t, flag)
	assert.True(t, context.Command.IsMultipleVersion)

	context.InputParams = meta.InputParams{"limit": &meta.InputParamValue{Value: "10"}}
	flag = checkServiceAndOperation(context)
	assert.False(t, flag)

	context.Command.IsHelp = true
	context.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(context)
	assert.False(t, flag)
	assert.True(t, context.Command.IsMultipleVersion)

	context.Command.Operation = "BindServerVirtualIp"
	context.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(context)
	assert.False(t, flag)
	assert.True(t, context.Command.IsMultipleVersion)

	context.Command.Operation = "AddResource/v1"
	context.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(context)
	assert.True(t, flag)
	assert.True(t, context.Command.IsMultipleVersion)

	context.Command.Operation = util.NullString
	context.InputParams = meta.InputParams{"output": &meta.InputParamValue{Value: "json", IsCustom: false, IsEncrypt: false, HasParsed: true}}
	context.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(context)
	assert.False(t, flag)
	assert.True(t, context.Command.IsMultipleVersion)
	context.Write.(*bytes.Buffer).Reset()
}

func TestIsRegionValid(t *testing.T) {
	command := model.InitCommand()
	command.Service = "HWCloudCliTest"
	command.Operation = "CreateDCSInstance"
	err := isRegionValid(command, "br-iaas-odin1", util.NullString)
	assert.Nil(t, err)
	err = isRegionValid(command, "test", util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
		util.NewlineSeparator+"br-iaas-odin1")))
	command.IsHelp = true
	err = isRegionValid(command, util.NullString, util.NullString)
	assert.Nil(t, err)
	command.IsHelp = false
	err = isRegionValid(command, util.NullString, util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP)))
	command.Service = "HWCloudCliTest123"
	err = isRegionValid(command, "br-iaas-odin1", config.RegionWithCli)
	assert.NotNil(t, err)
	setOfflineModeForTest()
	err = isRegionValid(command, "br-iaas-odin1", config.RegionWithCli)
	assert.NotNil(t, err)
	setOnlineModeForTest()
}

func TestIsRegionValidForOnline(t *testing.T) {
	meta.SetMetadataPath(util.FalseStr)
	command := &model.Command{Service: "HWCloudCliTest", Operation: "CreateDCSInstance", Conf: &config.Conf{Language: util.LangCn, Offline: util.FalseStr}}
	err := isRegionValidForOnline(command, "br-iaas-odin1", util.NullString)
	assert.Nil(t, err)
	err = isRegionValidForOnline(command, "test", util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
		util.NewlineSeparator+"br-iaas-odin1")))
	command.Service = "HWCloudCliTest123"
	err = isRegionValidForOnline(command, "br-iaas-odin1", config.RegionWithCli)
	assert.NotNil(t, err)

}

func TestIsRegionValidForOffline(t *testing.T) {
	meta.SetMetadataPath(util.TrueStr)
	command := &model.Command{Service: "HWCloudCliTest", Operation: "CreateDCSInstance", Conf: &config.Conf{Language: util.LangCn, Offline: util.TrueStr}}
	err := isRegionValidForOffline(command, "br-iaas-odin1", util.NullString)
	assert.Nil(t, err)
	err = isRegionValidForOffline(command, "test", util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
		util.NewlineSeparator+"br-iaas-odin1")))
	command.Service = "HWCloudCliTest123"
	err = isRegionValidForOffline(command, "br-iaas-odin1", config.RegionWithCli)
	assert.NotNil(t, err)
}

func TestCheckRegionAndAssignHost(t *testing.T) {
	command := &model.Command{}
	endpoints := &meta.EndpointList{GroupList: []meta.EndpointDefinition{
		{Region: "test1", Endpoint: "test1.endpoint.xx", GroupId: "testGroupId1"}, {Region: "test2", Endpoint: "test2.endpoint.xx", GroupId: "testGroupId2"}}}
	err := checkRegionAndAssignHost(command, endpoints, "test1", config.RegionWithCli)
	assert.Nil(t, err)
	err = checkRegionAndAssignHost(command, endpoints, "test", config.RegionWithCli)
	assert.NotNil(t, err)
	command.Service = model.IamServer
	err = checkRegionAndAssignHost(command, endpoints, "test2", config.RegionWithCli)
	assert.Nil(t, err)
	assert.Equal(t, "test2.endpoint.xx", command.Host)
	err = checkRegionAndAssignHost(command, endpoints, "test", config.RegionWithCli)
	assert.NotNil(t, err)
}

func TestRegionErrorMessage(t *testing.T) {
	endpoints := &meta.EndpointList{GroupList: []meta.EndpointDefinition{
		{Region: "test1", GroupId: "testGroupId1", Endpoint: "test1.endpoint.xx"}, {Region: "test2", GroupId: "testGroupId1", Endpoint: "test2.endpoint.xx"}}}
	err := regionErrorMessage(endpoints, config.Region)
	assert.NotNil(t, err)
	regionStr := "\ntest1\ntest2"
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.Region, regionStr)))

	err = regionErrorMessage(endpoints, config.RegionWithCli)
	assert.NotNil(t, err)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionWithCli, regionStr)))

	err = regionErrorMessage(endpoints, util.NullString)
	assert.NotNil(t, err)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED, regionStr)))
}
