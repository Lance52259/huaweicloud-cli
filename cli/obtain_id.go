// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package cli

import (
	"errors"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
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
	if ctx == nil || ctx.Command == nil || ctx.Command.Definition == nil {
		return nil, errors.New("failed to obtain API details")
	}
	var err error
	var bodyStr string
	cliRequest := model.GetCliRequestFromCtx(ctx)
	if err = buildQuery(ctx, &cliRequest); err != nil {
		return nil, err
	}
	if bodyStr, err = util.ConvertMapToJsonStr(cliRequest.Body); err != nil {
		return nil, errors.New("failed to build request body. Cause: " + err.Error())
	}

	var url string
	var debugUrl string
	var body io.Reader
	var request *http.Request
	var response *http.Response
	var dataMap map[string]interface{}
	for _, host := range cliRequest.HostList {
		url = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
		debugUrl = model.ConstructUrl(cliRequest.Scheme, host, ctx.DebugRequest.Path, ctx.DebugRequest.Query)
		if body, err = formatRequestData(bodyStr); err != nil {
			return nil, errors.New("failed to build request body. Cause: " + err.Error())
		}
		if request, err = http.NewRequest(cliRequest.Method, url, body); err != nil {
			util.CLIDebug("failed to build request body. Cause: " + err.Error())
			continue
		}
		util.CLIDebug("RequestUrl: " + debugUrl)
		if err = model.GetCred(request, ctx.Command.Profile, ctx.Command.Profile.AuthMode); err != nil {
			return nil, err
		}
		if response, err = model.SendRequest(request, 1, false); err != nil {
			util.CLIDebug("failed to send request. Cause: " + err.Error())
			continue
		}
		if dataMap, err = model.GetResponseBodyMap(response); err != nil {
			util.CLIDebug(err.Error())
			continue
		}
		return dataMap, nil
	}
	return nil, util.OpenApiTagError(err)
}

func getDomainIdFromRemote(cliContext *model.Context) (string, error) {
	getDomainIdCtx := model.InitializeMiddleContext(cliContext.Command.Conf, cliContext.Command.Profile)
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
func getParentProjectIdFromRemote(cliContext *model.Context, regionValue *meta.InputParam) (string, *model.Context, error) {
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
func GetProjectIdsFromRemote(cliContext *model.Context, regionValue *meta.InputParam) map[string]string {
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
		"parent_id": &meta.InputParam{Value: parentProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true},
		"per_page":  &meta.InputParam{Value: "30", IsCustom: false, IsEncrypt: false, HasParsed: true},
		"page":      &meta.InputParam{Value: "1", IsCustom: false, IsEncrypt: false, HasParsed: true}}
	if len(parentProjectIdCtx.BodyParams) > 0 {
		parentProjectIdCtx.Command.Definition.Request.Body = getAuthBody(parentProjectIdCtx.BodyParams)
	}
	responseBody, err := sendRequestForId(parentProjectIdCtx)
	if err != nil {
		util.CLIDebug("Failed to send request to obtain project ID. Cause: " + err.Error())
		return projectIds
	}
	parseChildProjectIds(responseBody, &projectIds)
	return projectIds
}

func setProjectIdByRemote(cliContext *model.Context, regionValue *meta.InputParam) {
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
		return util.NullString, errors.New("no permission to create project ID in " + cliContext.Command.Profile.Region)
	}

	if cliContext.Command.Profile.DomainId == util.NullString {
		setDomainIdByRemote(cliContext)
	}

	createProjectIdCtx := model.InitializeMiddleContext(cliContext.Command.Conf, cliContext.Command.Profile)
	createProjectIdCtx.BodyParams["project.name"] = &meta.InputParam{Value: cliContext.Command.Profile.Region}
	createProjectIdCtx.BodyParams["project.parent_id"] = &meta.InputParam{Value: cliContext.Command.Profile.DomainId}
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

func getPublicRegionList(cliContext *model.Context) ([]string, error) {
	listRegionCtx := model.InitializeMiddleContext(cliContext.Command.Conf, cliContext.Command.Profile)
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

func parseDomainId(responseBody map[string]interface{}) (string, error) {
	domainIdInterface, ok := responseBody["domains"]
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

func parseProjectIdResponse(responseBody map[string]interface{}) ([]interface{}, error) {
	projectIdInterface, ok := responseBody["projects"]
	if !ok {
		return nil, errors.New("incorrect response body")
	}

	projectIdList, ok := projectIdInterface.([]interface{})
	if !ok {
		return nil, errors.New("the response body is not an array")
	}
	return projectIdList, nil
}

func parseChildProjectIds(responseBody map[string]interface{}, projectIds *map[string]string) {
	projectIdList, err := parseProjectIdResponse(responseBody)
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

func parseParentProjectId(responseBody map[string]interface{}, ) (string, bool, error) {
	projectIdList, err := parseProjectIdResponse(responseBody)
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

func parseNewProjectId(responseBody map[string]interface{}) (string, error) {
	idInterface, ok := responseBody["project"]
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
	return projectId, nil
}

func parsePublicRegionList(responseBody map[string]interface{}) ([]string, error) {
	idInterface, ok := responseBody["regions"]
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
	return publicRegionList, nil
}
