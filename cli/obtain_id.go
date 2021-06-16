// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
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

func sendRequestForId(ctx *Context) (*http.Response, error) {
    if ctx == nil || ctx.command == nil || ctx.command.definition == nil {
        return nil, fmt.Errorf("failed to obtain API details")
    }
    cliRequest := ctx.command.definition.Request

    err := ctx.buildQuery(&cliRequest)
    if err != nil {
        return nil, err
    }

    bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to generate the request body: " + err.Error())
    }
    body, err := formatRequestData(bodyStr)
    if err != nil {
        return nil, fmt.Errorf("failed to generate the request body: " + err.Error())
    }

    url := constructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, cliRequest.Query)
    request, err := http.NewRequest(cliRequest.Method, url, body)
    if err != nil {
        return nil, fmt.Errorf("failed to generate the request body: " + err.Error())
    }
    util.CLIDebug("Request url is " + url)
    if err := getCredential(request, ctx.profile, ctx.profile.AuthMode); err != nil {
        return nil, err
    }
    response, err := sendRequest(request, -1)
    if err != nil {
        return nil, err
    }
    return response, nil
}

func parseResponseToMap(response *http.Response) (map[string]interface{}, error) {
    if response == nil {
        return nil, fmt.Errorf("response is nil")
    }
    if !isSuccess(response.StatusCode) {
        return nil, fmt.Errorf("API response status code is %v", response.StatusCode)
    }
    if response.Body == nil {
        return nil, fmt.Errorf("the response body is empty")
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

func setDomainIdByRemote(profile *config.Profile) {
    var getDomainIdCtx = &Context{profile: profile}
    region := profile.Region
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        region = defaultRegionValue
    }
    if err := checkAndGetAuthYaml(getDomainIdApi, region, getDomainIdCtx); err != nil {
        util.Warnln(util.GetMessage(util.MSG_GET_DOMAIN_ID_FAILED))
        util.DebugAndLog("Failed to obtain the domain ID: " + err.Error())
        return
    }
    response, err := sendRequestForId(getDomainIdCtx)
    if err != nil {
        util.Warnln(util.GetMessage(util.MSG_GET_DOMAIN_ID_FAILED))
        util.DebugAndLog("Failed to send request when obtaining the domain ID: " + err.Error())
        return
    }
    domainId, err := parseDomainId(response)
    if err != nil {
        util.Warnln(util.GetMessage(util.MSG_GET_DOMAIN_ID_FAILED))
        util.DebugAndLog("Failed to parse the response when obtaining the domain ID: " + err.Error())
        return
    }
    if err = profile.SetDomainId(config.DomainId, domainId); err != nil {
        util.Warnln(util.GetMessage(util.MSG_GET_DOMAIN_ID_FAILED))
        util.DebugAndLog("Incorrect domain ID.")
        return
    }
    util.CLIDebug("Domain ID obtained.")
}

func setProjectIdByRemote(profile *config.Profile) {
    region := profile.Region
    if region == util.NullString {
        util.Warnln(util.GetMessage(util.MSG_GET_PROJECT_ID_FAILED))
        util.DebugAndLog("Failed to obtain the project ID because the region parameter is empty.")
        return
    }
    var getProjectIdCtx = &Context{queryParams: []string{"--name=" + region}, profile: profile}
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        region = defaultRegionValue
    }
    if err := checkAndGetAuthYaml(getProjectIdApi, region, getProjectIdCtx); err != nil {
        util.Warnln(util.GetMessage(util.MSG_GET_PROJECT_ID_FAILED))
        util.DebugAndLog("Failed to obtain the project ID: " + err.Error())
        return
    }
    response, err := sendRequestForId(getProjectIdCtx)
    if err != nil {
        util.Warnln(util.GetMessage(util.MSG_GET_PROJECT_ID_FAILED))
        util.DebugAndLog("Failed to send request when obtaining the project ID: " + err.Error())
        return
    }
    projectId, isNeedCreateProject, err := parseProjectId(response)
    if err != nil {
        if isNeedCreateProject && profile.AuthMode == meta.XAuthToken && config.IsGlobalService {
            util.DebugAndLog("No project ID is available. Create a project ID.")
            projectId, err = createProjectId(profile, region)
            if err != nil {
                util.Warnln(util.GetMessage(util.MSG_GET_PROJECT_ID_FAILED))
                util.DebugAndLog("Failed to create project ID: " + err.Error())
                return
            }
            util.CLIDebug("Project ID created.")
        } else {
            util.Warnln(util.GetMessage(util.MSG_GET_PROJECT_ID_FAILED))
            util.DebugAndLog("Failed to obtain the project ID: " + err.Error())
            return
        }
    } else {
        util.CLIDebug("Project ID obtained.")
    }
    if err = profile.SetProjectId(userProjectId, projectId); err != nil {
        util.Warnln(util.GetMessage(util.MSG_GET_PROJECT_ID_FAILED))
        util.DebugAndLog("Incorrect project ID.")
        return
    }
}

func createProjectId(profile *config.Profile, region string) (string, error) {
    publicRegionList, err := getPublicRegionList(profile, region)
    if err != nil {
        return util.NullString, err
    }
    if !util.IsElemInSlice(region, publicRegionList) {
        return util.NullString, fmt.Errorf("no permission to create project ID in %s", region)
    }

    if profile.DomainId == util.NullString {
        setDomainIdByRemote(profile)
    }

    createProjectIdCtx := &Context{
        bodyParams: []string{"--project.name=" + region, "--project.parent_id=" + profile.DomainId},
        profile:    profile,
    }
    if err := checkAndGetAuthYaml(createProjectIdApi, region, createProjectIdCtx); err != nil {
        return util.NullString, fmt.Errorf("failed to create the project ID: " + err.Error())
    }
    response, err := sendRequestForId(createProjectIdCtx)
    if err != nil {
        return util.NullString, fmt.Errorf("failed to create the project ID: " + err.Error())
    }
    projectId, err := parseNewProjectId(response)
    if err != nil {
        return util.NullString, fmt.Errorf("failed to create the project ID: " + err.Error())
    }
    return projectId, err
}

func getPublicRegionList(profile *config.Profile, region string) ([]string, error) {
    listRegionCtx := &Context{profile: profile}
    if err := checkAndGetAuthYaml(listRegionsApi, region, listRegionCtx); err != nil {
        return nil, fmt.Errorf("failed to obtain the public region: " + err.Error())
    }
    response, err := sendRequestForId(listRegionCtx)
    if err != nil {
        return nil, fmt.Errorf("failed to obtain the public region: " + err.Error())
    }
    publicRegionList, err := parsePublicRegionList(response)
    if err != nil {
        return nil, fmt.Errorf("failed to obtain the public region: " + err.Error())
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
        return util.NullString, err
    }
    if domainIdStr, ok := domainIdMap["id"].(string); ok {
        return domainIdStr, nil
    }
    return util.NullString, err
}

func parseProjectId(response *http.Response) (string, bool, error) {
    dataMap, err := parseResponseToMap(response)
    if err != nil {
        return util.NullString, false, err
    }
    projectIdInterface, ok := dataMap["projects"]
    if !ok {
        return util.NullString, false, fmt.Errorf("incorrect response body")
    }

    projectIdList, ok := projectIdInterface.([]interface{})
    if !ok {
        return util.NullString, false, fmt.Errorf("the response body is not an array")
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
