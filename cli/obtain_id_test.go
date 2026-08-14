// Copyright (c) Huawei Technologies Co., Ltd. 2021-2024. All rights reserved.
package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

func TestSetDomainIdByRemote(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{AuthMode: common.AkSk, AccessKeyId: config.SecureBytes("testAK"),
		SecretAccessKey: config.SecureBytes("testSK"), Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	setDomainIdByRemote(ctx)
	assert.Equal(t, util.NullString, ctx.Command.Profile.DomainId)
	ctx.Command.Conf.CustomProfile = &config.Profile{DomainId: "testDomainIdValueForNormalLength"}
	setDomainIdByRemote(ctx)
	assert.Equal(t, "testDomainIdValueForNormalLength", ctx.Command.Profile.DomainId)
}

func TestSetProjectIdByRemote(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{AuthMode: common.AkSk, AccessKeyId: config.SecureBytes("testAK"), SecretAccessKey: config.SecureBytes("testSK"), Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	regionValue := &common.InputParam{Value: "cn-north-7", HasParsed: true}
	setProjectIdByRemote(ctx, regionValue)
	assert.Equal(t, util.NullString, ctx.Command.Profile.ProjectId)
	ctx.Command.Conf.CustomProfile = &config.Profile{ProjectId: "testDomainIdValueForNormalLength"}
	setProjectIdByRemote(ctx, regionValue)
	assert.Equal(t, "testDomainIdValueForNormalLength", ctx.Command.Profile.ProjectId)
}

func TestGetParentProjectIdFromRemote(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{AuthMode: common.AkSk, AccessKeyId: config.SecureBytes("testAK"), SecretAccessKey: config.SecureBytes("testSK"), Region: util.NullString})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	regionValue := &common.InputParam{Value: util.NullString, HasParsed: true}
	projectIdFromRemote, projectIdContext, err := getParentProjectIdFromRemote(ctx, regionValue)
	util.EqualError(t, err, "region parameter is empty")

	assert.Equal(t, util.NullString, projectIdFromRemote)
	assert.Nil(t, projectIdContext)

	ctx.Command.Profile.Region = "cn-north-7"
	regionValue = &common.InputParam{Value: "cn-north-7", HasParsed: true}
	projectIdFromRemote, projectIdContext, err = getParentProjectIdFromRemote(ctx, regionValue)
	assert.NotNil(t, err)
	assert.Equal(t, util.NullString, projectIdFromRemote)
	assert.Nil(t, projectIdContext)
}

func TestGetProjectIdsFromRemote(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{AuthMode: common.AkSk, AccessKeyId: config.SecureBytes("testAK"), SecretAccessKey: config.SecureBytes("testSK"), Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	regionValue := &common.InputParam{Value: "cn-north-7", HasParsed: true}
	projectIdsFromRemote := GetProjectIdsFromRemote(ctx, regionValue)
	assert.Len(t, projectIdsFromRemote, 0)
}

func TestCreateProjectId(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{AuthMode: common.AkSk, AccessKeyId: config.SecureBytes("testAK"), SecretAccessKey: config.SecureBytes("testSK"), Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	projectId, err := createProjectId(ctx)
	assert.NotNil(t, err)
	assert.Equal(t, util.NullString, projectId)
}

func TestGetPublicRegionList(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{AuthMode: common.AkSk, AccessKeyId: config.SecureBytes("testAK"), SecretAccessKey: config.SecureBytes("testSK"), Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	publicRegionList, err := getPublicRegionList(ctx)
	assert.NotNil(t, err)
	assert.Nil(t, publicRegionList)
}

func TestSendRequestForId(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command = nil
	response, err := sendRequestForId(ctx)
	assert.Empty(t, response)
	util.EqualError(t, err, "failed to obtain API details")
}

func TestParseDomainId(t *testing.T) {
	response := map[string]interface{}{"test": "ss"}
	domainId, err := parseDomainId(response)
	assert.Equal(t, util.NullString, domainId)
	util.EqualError(t, err, "incorrect response body")

	response = map[string]interface{}{"domains": []interface{}{}}
	domainId, err = parseDomainId(response)
	assert.Equal(t, util.NullString, domainId)
	util.EqualError(t, err, "response body does not contain a domain ID")

	response = map[string]interface{}{"domains": []interface{}{"testDomainId", "testDomainId"}}
	domainId, err = parseDomainId(response)
	assert.Equal(t, util.NullString, domainId)
	util.EqualError(t, err, "response body contains multiple domain IDs")

	response = map[string]interface{}{"domains": []interface{}{"testDomainId"}}
	domainId, err = parseDomainId(response)
	assert.Equal(t, util.NullString, domainId)
	util.EqualError(t, err, "response body does not contain a domain ID")

	response = map[string]interface{}{"domains": []interface{}{map[string]interface{}{"test": "DomainId"}}}
	domainId, err = parseDomainId(response)
	assert.Equal(t, util.NullString, domainId)
	util.EqualError(t, err, "response body does not contain a domain ID")

	response = map[string]interface{}{"domains": []interface{}{map[string]interface{}{"id": "DomainId"}}}
	domainId, err = parseDomainId(response)
	assert.Equal(t, "DomainId", domainId)
	assert.Nil(t, err)
}

func TestParseProjectIdResponse(t *testing.T) {
	response := map[string]interface{}{"test": "ss"}
	projectId, err := parseProjectIdResponse(response)
	assert.Len(t, projectId, 0)
	util.EqualError(t, err, "incorrect response body")

	response = map[string]interface{}{"projects": "ss"}
	projectId, err = parseProjectIdResponse(response)
	assert.Len(t, projectId, 0)
	util.EqualError(t, err, "response body is not an array")

	response = map[string]interface{}{"projects": []interface{}{"testProjectId"}}
	projectId, err = parseProjectIdResponse(response)
	assert.Equal(t, []interface{}{"testProjectId"}, projectId)
	assert.Nil(t, err)
}

func TestParseChildProjectIds(t *testing.T) {
	projectIds := make(map[string]string)
	response := map[string]interface{}{"projects": []interface{}{"testProjectId"}}
	parseChildProjectIds(response, &projectIds)
	assert.Len(t, projectIds, 0)

	response = map[string]interface{}{"projects": []interface{}{map[string]interface{}{"test": "ProjectId"}}}
	parseChildProjectIds(response, &projectIds)
	assert.Len(t, projectIds, 0)

	response = map[string]interface{}{"projects": []interface{}{map[string]interface{}{"id": "ProjectId"}}}
	parseChildProjectIds(response, &projectIds)
	assert.Equal(t, map[string]string{"ProjectId": util.NullString}, projectIds)

	response = map[string]interface{}{"projects": []interface{}{map[string]interface{}{"id": "ProjectId", "name": "ProjectName"}}}
	parseChildProjectIds(response, &projectIds)
	assert.Equal(t, map[string]string{"ProjectId": "ProjectName"}, projectIds)
}

func TestParseParentProjectId(t *testing.T) {
	response := map[string]interface{}{"projects": []interface{}{}}
	projectId, flag, err := parseParentProjectId(response)
	assert.Equal(t, util.NullString, projectId)
	assert.True(t, flag)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "response body does not contain a project ID")
	}

	response = map[string]interface{}{"projects": []interface{}{}}
	response["projects"] = []interface{}{"s", "f"}
	projectId, flag, err = parseParentProjectId(response)
	assert.Equal(t, util.NullString, projectId)
	assert.False(t, flag)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "response body contains multiple project IDs")
	}

	response = map[string]interface{}{"projects": []interface{}{"s"}}
	projectId, flag, err = parseParentProjectId(response)
	assert.Equal(t, util.NullString, projectId)
	assert.False(t, flag)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "response body does not contain a project ID")
	}

	response = map[string]interface{}{"projects": []interface{}{map[string]interface{}{"s": "f"}}}
	projectId, flag, err = parseParentProjectId(response)
	assert.Equal(t, util.NullString, projectId)
	assert.False(t, flag)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "response body does not contain a project ID")
	}

	response = map[string]interface{}{"projects": []interface{}{map[string]interface{}{"id": "testProjectId"}}}
	projectId, flag, err = parseParentProjectId(response)
	assert.Equal(t, "testProjectId", projectId)
	assert.False(t, flag)
	assert.Nil(t, err)
}

func TestParseNewProjectId(t *testing.T) {
	response := map[string]interface{}{"test": "test"}
	projectId, err := parseNewProjectId(response)
	assert.Equal(t, util.NullString, projectId)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "incorrect response body")
	}

	response = map[string]interface{}{"project": "test"}
	projectId, err = parseNewProjectId(response)
	assert.Equal(t, util.NullString, projectId)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "response body does not contain a project ID")
	}

	response = map[string]interface{}{"project": map[string]interface{}{"test": "testProjectId"}}
	projectId, err = parseNewProjectId(response)
	assert.Equal(t, util.NullString, projectId)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "response body does not contain a project ID")
	}

	response = map[string]interface{}{"project": map[string]interface{}{"id": "testProjectId"}}
	projectId, err = parseNewProjectId(response)
	assert.Equal(t, "testProjectId", projectId)
	assert.Nil(t, err)
}

func TestParsePublicRegionList(t *testing.T) {
	response := map[string]interface{}{"test": "test"}
	regionList, err := parsePublicRegionList(response)
	assert.Len(t, regionList, 0)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "incorrect response body")
	}

	response = map[string]interface{}{"regions": "test"}
	regionList, err = parsePublicRegionList(response)
	assert.Len(t, regionList, 0)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "incorrect response body")
	}

	response = map[string]interface{}{"regions": []interface{}{"test"}}
	regionList, err = parsePublicRegionList(response)
	assert.Len(t, regionList, 0)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "incorrect response body")
	}

	response = map[string]interface{}{"regions": []interface{}{map[string]interface{}{"test": "testRegionId"}}}
	regionList, err = parsePublicRegionList(response)
	assert.Len(t, regionList, 0)
	assert.Nil(t, err)

	response = map[string]interface{}{"regions": []interface{}{map[string]interface{}{"id": []interface{}{"test"}, "type": "public"}}}
	regionList, err = parsePublicRegionList(response)
	assert.Len(t, regionList, 0)
	assert.Nil(t, err)

	response = map[string]interface{}{"regions": []interface{}{map[string]interface{}{"id": "testRegionId", "type": "public"}}}
	regionList, err = parsePublicRegionList(response)
	assert.Equal(t, []string{"testRegionId"}, regionList)
	assert.Nil(t, err)
}
