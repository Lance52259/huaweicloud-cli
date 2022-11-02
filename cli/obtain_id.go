// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
	"errors"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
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

func sendRequestForId(ctx *model.Context) (*http.Response, error) {
	if ctx == nil || ctx.Command == nil || ctx.Command.Definition == nil {
		return nil, errors.New("failed to obtain API details")
	}
	cliRequest := model.GetCliRequestFromCtx(ctx)

	err := buildQuery(ctx, &cliRequest)
	if err != nil {
		return nil, err
	}

	bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to build request body. Cause: " + err.Error())
	}
	body, err := formatRequestData(bodyStr)
	if err != nil {
		return nil, fmt.Errorf("failed to build request body. Cause: " + err.Error())
	}

	url := model.ConstructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, cliRequest.Query)
	debugUrl := model.ConstructUrl(cliRequest.Scheme, ctx.DebugRequest.Host, ctx.DebugRequest.Path, ctx.DebugRequest.Query)
	request, err := http.NewRequest(cliRequest.Method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to build request body. Cause: " + err.Error())
	}
	util.CLIDebug("RequestUrl: " + debugUrl)
	err = model.GetCred(request, ctx.Command.Profile, ctx.Command.Profile.AuthMode, ctx.DebugRequest.Host)
	if err != nil {
		return nil, err
	}
	response, err := model.SendRequest(request, 1)
	if err != nil {
		return nil, util.OpenApiTagError(err)
	}
	return response, nil
}

func getDomainIdFromRemote(cliContext *model.Context) (string, error) {
	getDomainIdCtx := model.InitializeMiddleContext(cliContext.Command.Conf, cliContext.Command.Profile)
	if err := buildIamCommand(getDomainIdCtx, getDomainIdApi); err != nil {
		util.DebugAndLog("Failed to obtain domain ID. Cause: " + err.Error())
		return util.NullString, err
	}
	response, err := sendRequestForId(getDomainIdCtx)
	if err != nil {
		util.DebugAndLog("Failed to send request to obtain domain ID. Cause: " + err.Error())
		return util.NullString, err
	}
	domainId, err := parseDomainId(response)
	if err != nil {
		util.DebugAndLog("Failed to parse response when obtaining domain ID. Cause: " + err.Error())
		return util.NullString, err
	}
	return domainId, nil
}

func setDomainIdByRemote(cliContext *model.Context) {
	domainId, err := getDomainIdFromRemote(cliContext)
	if err != nil {
		setErr := cliContext.Command.SetCustomProfile(cliContext.Options)
		if setErr != nil {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_DOMAIN_ID_FAILED, setErr.Error()))
			return
		}
		if cliContext.Command.Conf.CustomProfile.DomainId != util.NullString {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_DOMAIN_ID_FAILED_AND_USE_CURRENT_PROFILE, cliContext.Command.Conf.CustomProfile.ProfileName))
			domainId = cliContext.Command.Conf.CustomProfile.DomainId
		} else {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_DOMAIN_ID_FAILED, err.Error()))
			return
		}
	}
	if err = cliContext.Command.Profile.SetDomainId(config.DomainIdWithCli, domainId); err != nil {
		util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_DOMAIN_ID_FAILED, err.Error()))
		util.DebugAndLog("Incorrect domain ID.")
		return
	}
	util.CLIDebug("Domain ID obtained.")
}

// 根据profile中的Auth信息获取父级project
func getParentProjectIdFromRemote(cliContext *model.Context, regionValue *meta.InputParamValue) (string, *model.Context, error) {
	if regionValue.Value == util.NullString {
		util.DebugAndLog("Failed to obtain project ID. Cause: Region parameter is empty.")
		return util.NullString, nil, errors.New("Region parameter is empty.")
	}
	getProjectIdCtx := model.InitializeMiddleContext(cliContext.Command.Conf, cliContext.Command.Profile)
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
		if isNeedCreateProject && cliContext.Command.Profile.AuthMode == meta.XAuthToken && config.IsGlobalService {
			util.DebugAndLog("No project ID is available. Create one.")
			projectId, err = createProjectId(cliContext)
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

// 获取父级project_id,再根据父级project_id获取子project_id
func GetProjectIdsFromRemote(cliContext *model.Context, regionValue *meta.InputParamValue) map[string]string {
	projectIds := make(map[string]string)
	parentProjectId, parentProjectIdCtx, err := getParentProjectIdFromRemote(cliContext, regionValue)
	if err != nil {
		return projectIds
	}
	if parentProjectId != util.NullString {
		projectIds[parentProjectId] = regionValue.Value
	}
	if parentProjectIdCtx == nil || parentProjectIdCtx.Command == nil || parentProjectIdCtx.Command.Definition == nil {
		return projectIds
	}
	parentProjectIdCtx.QueryParams = meta.InputParams{
		"parent_id": &meta.InputParamValue{Value: parentProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true},
		"per_page":  &meta.InputParamValue{Value: "30", IsCustom: false, IsEncrypt: false, HasParsed: true},
		"page":      &meta.InputParamValue{Value: "1", IsCustom: false, IsEncrypt: false, HasParsed: true}}
	if len(parentProjectIdCtx.BodyParams) > 0 {
		parentProjectIdCtx.Command.Definition.Request.Body = getAuthBody(parentProjectIdCtx.BodyParams)
	}
	response, err := sendRequestForId(parentProjectIdCtx)
	if err != nil {
		util.CLIDebug("Failed to send request to obtain project ID. Cause: " + err.Error())
		return projectIds
	}
	parseChildProjectIds(response, &projectIds)
	return projectIds
}

func setProjectIdByRemote(cliContext *model.Context, regionValue *meta.InputParamValue) {
	projectId, _, err := getParentProjectIdFromRemote(cliContext, regionValue)
	if err != nil {
		setErr := cliContext.Command.SetCustomProfile(cliContext.Options)
		if setErr != nil {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_PROJECT_ID_FAILED, setErr.Error()))
			return
		}
		if cliContext.Command.Conf.CustomProfile.ProjectId != util.NullString {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_PROJECT_ID_FAILED_AND_USE_CURRENT_PROFILE, cliContext.Command.Conf.CustomProfile.ProfileName))
			projectId = cliContext.Command.Conf.CustomProfile.ProjectId
		} else {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_PROJECT_ID_FAILED, err.Error()))
			return
		}
	}
	if err := cliContext.Command.Profile.SetProjectId(model.UserProjectId, projectId); err != nil {
		util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_PROJECT_ID_FAILED, err.Error()))
		util.CLIDebug("Incorrect project ID.")
		return
	}
}

func createProjectId(cliContext *model.Context) (string, error) {
	publicRegionList, err := getPublicRegionList(cliContext)
	if err != nil {
		return util.NullString, err
	}
	if !util.IsElemInSlice(cliContext.Command.Profile.Region, publicRegionList) {
		return util.NullString, fmt.Errorf("no permission to create project ID in %s", cliContext.Command.Profile.Region)
	}

	if cliContext.Command.Profile.DomainId == util.NullString {
		setDomainIdByRemote(cliContext)
	}

	createProjectIdCtx := model.InitializeMiddleContext(cliContext.Command.Conf, cliContext.Command.Profile)
	createProjectIdCtx.BodyParams["project.name"] = &meta.InputParamValue{Value: cliContext.Command.Profile.Region}
	createProjectIdCtx.BodyParams["project.parent_id"] = &meta.InputParamValue{Value: cliContext.Command.Profile.DomainId}
	if err := buildIamCommand(createProjectIdCtx, createProjectIdApi); err != nil {
		return util.NullString, fmt.Errorf("failed to create project ID. Cause: " + err.Error())
	}
	response, err := sendRequestForId(createProjectIdCtx)
	if err != nil {
		return util.NullString, fmt.Errorf("failed to create project ID. Cause: " + err.Error())
	}
	projectId, err := parseNewProjectId(response)
	if err != nil {
		return util.NullString, fmt.Errorf("failed to create project ID. Cause: " + err.Error())
	}
	return projectId, err
}

func getPublicRegionList(cliContext *model.Context) ([]string, error) {
	listRegionCtx := model.InitializeMiddleContext(cliContext.Command.Conf, cliContext.Command.Profile)
	if err := buildIamCommand(listRegionCtx, listRegionsApi); err != nil {
		return nil, fmt.Errorf("failed to obtain public region. Cause: " + err.Error())
	}
	response, err := sendRequestForId(listRegionCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to obtain public region. Cause: " + err.Error())
	}
	publicRegionList, err := parsePublicRegionList(response)
	if err != nil {
		return nil, fmt.Errorf("failed to obtain public region. Cause: " + err.Error())
	}
	return publicRegionList, err
}

func parseDomainId(response *http.Response) (string, error) {
	dataMap, err := model.GetResponseBodyMap(response)
	if err != nil {
		return util.NullString, err
	}
	domainIdInterface, ok := dataMap["domains"]
	if !ok {
		return util.NullString, errors.New("incorrect response body")
	}
	domainIdList, ok := domainIdInterface.([]interface{})
	if !ok || len(domainIdList) == 0 {
		return util.NullString, errors.New("the response body does not contain a domain ID")
	}
	if len(domainIdList) > 1 {
		return util.NullString, errors.New("the response body contains multiple domain IDs")
	}
	domainIdMap, ok := domainIdList[0].(map[string]interface{})
	if !ok {
		return util.NullString, errors.New("the response body does not contain a domain ID")
	}
	if domainIdStr, ok := domainIdMap["id"].(string); ok && domainIdStr != util.NullString {
		return domainIdStr, nil
	}
	return util.NullString, errors.New("the response body does not contain a domain ID")
}

func parseProjectIdResponse(response *http.Response) ([]interface{}, error) {
	dataMap, err := model.GetResponseBodyMap(response)
	if err != nil {
		return nil, err
	}
	projectIdInterface, ok := dataMap["projects"]
	if !ok {
		return nil, errors.New("incorrect response body")
	}

	projectIdList, ok := projectIdInterface.([]interface{})
	if !ok {
		return nil, errors.New("the response body is not an array")
	}
	return projectIdList, nil
}

func parseChildProjectIds(response *http.Response, projectIds *map[string]string) {
	projectIdList, err := parseProjectIdResponse(response)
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

func parseParentProjectId(response *http.Response) (string, bool, error) {
	projectIdList, err := parseProjectIdResponse(response)
	if err != nil {
		return util.NullString, false, err
	}
	if len(projectIdList) == 0 {
		return util.NullString, true, errors.New("the response body does not contain a project ID")
	}
	if len(projectIdList) > 1 {
		return util.NullString, false, errors.New("the response body contains multiple project IDs")
	}
	projectIdMap, ok := projectIdList[0].(map[string]interface{})
	if !ok {
		return util.NullString, false, errors.New("the response body does not contain a project ID")
	}
	if projectIdStr, ok := projectIdMap["id"].(string); ok && projectIdStr != util.NullString {
		return projectIdStr, false, nil
	}
	return util.NullString, false, errors.New("the response body does not contain a project ID")
}

func parseNewProjectId(response *http.Response) (string, error) {
	dataMap, err := model.GetResponseBodyMap(response)
	if err != nil {
		return util.NullString, err
	}
	idInterface, ok := dataMap["project"]
	if !ok {
		return util.NullString, errors.New("incorrect response body")
	}

	idList, ok := idInterface.(map[string]interface{})
	if !ok {
		return util.NullString, errors.New("the response body does not contain a project ID")
	}
	projectId, ok := idList["id"].(string)
	if !ok || projectId == util.NullString {
		return util.NullString, errors.New("the response body does not contain a project ID")
	}
	return projectId, err
}

func parsePublicRegionList(response *http.Response) ([]string, error) {
	dataMap, err := model.GetResponseBodyMap(response)
	if err != nil {
		return nil, err
	}
	idInterface, ok := dataMap["regions"]
	if !ok {
		return nil, errors.New("incorrect response body")
	}
	regionList, ok := idInterface.([]interface{})
	if !ok || len(regionList) == 0 {
		return nil, errors.New("incorrect response body")
	}
	var publicRegionList []string
	var publicRegionStr string
	for _, region := range regionList {
		regionMap, ok := region.(map[string]interface{})
		if !ok {
			return nil, errors.New("incorrect response body")
		}
		if publicRegionStr, ok = regionMap["id"].(string); !ok || publicRegionStr == util.NullString {
			continue
		}
		if typeStr, ok := regionMap["type"].(string); ok && strings.EqualFold(typeStr, "public") {
			publicRegionList = append(publicRegionList, publicRegionStr)
		}
	}
	return publicRegionList, err
}
