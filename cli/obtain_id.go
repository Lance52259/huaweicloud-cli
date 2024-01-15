// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2021-2024. All rights reserved.
package cli

import (
	"bytes"
	"errors"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
	"strings"
)

const (
	getProjectIdApi    = "KeystoneListProjects/v3"
	createProjectIdApi = "KeystoneCreateProject/v3"
	getDomainIdApi     = "KeystoneListAuthDomains/v3"
	listRegionsApi     = "KeystoneListRegions/v3"
)

func sendRequestForId(ctx *model.Context) (map[string]interface{}, error) {
	dataMap := make(map[string]interface{})
	if ctx == nil || ctx.Command == nil {
		return dataMap, errors.New("failed to obtain API details")
	}
	var err error
	var bodyStr string
	cliRequest := model.GetCliRequestFromCtx(ctx)
	if err = buildQuery(ctx, &cliRequest); err != nil {
		return dataMap, err
	}
	if bodyStr, err = util.ConvertMapToJsonStr(cliRequest.Body); err != nil {
		return dataMap, errors.New("failed to build request body. Cause: " + err.Error())
	}

	var url string
	var debugUrl string
	var req *http.Request
	var rsp *http.Response
	for _, host := range cliRequest.HostList {
		url = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
		debugUrl = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, ctx.DebugRequest.Query)
		if req, err = http.NewRequest(cliRequest.Method, url, bytes.NewBuffer([]byte(bodyStr))); err != nil {
			util.CLIDebug("failed to build request body. Cause: " + err.Error())
			continue
		}
		util.CLIDebug("RequestUrl: " + debugUrl)
		if err = model.GetCred(req, ctx.Command.Profile, ctx.Command.Profile.AuthMode); err != nil {
			return dataMap, err
		}
		if rsp, err = model.SendRequest(req, 1, false); err != nil {
			util.CLIDebug("failed to send request. Cause: " + err.Error())
			continue
		}
		if dataMap, err = model.GetResponseBodyMap(rsp); err != nil {
			util.CLIDebug(err.Error())
			continue
		}
		return dataMap, nil
	}
	return dataMap, util.OpenApiTagError(err)
}

func getDomainIdFromRemote(ctx *model.Context) (string, error) {
	getDomainIdCtx := model.NewMiddleContext(ctx.Command.Conf, ctx.Command.Profile)
	if err := buildIamCommand(getDomainIdCtx, getDomainIdApi); err != nil {
		util.DebugAndLog("Failed to obtain domain ID. Cause: " + err.Error())
		return util.NullString, err
	}
	responseBody, err := sendRequestForId(getDomainIdCtx)
	if err != nil {
		util.DebugAndLog("Failed to send request to obtain domain ID. Cause: " + err.Error())
		return util.NullString, err
	}
	domainId, err := parseDomainId(responseBody)
	if err != nil {
		util.DebugAndLog("Failed to parse response when obtaining domain ID. Cause: " + err.Error())
		return util.NullString, err
	}
	return domainId, nil
}

func setDomainIdByRemote(ctx *model.Context) {
	domainId, err := getDomainIdFromRemote(ctx)
	if err != nil {
		setErr := ctx.Command.SetCustomProfile(ctx.Options)
		if setErr != nil {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_DOMAIN_ID_FAILED, setErr.Error()))
			return
		}
		if ctx.Command.Conf.CustomProfile.DomainId != util.NullString {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_DOMAIN_ID_FAILED_AND_USE_CURRENT_PROFILE, ctx.Command.Conf.CustomProfile.ProfileName))
			domainId = ctx.Command.Conf.CustomProfile.DomainId
		} else {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_DOMAIN_ID_FAILED, err.Error()))
			return
		}
	}
	if err = ctx.Command.Profile.SetDomainId(config.DomainIdParam, domainId); err != nil {
		util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_DOMAIN_ID_FAILED, err.Error()))
		util.DebugAndLog("Incorrect domain ID.")
		return
	}
	util.CLIDebug("Domain ID obtained.")
}

// 根据profile中的Auth信息获取父级project
func getParentProjectIdFromRemote(ctx *model.Context, regionValue *common.InputParam) (string, *model.Context, error) {
	if regionValue.Value == util.NullString {
		util.DebugAndLog("Failed to obtain project ID. Cause: Region parameter is empty.")
		return util.NullString, nil, errors.New("region parameter is empty")
	}
	getProjectIdCtx := model.NewMiddleContext(ctx.Command.Conf, ctx.Command.Profile)
	getProjectIdCtx.QueryParams["name"] = regionValue
	if err := buildIamCommand(getProjectIdCtx, getProjectIdApi); err != nil {
		util.DebugAndLog("Failed to obtain project ID. Cause: " + err.Error())
		return util.NullString, nil, err
	}
	response, err := sendRequestForId(getProjectIdCtx)
	if err != nil {
		util.DebugAndLog("Failed to send request to obtain project ID. Cause: " + err.Error())
		return util.NullString, nil, err
	}
	projectId, isNeedCreateProject, err := parseParentProjectId(response)
	if err != nil {
		if isNeedCreateProject && ctx.Command.Profile.AuthMode == common.XAuthToken && config.IsGlobalService {
			util.DebugAndLog("No project ID is available. Create one.")
			projectId, err = createProjectId(ctx)
			if err != nil {
				util.DebugAndLog("Failed to create project ID. Cause: " + err.Error())
				return util.NullString, nil, err
			}
			util.CLIDebug("Project ID created.")
		} else {
			util.DebugAndLog("Failed to obtain project ID. Cause: " + err.Error())
			return util.NullString, nil, err
		}
	} else {
		util.CLIDebug("Project ID obtained.")
	}
	return projectId, getProjectIdCtx, nil
}

// GetProjectIdsFromRemote 获取父级project_id,再根据父级project_id获取子project_id
func GetProjectIdsFromRemote(ctx *model.Context, regionValue *common.InputParam) map[string]string {
	projectIds := make(map[string]string)
	parentProjectId, parentProjectIdCtx, err := getParentProjectIdFromRemote(ctx, regionValue)
	if err != nil {
		return projectIds
	}
	if parentProjectId != util.NullString {
		projectIds[parentProjectId] = regionValue.Value
	}
	if parentProjectIdCtx == nil || parentProjectIdCtx.Command == nil {
		return projectIds
	}
	parentProjectIdCtx.QueryParams = common.InputParams{
		"parent_id": &common.InputParam{Value: parentProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true},
		"per_page":  &common.InputParam{Value: "30", IsCustom: false, IsEncrypt: false, HasParsed: true},
		"page":      &common.InputParam{Value: "1", IsCustom: false, IsEncrypt: false, HasParsed: true}}
	if len(parentProjectIdCtx.BodyParams) > 0 {
		parentProjectIdCtx.Command.Request.Body = getAuthBody(parentProjectIdCtx.BodyParams)
	}
	responseBody, err := sendRequestForId(parentProjectIdCtx)
	if err != nil {
		util.CLIDebug("Failed to send request to obtain project ID. Cause: " + err.Error())
		return projectIds
	}
	parseChildProjectIds(responseBody, &projectIds)
	return projectIds
}

func setProjectIdByRemote(ctx *model.Context, regionValue *common.InputParam) {
	projectId, _, err := getParentProjectIdFromRemote(ctx, regionValue)
	if err != nil {
		setErr := ctx.Command.SetCustomProfile(ctx.Options)
		if setErr != nil {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_PROJECT_ID_FAILED, setErr.Error()))
			return
		}
		if ctx.Command.Conf.CustomProfile.ProjectId != util.NullString {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_PROJECT_ID_FAILED_AND_USE_CURRENT_PROFILE, ctx.Command.Conf.CustomProfile.ProfileName))
			projectId = ctx.Command.Conf.CustomProfile.ProjectId
		} else {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_PROJECT_ID_FAILED, err.Error()))
			return
		}
	}
	if err := ctx.Command.Profile.SetProjectId(model.ApiParamProjectId, projectId); err != nil {
		util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_PROJECT_ID_FAILED, err.Error()))
		util.CLIDebug("Incorrect project ID.")
		return
	}
}

func createProjectId(ctx *model.Context) (string, error) {
	publicRegionList, err := getPublicRegionList(ctx)
	if err != nil {
		return util.NullString, err
	}
	if !util.IsElemInSlice(ctx.Command.Profile.Region, publicRegionList) {
		return util.NullString, errors.New("no permission to create project ID in " + ctx.Command.Profile.Region)
	}

	if ctx.Command.Profile.DomainId == util.NullString {
		setDomainIdByRemote(ctx)
	}

	createProjectIdCtx := model.NewMiddleContext(ctx.Command.Conf, ctx.Command.Profile)
	createProjectIdCtx.BodyParams["project.name"] = &common.InputParam{Value: ctx.Command.Profile.Region}
	createProjectIdCtx.BodyParams["project.parent_id"] = &common.InputParam{Value: ctx.Command.Profile.DomainId}
	if err := buildIamCommand(createProjectIdCtx, createProjectIdApi); err != nil {
		return util.NullString, errors.New("failed to create project ID. Cause: " + err.Error())
	}
	responseBody, err := sendRequestForId(createProjectIdCtx)
	if err != nil {
		return util.NullString, errors.New("failed to create project ID. Cause: " + err.Error())
	}
	projectId, err := parseNewProjectId(responseBody)
	if err != nil {
		return util.NullString, errors.New("failed to create project ID. Cause: " + err.Error())
	}
	return projectId, err
}

func getPublicRegionList(ctx *model.Context) ([]string, error) {
	listRegionCtx := model.NewMiddleContext(ctx.Command.Conf, ctx.Command.Profile)
	if err := buildIamCommand(listRegionCtx, listRegionsApi); err != nil {
		return nil, errors.New("failed to obtain public region. Cause: " + err.Error())
	}
	responseBody, err := sendRequestForId(listRegionCtx)
	if err != nil {
		return nil, errors.New("failed to obtain public region. Cause: " + err.Error())
	}
	publicRegionList, err := parsePublicRegionList(responseBody)
	if err != nil {
		return nil, errors.New("failed to obtain public region. Cause: " + err.Error())
	}
	return publicRegionList, err
}

func parseDomainId(rspBody map[string]interface{}) (string, error) {
	domainIdInterface, ok := rspBody["domains"]
	if !ok {
		return util.NullString, errors.New("incorrect response body")
	}
	domainIdList, ok := domainIdInterface.([]interface{})
	if !ok || len(domainIdList) == 0 {
		return util.NullString, errors.New("response body does not contain a domain ID")
	}
	if len(domainIdList) > 1 {
		return util.NullString, errors.New("response body contains multiple domain IDs")
	}
	domainIdMap, ok := domainIdList[0].(map[string]interface{})
	if !ok {
		return util.NullString, errors.New("response body does not contain a domain ID")
	}
	if domainIdMsg, ok := domainIdMap["id"]; ok {
		if domainIdStr, ok := domainIdMsg.(string); ok && domainIdStr != util.NullString {
			return domainIdStr, nil
		}
	}

	return util.NullString, errors.New("response body does not contain a domain ID")
}

func parseProjectIdResponse(rspBody map[string]interface{}) ([]interface{}, error) {
	projectIdMsg, hasProjects := rspBody["projects"]
	if !hasProjects {
		return nil, errors.New("incorrect response body")
	}

	projectIds, isList := projectIdMsg.([]interface{})
	if !isList {
		return nil, errors.New("response body is not an array")
	}
	return projectIds, nil
}

func parseChildProjectIds(rspBody map[string]interface{}, projectIds *map[string]string) {
	projectIdList, err := parseProjectIdResponse(rspBody)
	if err != nil || len(projectIdList) == 0 {
		return
	}
	for _, SingleProjectId := range projectIdList {
		projectIdMap, ok := SingleProjectId.(map[string]interface{})
		if !ok {
			continue
		}
		if projectIdStr, ok := projectIdMap["id"].(string); ok {
			if projectName, ok := projectIdMap["name"].(string); ok {
				(*projectIds)[projectIdStr] = projectName
			} else {
				(*projectIds)[projectIdStr] = util.NullString
			}
		}
	}
}

func parseParentProjectId(rspBody map[string]interface{}) (string, bool, error) {
	projectIdList, err := parseProjectIdResponse(rspBody)
	if err != nil {
		return util.NullString, false, err
	}
	if len(projectIdList) == 0 {
		return util.NullString, true, errors.New("response body does not contain a project ID")
	}
	if len(projectIdList) > 1 {
		return util.NullString, false, errors.New("response body contains multiple project IDs")
	}
	projectIdMap, ok := projectIdList[0].(map[string]interface{})
	if !ok {
		return util.NullString, false, errors.New("response body does not contain a project ID")
	}
	if projectIdMsg, hasId := projectIdMap["id"]; hasId {
		if projectIdStr, isStr := projectIdMsg.(string); isStr && projectIdStr != util.NullString {
			return projectIdStr, false, nil
		}
	}
	return util.NullString, false, errors.New("response body does not contain a project ID")
}

func parseNewProjectId(rspBody map[string]interface{}) (string, error) {
	projectIdMsg, hasProject := rspBody["project"]
	if !hasProject {
		return util.NullString, errors.New("incorrect response body")
	}

	projectIdMap, isMap := projectIdMsg.(map[string]interface{})
	if !isMap {
		return util.NullString, errors.New("response body does not contain a project ID")
	}
	projectId, hasId := projectIdMap["id"].(string)
	if !hasId || projectId == util.NullString {
		return util.NullString, errors.New("response body does not contain a project ID")
	}
	return projectId, nil
}

func parsePublicRegionList(rspBody map[string]interface{}) ([]string, error) {
	regionMsg, ok := rspBody["regions"]
	if !ok {
		return nil, errors.New("incorrect response body")
	}
	regionList, ok := regionMsg.([]interface{})
	if !ok || len(regionList) == 0 {
		return nil, errors.New("incorrect response body")
	}
	var publicRegionList []string
	var publicRegionStr string
	var typeStr string
	var publicRegionMsg interface{}
	var typeMsg interface{}
	var publicRegionMap map[string]interface{}
	for _, region := range regionList {
		publicRegionMap, ok = region.(map[string]interface{})
		if !ok {
			return nil, errors.New("incorrect response body")
		}
		if publicRegionMsg, ok = publicRegionMap["id"]; ok {
			if publicRegionStr, ok = publicRegionMsg.(string); !ok || publicRegionStr == util.NullString {
				continue
			}
		}
		if typeMsg, ok = publicRegionMap["type"]; ok {
			if typeStr, ok = typeMsg.(string); ok && strings.EqualFold(typeStr, "public") {
				publicRegionList = append(publicRegionList, publicRegionStr)
			}
		}
	}
	return publicRegionList, nil
}
