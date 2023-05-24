// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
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
	command := &model.Command{
		IsAutoComplete: false,
		Service:        "hwcloudclitest",
		Conf:           &config.Conf{Configuration: &config.Configuration{}}}
	var err error
	for _, offline := range []string{util.TrueStr, util.FalseStr} {
		command.Conf.Configuration.Offline = offline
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
		{Service: prompt.Suggest{Text: "IAM"}, Category: "管理与部署", IsGlobal: true}}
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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, command.Service)))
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
	command := &model.Command{
		Service:   "HWCloudCliTest",
		Operation: "CreateDCSInstance",
		Conf:      &config.Conf{Configuration: &config.Configuration{}}}
	var err error
	for _, offline := range []string{util.TrueStr, util.FalseStr} {
		meta.SetMetadataPath(offline)
		command.Conf.Configuration.Offline = offline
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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.Operation)))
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
	ctx := model.InitializeNewCLIContext()
	ctx.Write = write
	flag := checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.False(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Service = "test"
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.False(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)

	ctx.InputParams = meta.InputParams{"limit": &meta.InputParam{Value: "10"}}
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)

	ctx.Command.IsHelp = true
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Operation = "BindServerVirtualIp"
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Operation = "AddResource/v1"
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.True(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Operation = util.NullString
	ctx.InputParams = meta.InputParams{"output": &meta.InputParam{Value: "json", IsCustom: false, IsEncrypt: false, HasParsed: true}}
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestIsRegionValid(t *testing.T) {
	command := &model.Command{Conf: &config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr}}}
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
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
	setOfflineModeForTest()
	err = isRegionValid(command, "br-iaas-odin1", config.RegionWithCli)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
	setOnlineModeForTest()
}

func TestIsRegionValidForOnline(t *testing.T) {
	meta.SetMetadataPath(util.FalseStr)
	command := &model.Command{
		Service:   "HWCloudCliTest",
		Operation: "CreateDCSInstance",
		Conf:      &config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr}}}
	err := isRegionValidForOnline(command, "br-iaas-odin1", util.NullString)
	assert.Nil(t, err)
	err = isRegionValidForOnline(command, "test", util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
		util.NewlineSeparator+"br-iaas-odin1")))
	command.Service = "HWCloudCliTest123"
	err = isRegionValidForOnline(command, "br-iaas-odin1", config.RegionWithCli)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
}

func TestIsRegionValidForOffline(t *testing.T) {
	meta.SetMetadataPath(util.TrueStr)
	command := &model.Command{
		Service:   "HWCloudCliTest",
		Operation: "CreateDCSInstance",
		Conf:      &config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr}}}
	err := isRegionValidForOffline(command, "br-iaas-odin1", util.NullString)
	assert.Nil(t, err)
	err = isRegionValidForOffline(command, "test", util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
		util.NewlineSeparator+"br-iaas-odin1")))
	command.Service = "HWCloudCliTest123"
	err = isRegionValidForOffline(command, "br-iaas-odin1", config.RegionWithCli)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, util.NullString))
	}
}

func TestCheckRegionAndAssignHost(t *testing.T) {
	command := &model.Command{}
	endpoints := &meta.EndpointList{GroupList: []meta.EndpointDefinition{
		{Region: "test1", Endpoints: []string{"test1.endpoint.xx"}, GroupId: "testGroupId1"},
		{Region: "test2", Endpoints: []string{"test2.endpoint.xx"}, GroupId: "testGroupId2"}}}
	err := checkRegionAndAssignHost(command, endpoints, "test1", config.RegionWithCli)
	assert.Nil(t, err)
	err = checkRegionAndAssignHost(command, endpoints, "test", config.RegionWithCli)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionWithCli, "\ntest1\ntest2")))
	command.Service = model.IamServer
	err = checkRegionAndAssignHost(command, endpoints, "test2", config.RegionWithCli)
	assert.Nil(t, err)
	assert.Equal(t, []string{"test2.endpoint.xx"}, command.HostList)
	err = checkRegionAndAssignHost(command, endpoints, "test", config.RegionWithCli)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionWithCli, "\ntest1\ntest2")))
}

func TestRegionErrorMessage(t *testing.T) {
	endpoints := &meta.EndpointList{GroupList: []meta.EndpointDefinition{
		{Region: "test1", GroupId: "testGroupId1", Endpoints: []string{"test1.endpoint.xx"}},
		{Region: "test2", GroupId: "testGroupId1", Endpoints: []string{"test2.endpoint.xx"}}}}
	err := regionErrorMessage(endpoints, config.Region)
	regionStr := "\ntest1\ntest2"
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.Region, regionStr)))

	err = regionErrorMessage(endpoints, config.RegionWithCli)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionWithCli, regionStr)))

	err = regionErrorMessage(endpoints, util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED, regionStr)))
}
