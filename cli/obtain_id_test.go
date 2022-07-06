// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "net/http"
    "strings"
    "testing"
)

var (
    tmpProfile = &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
        Region:          "xxx",
    }
)

func TestSetDomainIdByRemote(t *testing.T) {
    context := initializeNewCLIContext()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    setDomainIdByRemote(context, tmpProfile, regionValue)
    assert.Equal(t, util.NullString, tmpProfile.DomainId)
    context.command.customProfile = &config.Profile{DomainId: "domainIdxxxxxxxxxxxxxxxxxxxxx001"}
    setDomainIdByRemote(context, tmpProfile, regionValue)
    assert.Equal(t, "domainIdxxxxxxxxxxxxxxxxxxxxx001", tmpProfile.DomainId)
}

func TestSetProjectIdByRemote(t *testing.T) {
    context := initializeNewCLIContext()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    setProjectIdByRemote(context, tmpProfile, regionValue)
    assert.Equal(t, util.NullString, tmpProfile.ProjectId)
    context.command.customProfile = &config.Profile{ProjectId: "domainIdxxxxxxxxxxxxxxxxxxxxx001"}
    setProjectIdByRemote(context, tmpProfile, regionValue)
    assert.Equal(t, "domainIdxxxxxxxxxxxxxxxxxxxxx001", tmpProfile.ProjectId)
}

func TestGetParentProjectIdFromRemote(t *testing.T) {
    context := initializeNewCLIContext()
    regionValue := &meta.UserParamValue{Value: util.NullString, IsCustom: false, IsEncrypt: false, HasParsed: true}
    projectIdFromRemote, projectIdContext, err := getParentProjectIdFromRemote(context, tmpProfile, regionValue)
    assert.Nil(t, err)
    assert.Equal(t, util.NullString, projectIdFromRemote)
    assert.Nil(t, projectIdContext)

    regionValue = &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    projectIdFromRemote, projectIdContext, err = getParentProjectIdFromRemote(context, tmpProfile, regionValue)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, projectIdFromRemote)
    assert.Nil(t, projectIdContext)
}

func TestGetProjectIdsFromRemote(t *testing.T) {
    context := initializeNewCLIContext()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    projectIdsFromRemote := getProjectIdsFromRemote(context, tmpProfile, regionValue)
    assert.Len(t, projectIdsFromRemote, 0)
}

func TestCreateProjectId(t *testing.T) {
    context := initializeNewCLIContext()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    projectId, err := createProjectId(context, tmpProfile, regionValue)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, projectId)
}

func TestGetPublicRegionList(t *testing.T) {
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    publicRegionList, err := getPublicRegionList(tmpProfile, regionValue)
    assert.NotNil(t, err)
    assert.Nil(t, publicRegionList)
}

func TestSendRequestForId(t *testing.T) {
    context := &Context{}
    response, err := sendRequestForId(context)
    assert.Nil(t, response)
    assert.EqualError(t, err, "failed to obtain API details")
}

func TestGetResponseBodyMap(t *testing.T) {
    response := &http.Response{Body: io.NopCloser(strings.NewReader("test")), StatusCode: 200}
    bodyMap, err := getResponseBodyMap(response)
    assert.Nil(t, bodyMap)
    assert.Contains(t, err.Error(), "invalid character")
    response.Body = io.NopCloser(strings.NewReader("{\"ss\":\"bb\"}"))
    bodyMap, err = getResponseBodyMap(response)
    assert.Equal(t, map[string]interface{}{"ss": "bb"}, bodyMap)
    assert.Nil(t, err)
}

func TestParseDomainId(t *testing.T) {
    response := &http.Response{Body: io.NopCloser(strings.NewReader("test")), StatusCode: 200}
    domainId, err := parseDomainId(response)
    assert.Equal(t, util.NullString, domainId)
    assert.Contains(t, err.Error(), "invalid character")

    response.Body = io.NopCloser(strings.NewReader("{\"test\":\"ss\"}"))
    domainId, err = parseDomainId(response)
    assert.Equal(t, util.NullString, domainId)
    assert.EqualError(t, err, "incorrect response body")

    response.Body = io.NopCloser(strings.NewReader("{\"domains\":[]}"))
    domainId, err = parseDomainId(response)
    assert.Equal(t, util.NullString, domainId)
    assert.EqualError(t, err, "the response body does not contain a domain ID")

    response.Body = io.NopCloser(strings.NewReader("{\"domains\":[\"testDomainId\",\"testDomainId\"]}"))
    domainId, err = parseDomainId(response)
    assert.Equal(t, util.NullString, domainId)
    assert.EqualError(t, err, "the response body contains multiple domain IDs")

    response.Body = io.NopCloser(strings.NewReader("{\"domains\":[\"testDomainId\"]}"))
    domainId, err = parseDomainId(response)
    assert.Equal(t, util.NullString, domainId)
    assert.EqualError(t, err, "the response body does not contain a domain ID")

    response.Body = io.NopCloser(strings.NewReader("{\"domains\":[{\"test\":\"DomainId\"}]}"))
    domainId, err = parseDomainId(response)
    assert.Equal(t, util.NullString, domainId)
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
    assert.Contains(t, err.Error(), "invalid character")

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
    assert.Equal(t, util.NullString, projectId)
    assert.False(t, flag)
    assert.Contains(t, err.Error(), "invalid character")

    response.Body = io.NopCloser(strings.NewReader("{\"projects\":[]}"))
    projectId, flag, err = parseParentProjectId(response)
    assert.Equal(t, util.NullString, projectId)
    assert.True(t, flag)
    assert.Contains(t, err.Error(), "the response body does not contain a project ID")

    response.Body = io.NopCloser(strings.NewReader("{\"projects\":[\"s\",\"f\"]}"))
    projectId, flag, err = parseParentProjectId(response)
    assert.Equal(t, util.NullString, projectId)
    assert.False(t, flag)
    assert.Contains(t, err.Error(), "the response body contains multiple project IDs")

    response.Body = io.NopCloser(strings.NewReader("{\"projects\":[\"s\"]}"))
    projectId, flag, err = parseParentProjectId(response)
    assert.Equal(t, util.NullString, projectId)
    assert.False(t, flag)
    assert.Contains(t, err.Error(), "the response body does not contain a project ID")

    response.Body = io.NopCloser(strings.NewReader("{\"projects\":[{\"s\":\"f\"}]}"))
    projectId, flag, err = parseParentProjectId(response)
    assert.Equal(t, util.NullString, projectId)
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
    assert.Equal(t, util.NullString, projectId)
    assert.Contains(t, err.Error(), "invalid character")

    response.Body = io.NopCloser(strings.NewReader("{\"test\":\"test\"}"))
    projectId, err = parseNewProjectId(response)
    assert.Equal(t, util.NullString, projectId)
    assert.Contains(t, err.Error(), "incorrect response body")

    response.Body = io.NopCloser(strings.NewReader("{\"project\":\"test\"}"))
    projectId, err = parseNewProjectId(response)
    assert.Equal(t, util.NullString, projectId)
    assert.Contains(t, err.Error(), "the response body does not contain a project ID")

    response.Body = io.NopCloser(strings.NewReader("{\"project\":{\"test\":\"testProjectId\"}}"))
    projectId, err = parseNewProjectId(response)
    assert.Equal(t, util.NullString, projectId)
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
