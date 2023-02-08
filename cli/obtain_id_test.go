// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSetDomainIdByRemote(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}},
		&config.Profile{AuthMode: meta.AkSk, AccessKeyId: "testAK", SecretAccessKey: "testSK", Region: "cn-north-7"})
	setDomainIdByRemote(ctx)
	assert.Empty(t, ctx.Command.Profile.DomainId)
	ctx.Command.Conf.CustomProfile = &config.Profile{DomainId: "testDomainIdValueForNormalLength"}
	setDomainIdByRemote(ctx)
	assert.Equal(t, "testDomainIdValueForNormalLength", ctx.Command.Profile.DomainId)
}

func TestSetProjectIdByRemote(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}},
		&config.Profile{AuthMode: meta.AkSk, AccessKeyId: "testAK", SecretAccessKey: "testSK", Region: "cn-north-7"})
	regionValue := &meta.InputParam{Value: "cn-north-7", HasParsed: true}
	setProjectIdByRemote(ctx, regionValue)
	assert.Empty(t, ctx.Command.Profile.ProjectId)
	ctx.Command.Conf.CustomProfile = &config.Profile{ProjectId: "testDomainIdValueForNormalLength"}
	setProjectIdByRemote(ctx, regionValue)
	assert.Equal(t, "testDomainIdValueForNormalLength", ctx.Command.Profile.ProjectId)
}

func TestGetParentProjectIdFromRemote(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}},
		&config.Profile{AuthMode: meta.AkSk, AccessKeyId: "testAK", SecretAccessKey: "testSK", Region: util.NullString})
	regionValue := &meta.InputParam{Value: util.NullString, HasParsed: true}
	projectIdFromRemote, projectIdContext, err := getParentProjectIdFromRemote(ctx, regionValue)
	assert.Error(t, err, "Region parameter is empty.")
	assert.Empty(t, projectIdFromRemote)
	assert.Nil(t, projectIdContext)

	ctx.Command.Profile.Region = "cn-north-7"
	regionValue = &meta.InputParam{Value: "cn-north-7", HasParsed: true}
	projectIdFromRemote, projectIdContext, err = getParentProjectIdFromRemote(ctx, regionValue)
	assert.NotNil(t, err)
	assert.Empty(t, projectIdFromRemote)
	assert.Nil(t, projectIdContext)
}

func TestGetProjectIdsFromRemote(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}},
		&config.Profile{AuthMode: meta.AkSk, AccessKeyId: "testAK", SecretAccessKey: "testSK", Region: "cn-north-7"})
	regionValue := &meta.InputParam{Value: "cn-north-7", HasParsed: true}
	projectIdsFromRemote := GetProjectIdsFromRemote(ctx, regionValue)
	assert.Len(t, projectIdsFromRemote, 0)
}

func TestCreateProjectId(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}},
		&config.Profile{AuthMode: meta.AkSk, AccessKeyId: "testAK", SecretAccessKey: "testSK", Region: "cn-north-7"})
	projectId, err := createProjectId(ctx)
	assert.NotNil(t, err)
	assert.Empty(t, projectId)
}

func TestGetPublicRegionList(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}},
		&config.Profile{AuthMode: meta.AkSk, AccessKeyId: "testAK", SecretAccessKey: "testSK", Region: "cn-north-7"})
	publicRegionList, err := getPublicRegionList(ctx)
	assert.NotNil(t, err)
	assert.Nil(t, publicRegionList)
}

func TestSendRequestForId(t *testing.T) {
	response, err := sendRequestForId(&model.Context{})
	assert.Nil(t, response)
	assert.EqualError(t, err, "failed to obtain API details")
}

func TestParseDomainId(t *testing.T) {
	response := &http.Response{Body: io.NopCloser(strings.NewReader("test")), StatusCode: 200}
	domainId, err := parseDomainId(response)
	assert.Empty(t, domainId)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "invalid character")
	}

	response.Body = io.NopCloser(strings.NewReader("{\"test\":\"ss\"}"))
	domainId, err = parseDomainId(response)
	assert.Empty(t, domainId)
	assert.EqualError(t, err, "incorrect response body")

	response.Body = io.NopCloser(strings.NewReader("{\"domains\":[]}"))
	domainId, err = parseDomainId(response)
	assert.Empty(t, domainId)
	assert.EqualError(t, err, "the response body does not contain a domain ID")

	response.Body = io.NopCloser(strings.NewReader("{\"domains\":[\"testDomainId\",\"testDomainId\"]}"))
	domainId, err = parseDomainId(response)
	assert.Empty(t, domainId)
	assert.EqualError(t, err, "the response body contains multiple domain IDs")

	response.Body = io.NopCloser(strings.NewReader("{\"domains\":[\"testDomainId\"]}"))
	domainId, err = parseDomainId(response)
	assert.Empty(t, domainId)
	assert.EqualError(t, err, "the response body does not contain a domain ID")

	response.Body = io.NopCloser(strings.NewReader("{\"domains\":[{\"test\":\"DomainId\"}]}"))
	domainId, err = parseDomainId(response)
	assert.Empty(t, domainId)
	assert.EqualError(t, err, "the response body does not contain a domain ID")

	response.Body = io.NopCloser(strings.NewReader("{\"domains\":[{\"id\":\"DomainId\"}]}"))
	domainId, err = parseDomainId(response)
	assert.Equal(t, "DomainId", domainId)
	assert.Nil(t, err)
}

func TestParseProjectIdResponse(t *testing.T) {
	response := &http.Response{Body: io.NopCloser(strings.NewReader("test")), StatusCode: 200}
	projectId, err := parseProjectIdResponse(response)
	assert.Empty(t, projectId)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "invalid character")
	}

	response.Body = io.NopCloser(strings.NewReader("{\"test\":\"ss\"}"))
	projectId, err = parseProjectIdResponse(response)
	assert.Empty(t, projectId)
	assert.EqualError(t, err, "incorrect response body")

	response.Body = io.NopCloser(strings.NewReader("{\"projects\":\"ss\"}"))
	projectId, err = parseProjectIdResponse(response)
	assert.Empty(t, projectId)
	assert.EqualError(t, err, "the response body is not an array")

	response.Body = io.NopCloser(strings.NewReader("{\"projects\":[\"testProjectId\"]}"))
	projectId, err = parseProjectIdResponse(response)
	assert.Equal(t, []interface{}{"testProjectId"}, projectId)
	assert.Nil(t, err)
}

func TestParseChildProjectIds(t *testing.T) {
	projectIds := make(map[string]string)
	response := &http.Response{Body: io.NopCloser(strings.NewReader("test")), StatusCode: 200}
	parseChildProjectIds(response, &projectIds)
	assert.Empty(t, projectIds)

	response.Body = io.NopCloser(strings.NewReader("{\"projects\":[\"testProjectId\"]}"))
	parseChildProjectIds(response, &projectIds)
	assert.Empty(t, projectIds)

	response.Body = io.NopCloser(strings.NewReader("{\"projects\":[{\"test\":\"ProjectId\"}]}"))
	parseChildProjectIds(response, &projectIds)
	assert.Empty(t, projectIds)

	response.Body = io.NopCloser(strings.NewReader("{\"projects\":[{\"id\":\"ProjectId\"}]}"))
	parseChildProjectIds(response, &projectIds)
	assert.Equal(t, map[string]string{"ProjectId": util.NullString}, projectIds)

	response.Body = io.NopCloser(strings.NewReader("{\"projects\":[{\"id\":\"ProjectId\",\"name\":\"ProjectName\"}]}"))
	parseChildProjectIds(response, &projectIds)
	assert.Equal(t, map[string]string{"ProjectId": "ProjectName"}, projectIds)
}

func TestParseParentProjectId(t *testing.T) {
	response := &http.Response{Body: io.NopCloser(strings.NewReader("test")), StatusCode: 200}
	projectId, flag, err := parseParentProjectId(response)
	assert.Empty(t, projectId)
	assert.False(t, flag)
	assert.Contains(t, err.Error(), "invalid character")

	response.Body = io.NopCloser(strings.NewReader("{\"projects\":[]}"))
	projectId, flag, err = parseParentProjectId(response)
	assert.Empty(t, projectId)
	assert.True(t, flag)
	assert.Contains(t, err.Error(), "the response body does not contain a project ID")

	response.Body = io.NopCloser(strings.NewReader("{\"projects\":[\"s\",\"f\"]}"))
	projectId, flag, err = parseParentProjectId(response)
	assert.Empty(t, projectId)
	assert.False(t, flag)
	assert.Contains(t, err.Error(), "the response body contains multiple project IDs")

	response.Body = io.NopCloser(strings.NewReader("{\"projects\":[\"s\"]}"))
	projectId, flag, err = parseParentProjectId(response)
	assert.Empty(t, projectId)
	assert.False(t, flag)
	assert.Contains(t, err.Error(), "the response body does not contain a project ID")

	response.Body = io.NopCloser(strings.NewReader("{\"projects\":[{\"s\":\"f\"}]}"))
	projectId, flag, err = parseParentProjectId(response)
	assert.Empty(t, projectId)
	assert.False(t, flag)
	assert.Contains(t, err.Error(), "the response body does not contain a project ID")

	response.Body = io.NopCloser(strings.NewReader("{\"projects\":[{\"id\":\"testProjectId\"}]}"))
	projectId, flag, err = parseParentProjectId(response)
	assert.Equal(t, "testProjectId", projectId)
	assert.False(t, flag)
	assert.Nil(t, err)
}

func TestParseNewProjectId(t *testing.T) {
	response := &http.Response{Body: io.NopCloser(strings.NewReader("test")), StatusCode: 200}
	projectId, err := parseNewProjectId(response)
	assert.Empty(t, projectId)
	assert.Contains(t, err.Error(), "invalid character")

	response.Body = io.NopCloser(strings.NewReader("{\"test\":\"test\"}"))
	projectId, err = parseNewProjectId(response)
	assert.Empty(t, projectId)
	assert.Contains(t, err.Error(), "incorrect response body")

	response.Body = io.NopCloser(strings.NewReader("{\"project\":\"test\"}"))
	projectId, err = parseNewProjectId(response)
	assert.Empty(t, projectId)
	assert.Contains(t, err.Error(), "the response body does not contain a project ID")

	response.Body = io.NopCloser(strings.NewReader("{\"project\":{\"test\":\"testProjectId\"}}"))
	projectId, err = parseNewProjectId(response)
	assert.Empty(t, projectId)
	assert.Contains(t, err.Error(), "the response body does not contain a project ID")

	response.Body = io.NopCloser(strings.NewReader("{\"project\":{\"id\":\"testProjectId\"}}"))
	projectId, err = parseNewProjectId(response)
	assert.Equal(t, "testProjectId", projectId)
	assert.Nil(t, err)
}

func TestParsePublicRegionList(t *testing.T) {
	response := &http.Response{Body: io.NopCloser(strings.NewReader("test")), StatusCode: 200}
	regionList, err := parsePublicRegionList(response)
	assert.Empty(t, regionList)
	assert.Contains(t, err.Error(), "invalid character")

	response.Body = io.NopCloser(strings.NewReader("{\"test\":\"test\"}"))
	regionList, err = parsePublicRegionList(response)
	assert.Empty(t, regionList)
	assert.Contains(t, err.Error(), "incorrect response body")

	response.Body = io.NopCloser(strings.NewReader("{\"regions\":\"test\"}"))
	regionList, err = parsePublicRegionList(response)
	assert.Empty(t, regionList)
	assert.Contains(t, err.Error(), "incorrect response body")

	response.Body = io.NopCloser(strings.NewReader("{\"regions\":[\"test\"]}"))
	regionList, err = parsePublicRegionList(response)
	assert.Empty(t, regionList)
	assert.Contains(t, err.Error(), "incorrect response body")

	response.Body = io.NopCloser(strings.NewReader("{\"regions\":[{\"test\":\"testRegionId\"}]}"))
	regionList, err = parsePublicRegionList(response)
	assert.Empty(t, regionList)
	assert.Nil(t, err)

	response.Body = io.NopCloser(strings.NewReader("{\"regions\":[{\"id\":\"testRegionId\",\"type\":\"public\"}]}"))
	regionList, err = parsePublicRegionList(response)
	assert.Equal(t, []string{"testRegionId"}, regionList)
	assert.Nil(t, err)
}
