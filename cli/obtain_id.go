// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "net/http"
    "strings"
)

const (
    getProjectIdApi    = "KeystoneListProjects/v3"
    createProjectIdApi = "KeystoneCreateProject/v3"
    getDomainIdApi     = "KeystoneListAuthDomains/v3"
    listRegionsApi     = "KeystoneListRegions/v3"
)

func getCliRequestFromCtx(ctx *Context) meta.CLIRequest {
    cliRequest := ctx.command.definition.Request
    if cliRequest.Headers == nil {
        cliRequest.Headers = make(meta.UserParams)
    }
    if cliRequest.Cookie == nil {
        cliRequest.Cookie = make(meta.UserParams)
    }
    ctx.debugRequest = cliRequest
    return cliRequest
}

func sendRequestForId(ctx *Context) (*http.Response, error) {
    if ctx == nil || ctx.command == nil || ctx.command.definition == nil {
        return nil, fmt.Errorf("failed to obtain API details")
    }
    cliRequest := getCliRequestFromCtx(ctx)

    err := ctx.buildQuery(&cliRequest)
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

    url := constructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, cliRequest.Query)
    debugUrl := constructUrl(cliRequest.Scheme, ctx.debugRequest.Host, ctx.debugRequest.Path, ctx.debugRequest.Query)
    request, err := http.NewRequest(cliRequest.Method, url, body)
    if err != nil {
        return nil, fmt.Errorf("failed to build request body. Cause: " + err.Error())
    }
    util.CLIDebug("RequestUrl: " + debugUrl)
    err = getCredential(request, ctx.profile, ctx.profile.AuthMode, ctx.debugRequest.Host)
    if err != nil {
        return nil, err
    }
    response, err := sendRequest(request, 1)
    if err != nil {
        return nil, util.OpenApiTagError(err)
    }
    return response, nil
}

func parseResponseToMap(response *http.Response) (map[string]interface{}, error) {
    if err := util.CheckResponseBody(response); err != nil {
        return nil, err
    }
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return nil, err
    }

    defer response.Body.Close()
    var dataMap map[string]interface{}
    if err = util.ConvertStrToMap(string(bodyByte), &dataMap); err != nil {
        return nil, err
    }
    return dataMap, nil
}

func getDomainIdFromRemote(profile *config.Profile, regionValue *meta.UserParamValue) (string, error) {
    getDomainIdCtx := initializeNewCLIContext()
    getDomainIdCtx.profile = profile
    if err := buildIAMCommand(getDomainIdApi, getDomainIdCtx, regionValue); err != nil {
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

func setDomainIdByRemote(cliContext *Context, profile *config.Profile, regionValue *meta.UserParamValue) {
    domainId, err := getDomainIdFromRemote(profile, regionValue)
    if err != nil || domainId == util.NullString {
        if cliContext.command.customProfile == nil {
            tempProfile, err := getCurrentProfile(cliContext.options)
            if err != nil {
                util.Warnln(util.GetMessage(util.MSG_GET_DOMAIN_ID_FAILED))
                return
            }
            cliContext.command.customProfile = &tempProfile
        }
        if cliContext.command.customProfile.DomainId != util.NullString {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_DOMAIN_ID_FAILED_AND_USE_CURRENT_PROFILE, cliContext.command.customProfile.ProfileName))
            domainId = cliContext.command.customProfile.DomainId
        } else {
            util.Warnln(util.GetMessage(util.MSG_GET_DOMAIN_ID_FAILED))
            return
        }
    }
    if err = profile.SetDomainId(config.DomainIdWithCli, domainId); err != nil {
        util.Warnln(util.GetMessage(util.MSG_GET_DOMAIN_ID_FAILED))
        util.DebugAndLog("Incorrect domain ID.")
        return
    }
    util.CLIDebug("Domain ID obtained.")
}

// 根据profile中的认证信息获取父级project
func getParentProjectIdFromRemote(cliContext *Context, profile *config.Profile, regionValue *meta.UserParamValue) (string, *Context, error) {
    if regionValue.Value == util.NullString {
        util.DebugAndLog("Failed to obtain project ID. Cause: Region parameter is empty.")
        return util.NullString, nil, nil
    }
    getProjectIdCtx := initializeNewCLIContext()
    getProjectIdCtx.queryParams["name"] = regionValue
    getProjectIdCtx.profile = profile
    if err := buildIAMCommand(getProjectIdApi, getProjectIdCtx, regionValue); err != nil {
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
        if isNeedCreateProject && profile.AuthMode == meta.XAuthToken && config.IsGlobalService {
            util.DebugAndLog("No project ID is available. Create one.")
            projectId, err = createProjectId(cliContext, profile, regionValue)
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
func getProjectIdsFromRemote(cliContext *Context, profile *config.Profile, regionValue *meta.UserParamValue) map[string]string {
    projectIds := make(map[string]string)
    parentProjectId, parentProjectIdCtx, err := getParentProjectIdFromRemote(cliContext, profile, regionValue)
    if err != nil {
        return projectIds
    }
    if parentProjectId != util.NullString {
        projectIds[parentProjectId] = profile.Region
    }
    if parentProjectIdCtx == nil || parentProjectIdCtx.command == nil || parentProjectIdCtx.command.definition == nil {
        return projectIds
    }
    parentProjectIdCtx.queryParams = meta.UserParams{
        "parent_id": &meta.UserParamValue{Value: parentProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true},
        "per_page":  &meta.UserParamValue{Value: "30", IsCustom: false, IsEncrypt: false, HasParsed: true},
        "page":      &meta.UserParamValue{Value: "1", IsCustom: false, IsEncrypt: false, HasParsed: true}}
    if len(parentProjectIdCtx.bodyParams) > 0 {
        parentProjectIdCtx.command.definition.Request.Body = getAuthBody(parentProjectIdCtx.bodyParams)
    }
    response, err := sendRequestForId(parentProjectIdCtx)
    if err != nil {
        util.CLIDebug("Failed to send request to obtain project ID. Cause: " + err.Error())
        return projectIds
    }
    parseChildProjectIds(response, &projectIds)
    return projectIds
}

func setProjectIdByRemote(cliContext *Context, profile *config.Profile, regionValue *meta.UserParamValue) {
    projectId, _, err := getParentProjectIdFromRemote(cliContext, profile, regionValue)
    if err != nil || projectId == util.NullString {
        if cliContext.command.customProfile == nil {
            tempProfile, err := getCurrentProfile(cliContext.options)
            if err != nil {
                util.Warnln(util.GetMessage(util.MSG_GET_PROJECT_ID_FAILED))
                return
            }
            cliContext.command.customProfile = &tempProfile
        }
        if cliContext.command.customProfile.ProjectId != util.NullString {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_GET_PROJECT_ID_FAILED_AND_USE_CURRENT_PROFILE, cliContext.command.customProfile.ProfileName))
            projectId = cliContext.command.customProfile.ProjectId
        } else {
            util.Warnln(util.GetMessage(util.MSG_GET_PROJECT_ID_FAILED))
            return
        }
    }
    if err := profile.SetProjectId(userProjectId, projectId); err != nil {
        util.Warnln(util.GetMessage(util.MSG_GET_PROJECT_ID_FAILED))
        util.CLIDebug("Incorrect project ID.")
        return
    }
}

func createProjectId(cliContext *Context, profile *config.Profile, regionValue *meta.UserParamValue) (string, error) {
    publicRegionList, err := getPublicRegionList(profile, regionValue)
    if err != nil {
        return util.NullString, err
    }
    if !util.IsElemInSlice(profile.Region, publicRegionList) {
        return util.NullString, fmt.Errorf("no permission to create project ID in %s", profile.Region)
    }

    if profile.DomainId == util.NullString {
        setDomainIdByRemote(cliContext, profile, regionValue)
    }

    createProjectIdCtx := initializeNewCLIContext()
    createProjectIdCtx.profile = profile
    createProjectIdCtx.bodyParams["project.name"] = &meta.UserParamValue{Value: profile.Region}
    createProjectIdCtx.bodyParams["project.parent_id"] = &meta.UserParamValue{Value: profile.DomainId}
    if err := buildIAMCommand(createProjectIdApi, createProjectIdCtx, regionValue); err != nil {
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

func getPublicRegionList(profile *config.Profile, regionValue *meta.UserParamValue) ([]string, error) {
    listRegionCtx := &Context{profile: profile}
    if err := buildIAMCommand(listRegionsApi, listRegionCtx, regionValue); err != nil {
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
    dataMap, err := parseResponseToMap(response)
    if err != nil {
        return util.NullString, err
    }
    domainIdInterface, ok := dataMap["domains"]
    if !ok {
        return util.NullString, fmt.Errorf("incorrect response body")
    }
    domainIdList, ok := domainIdInterface.([]interface{})
    if !ok || len(domainIdList) == 0 {
        return util.NullString, fmt.Errorf("the response body does not contain a domain ID")
    }
    if len(domainIdList) > 1 {
        return util.NullString, fmt.Errorf("the response body contains multiple domain IDs")
    }
    domainIdMap, ok := domainIdList[0].(map[string]interface{})
    if !ok {
        return util.NullString, fmt.Errorf("the response body does not contain a domain ID")
    }
    if domainIdStr, ok := domainIdMap["id"].(string); ok {
        return domainIdStr, nil
    }
    return util.NullString, fmt.Errorf("the response body does not contain a domain ID")
}

func parseProjectIdResponse(response *http.Response) ([]interface{}, error) {
    dataMap, err := parseResponseToMap(response)
    if err != nil {
        return nil, err
    }
    projectIdInterface, ok := dataMap["projects"]
    if !ok {
        return nil, fmt.Errorf("incorrect response body")
    }

    projectIdList, ok := projectIdInterface.([]interface{})
    if !ok {
        return nil, fmt.Errorf("the response body is not an array")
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
        return util.NullString, true, fmt.Errorf("the response body does not contain a project ID")
    }
    if len(projectIdList) > 1 {
        return util.NullString, false, fmt.Errorf("the response body contains multiple project IDs")
    }
    projectIdMap, ok := projectIdList[0].(map[string]interface{})
    if !ok {
        return util.NullString, false, fmt.Errorf("the response body does not contain a project ID")
    }
    if projectIdStr, ok := projectIdMap["id"].(string); ok {
        return projectIdStr, false, nil
    }
    return util.NullString, false, fmt.Errorf("the response body does not contain a project ID")
}

func parseNewProjectId(response *http.Response) (string, error) {
    dataMap, err := parseResponseToMap(response)
    if err != nil {
        return util.NullString, err
    }
    idInterface, ok := dataMap["project"]
    if !ok {
        return util.NullString, fmt.Errorf("incorrect response body")
    }

    idList, ok := idInterface.(map[string]interface{})
    if !ok {
        return util.NullString, fmt.Errorf("the response body does not contain a project ID")
    }
    projectId, ok := idList["id"].(string)
    if !ok {
        return util.NullString, fmt.Errorf("the response body does not contain a project ID")
    }
    return projectId, err
}

func parsePublicRegionList(response *http.Response) ([]string, error) {
    dataMap, err := parseResponseToMap(response)
    if err != nil {
        return nil, err
    }
    idInterface, ok := dataMap["regions"]
    if !ok {
        return nil, fmt.Errorf("incorrect response body")
    }
    regionList, ok := idInterface.([]interface{})
    if !ok || len(regionList) == 0 {
        return nil, fmt.Errorf("incorrect response body")
    }
    var publicRegionList []string
    var publicRegionStr string
    for _, region := range regionList {
        regionMap, ok := region.(map[string]interface{})
        if !ok {
            return nil, fmt.Errorf("incorrect response body")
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
