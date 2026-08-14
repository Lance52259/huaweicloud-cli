// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"github.com/c-bata/go-prompt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
	"strings"
	"testing"
)

func setOnlineModeForTest() {
	common.SetMetadataPath(util.FalseStr)
}

func setOfflineModeForTest() {
	common.SetMetadataPath(util.TrueStr)
}

func TestIsServiceValid(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "hwcloudclitest"
	for _, offline := range []string{util.TrueStr, util.FalseStr} {
		ctx.Command.Conf.Configuration.Offline = offline
		common.SetMetadataPath(offline)
		err = isServiceValid(ctx.Command)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, "HWCloudCliTest", ctx.Command.Service)
		assert.Contains(t, ctx.Command.ServiceCategory, "测试")
	}
}

func TestIsServiceValidForOffline(t *testing.T) {
	cmd := model.NewCommand()
	cmd.Service = "hwcloudclitest"
	setOfflineModeForTest()
	err := isServiceValidForOffline(cmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "HWCloudCliTest", cmd.Service)
	assert.Contains(t, cmd.ServiceCategory, "测试")
	cmd.Service = "testNotExistService"
	err = isServiceValidForOffline(cmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, cmd.Service)))
	setOnlineModeForTest()
}

func TestIsServiceValidForOnline(t *testing.T) {
	setOnlineModeForTest()
	util.RemovePath(common.GetServicesMetaPath(false))
	cmd := model.NewCommand()
	var err error
	for _, service := range []string{"hwcloudclitest", "HWCloudCliTest"} {
		cmd.Service = service
		err = isServiceValidForOnline(cmd)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, "HWCloudCliTest", cmd.Service)
		assert.Contains(t, cmd.ServiceCategory, "测试")
	}
	cmd.Service = "testNotExistService"
	err = isServiceValidForOnline(cmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, cmd.Service)))
}

func TestMatchService(t *testing.T) {
	serviceDefinition := []resource.ServiceDefinition{
		{Service: prompt.Suggest{Text: "HWCloudCliTest"}, Category: "Test", IsGlobal: false},
		{Service: prompt.Suggest{Text: "VPC"}, Category: "网络", IsGlobal: false},
		{Service: prompt.Suggest{Text: "IAM"}, Category: "管理与部署", IsGlobal: true}}
	cmd := model.NewCommand()
	cmd.Service = "hwcloudclitest"
	err := matchService(cmd, serviceDefinition)
	assert.Equal(t, "HWCloudCliTest", cmd.Service)
	assert.Equal(t, "Test", cmd.ServiceCategory)
	assert.Nil(t, err)
	assert.False(t, config.IsGlobalService)
	cmd = model.NewCommand()
	cmd.Service = "hwcloud"
	err = matchService(cmd, serviceDefinition)
	assert.Equal(t, "hwcloud", cmd.Service)
	assert.Equal(t, util.NullString, cmd.ServiceCategory)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, cmd.Service)))
	assert.False(t, config.IsGlobalService)
	cmd = model.NewCommand()
	cmd.Service = "IAM"
	err = matchService(cmd, serviceDefinition)
	assert.Equal(t, "IAM", cmd.Service)
	assert.Equal(t, "管理与部署", cmd.ServiceCategory)
	assert.Nil(t, err)
	assert.True(t, config.IsGlobalService)
	config.IsGlobalService = false
}

func TestIsOperationValid(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "CreateDCSInstance"
	for _, offline := range []string{util.TrueStr, util.FalseStr} {
		common.SetMetadataPath(offline)
		ctx.Command.Conf.Configuration.Offline = offline
		_, err = isOperationValid(ctx.Command)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, "CreateDCSInstance", strings.Split(ctx.Command.Operation, util.RefSeparator)[0])
		assert.True(t, ctx.Command.IsMultipleVersion)
	}
}

func TestIsOperationValidForOffline(t *testing.T) {
	cmd := model.NewCommand()
	cmd.Service = "HWCloudCliTest"
	cmd.Operation = "CreateDCSInstance"
	setOfflineModeForTest()
	_, err := isOperationValidForOffline(cmd)
	assert.Nil(t, err)
	cmd.Operation = "CreatedCS"
	_, err = isOperationValidForOffline(cmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, cmd.Operation)))
	setOnlineModeForTest()
}

func TestIsOperationValidForOnline(t *testing.T) {
	apisName := common.GetOperationsMetaPath("hwcloudclitesttriple", false)
	util.RemovePath(apisName)
	cmd := model.NewCommand()
	cmd.Service = "HWCloudCliTestTriple"
	cmd.Operation = "createfile"
	_, err := isOperationValidForOnline(cmd)
	assert.Nil(t, err)
	assert.Equal(t, "CreateFile", cmd.Operation)
	assert.False(t, cmd.IsMultipleVersion)
	cmd.Operation = "createfile/v1"
	_, err = isOperationValidForOnline(cmd)
	assert.Nil(t, err)
	assert.Equal(t, "CreateFile", strings.Split(cmd.Operation, util.RefSeparator)[0])
	assert.False(t, cmd.IsMultipleVersion)

	cmd.Operation = "CreateFi"
	_, err = isOperationValidForOnline(cmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, cmd.Operation)))
	assert.False(t, cmd.IsMultipleVersion)

	util.RemovePath(apisName)
	cmd.Operation = "CreateFi"
	_, err = isOperationValidForOnline(cmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, cmd.Operation)))
	assert.False(t, cmd.IsMultipleVersion)
}

func buildCommandForTest() (*model.Command, error) {
	ctx, err := prepareContextForTest(&config.Profile{AccessKeyId: config.SecureBytes("testak"), SecretAccessKey: config.SecureBytes("testsk"), Region: "cn-north-7"})
	if err != nil {
		return nil, err
	}
	return ctx.Command, nil
}

func TestMatchOperation(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{AccessKeyId: config.SecureBytes("testak"), SecretAccessKey: config.SecureBytes("testsk"), Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	for _, service := range []string{"HWCloudCliTest", "HWCloudCliTestTriple"} {
		ctx.Command.Service = service
		operations, err := resource.GetServiceOperations(ctx.Command)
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
		ctx.Command.Operation = api
		err = matchOperation(ctx.Command, operations)
		assert.Nil(t, err)
		if ctx.Command.IsMultipleVersion {
			assert.Equal(t, api+util.RefSeparator+version, strings.ToLower(ctx.Command.Operation))
		} else {
			assert.Equal(t, api, strings.ToLower(ctx.Command.Operation))
		}
		ctx.Command.Operation = api + util.RefSeparator + version
		err = matchOperation(ctx.Command, operations)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, api+util.RefSeparator+version, strings.ToLower(ctx.Command.Operation))
	}
}

func TestCheckServiceAndOperation(t *testing.T) {
	ctx := model.NewContext()
	ctx.Write = write
	flag := checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.False(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Service = "testNotExistService"
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.False(t, ctx.Command.IsMultipleVersion)

	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)

	ctx.InputParams = common.InputParams{"limit": &common.InputParam{Value: "10"}}
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)

	ctx.Command.SetHelp(true)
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
	ctx.InputParams = common.InputParams{"output": &common.InputParam{Value: "json", IsCustom: false, IsEncrypt: false, HasParsed: true}}
	ctx.Command.IsMultipleVersion = false
	flag = checkServiceAndOperation(ctx)
	assert.False(t, flag)
	assert.True(t, ctx.Command.IsMultipleVersion)
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestIsRegionValid(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "CreateDCSInstance"
	err = isRegionValid(ctx.Command, "br-iaas-odin1", util.NullString)
	assert.Nil(t, err)
	err = isRegionValid(ctx.Command, "test", util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
		util.NewlineSeparator+"br-iaas-odin1")))
	ctx.Command.SetHelp(true)
	err = isRegionValid(ctx.Command, util.NullString, util.NullString)
	assert.Nil(t, err)
	ctx.Command.SetHelp(false)
	err = isRegionValid(ctx.Command, util.NullString, util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INPUT_VALID_REGION_TIPS)))
	ctx.Command.Service = "HWCloudCliTest123"
	err = isRegionValid(ctx.Command, "br-iaas-odin1", config.RegionParam)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
	setOfflineModeForTest()
	err = isRegionValid(ctx.Command, "br-iaas-odin1", config.RegionParam)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
	setOnlineModeForTest()
}

func TestIsRegionValidForOnline(t *testing.T) {
	common.SetMetadataPath(util.FalseStr)
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "CreateDCSInstance"
	err = isRegionValidForOnline(ctx.Command, "br-iaas-odin1", util.NullString)
	assert.Nil(t, err)
	err = isRegionValidForOnline(ctx.Command, "test", util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
		util.NewlineSeparator+"br-iaas-odin1")))
	ctx.Command.Service = "HWCloudCliTest123"
	err = isRegionValidForOnline(ctx.Command, "br-iaas-odin1", config.RegionParam)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
}

func TestIsRegionValidForOffline(t *testing.T) {
	common.SetMetadataPath(util.TrueStr)
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "CreateDCSInstance"
	err = isRegionValidForOffline(ctx.Command, "br-iaas-odin1", util.NullString)
	assert.Nil(t, err)
	err = isRegionValidForOffline(ctx.Command, "test", util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
		util.NewlineSeparator+"br-iaas-odin1")))
	ctx.Command.Service = "HWCloudCliTest123"
	err = isRegionValidForOffline(ctx.Command, "br-iaas-odin1", config.RegionParam)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, util.NullString))
	}
}

func TestCheckRegionAndAssignHost(t *testing.T) {
	command := model.NewCommand()
	endpoints := &resource.EndpointList{GroupList: []resource.EndpointDefinition{
		{Region: "test1", Endpoints: []string{"test1.endpoint.xx"}, GroupId: "testGroupId1"},
		{Region: "test2", Endpoints: []string{"test2.endpoint.xx"}, GroupId: "testGroupId2"}}}
	err := checkRegionAndAssignHost(command, endpoints, "test1", config.RegionParam)
	assert.Nil(t, err)
	err = checkRegionAndAssignHost(command, endpoints, "test", config.RegionParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionParam, "\ntest1\ntest2")))
	command.Service = model.IamServer
	err = checkRegionAndAssignHost(command, endpoints, "test2", config.RegionParam)
	assert.Nil(t, err)
	assert.Equal(t, []string{"test2.endpoint.xx"}, command.HostList)
	err = checkRegionAndAssignHost(command, endpoints, "test", config.RegionParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionParam, "\ntest1\ntest2")))
}

func TestRegionErrorMessage(t *testing.T) {
	endpoints := &resource.EndpointList{GroupList: []resource.EndpointDefinition{
		{Region: "test1", GroupId: "testGroupId1", Endpoints: []string{"test1.endpoint.xx"}},
		{Region: "test2", GroupId: "testGroupId1", Endpoints: []string{"test2.endpoint.xx"}}}}
	err := regionErrorMessage(endpoints, config.RegionOldParam)
	regionStr := "\ntest1\ntest2"
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionOldParam, regionStr)))

	err = regionErrorMessage(endpoints, config.RegionParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionParam, regionStr)))

	err = regionErrorMessage(endpoints, util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED, regionStr)))
}

func TestGetRegionsFromEndpoints(t *testing.T) {
	endpoints := &resource.EndpointList{}
	regions := getRegionsFromEndpoints(endpoints)
	assert.True(t, len(regions) == 0)
	endpoints.GroupList = []resource.EndpointDefinition{
		{Region: "test1", GroupId: "testGroupId1", Endpoints: []string{"test1.endpoint.xx"}},
		{Region: "test1", GroupId: "testGroupId2", Endpoints: []string{"test2.endpoint.xx"}},
		{Region: "test2", GroupId: "testGroupId2", Endpoints: []string{"test3.endpoint.xx"}},
	}
	regions = getRegionsFromEndpoints(endpoints)
	assert.Len(t, regions, 2)
}
