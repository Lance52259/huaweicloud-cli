// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "strings"
)

// 根据swagger3.0规范  解析APIExplorer返回的api详情数据
func parseAndReturnApiDefinitionV3(resultMap map[string]interface{}) (*meta.ApiDefinition, error) {
    var apiDefinition meta.ApiDefinition
    // 设置consumes
    if consumers, ok := resultMap[tagConsumes].(string); ok && len(consumers) > 0 && consumers != "*/*" {
        apiDefinition.Request.ContentType = strings.Split(consumers, quoteSeparator)[1]
    }
    // 设置groupId
    if groupId, ok := resultMap[tagGroupId].(string); ok && len(groupId) > 0 {
        apiDefinition.GroupId = groupId
    }
    // 设置version
    if version, ok := resultMap[tagVersion].(string); ok && len(version) > 0 {
        apiDefinition.Version = version
    }

    paramArr, err := getParamObjectV3(resultMap, &apiDefinition)
    if err != nil {
        return nil, err
    }

    ResultMap = resultMap
    for i := 0; i < len(paramArr); i++ {
        paramMap, ok := paramArr[i].(map[string]interface{})
        if ok {
            setReference(paramMap)
        }
    }

    err = setApiDefinition(paramArr, &apiDefinition)
    if err != nil {
        return nil, err
    }

    return &apiDefinition, nil
}

func getRequestParamV3(resultMap map[string]interface{}, apiDef *meta.ApiDefinition, pathKey string) {
    if basePath, ok := resultMap[tagBasePath].(string); ok && basePath != util.RefSeparator {
        // 若base_path有值且不为“/”，则路径先拼接base_path的值
        apiDef.Request.Path = basePath
    }
    apiDef.Request.Path += pathKey

    if hostValue, ok := resultMap[tagHost].(string); ok && len(hostValue) != 0 {
        apiDef.Request.Host = hostValue
    }

    // 设置x-apiexplorer-auth
    apiDef.Request.XApiexplorerAuth = true
    if xApiexplorerAuth, ok := resultMap[tagXApiExplorerAuth].(bool); ok {
        apiDef.Request.XApiexplorerAuth = xApiexplorerAuth
    }
}

// swagger3.0 获取接口参数顶层数组
// 3.0 将requestBody参数从parameters中独立出来，在标签requestBody标签下
func getParamObjectV3(resultMap map[string]interface{}, apiDef *meta.ApiDefinition) ([]interface{}, error) {
    pathsMap, ok := resultMap[tagPaths].(map[string]interface{})
    if !ok {
        return nil, util.OpenApiError.FomatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_EMPTY_KEY_ERROR, tagPaths))
    }

    pathKey, err := getKeyFromMap(pathsMap)
    if err != nil {
        return nil, err
    }

    getRequestParamV3(resultMap, apiDef, pathKey)
    pathMap, ok := pathsMap[pathKey].(map[string]interface{})
    if !ok {
        util.CLIDebug(fmt.Sprintf("Failed to parse path %s.", pathKey))
        return nil, util.OpenApiError.FomatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagPaths))
    }
    // 获取公共参数
    commonParamArr, ok := pathMap[tagParameters].([]interface{})
    if !ok {
        util.CLIDebug("No common parameters.")
    }
    method, err := getOperationObject(resultMap, pathMap, apiDef)
    if err != nil {
        return nil, err
    }

    setApiDefDescriptionAndPathConsumers(method, apiDef)

    // 首先从 parameters 数组中拿到非body参数
    paramsArr, ok := method[tagParameters].([]interface{})
    if !ok {
        paramsArr = commonParamArr
        util.CLIDebug("No method parameters tag in result.")
    } else {
        if commonParamArr != nil {
            // 公共参数存在
            paramsArr, err = mergeCommonParameters(commonParamArr, paramsArr)
            if err != nil {
                return nil, err
            }
        }

    }
    // 然后从requestBody里拿body参数
    bodyMap := getBodyParameterV3(method)
    if bodyMap == nil {
        // 没有body参数
        return paramsArr, nil
    }
    paramsArr = append(paramsArr, bodyMap)
    return paramsArr, nil
}

// requestBody->content->application/json->schema 这个顺序获取body定义
func getBodyParameterV3(method map[string]interface{}) map[string]interface{} {
    requestBodyMap, ok := method[tagRequestBody].(map[string]interface{})
    if !ok {
        // 没有body参数
        return nil
    }
    contentMap, ok := requestBodyMap[tagContent].(map[string]interface{})
    if !ok {
        // 没有body参数
        return nil
    }
    jsonTag := tagApplicationJson
    for k := range contentMap {
        if strings.Contains(k, tagApplicationJson) {
            jsonTag = k
            break
        }
    }
    applicationMap, ok := contentMap[jsonTag].(map[string]interface{})
    if !ok {
        // 没有body参数
        return nil
    }
    applicationMap[tagIn] = string(body)
    applicationMap[tagDescription] = requestBodyMap[tagDescription]
    applicationMap[tagRequired] = requestBodyMap[tagRequired]
    return applicationMap
}

// 将参数中的$ref引用的对象放在参数对象中
func setReference(paramMap map[string]interface{}) {
    refStr, ok := paramMap[tagRef].(string)
    if ok {
        // parameters 中直接引用对象  productshort=servicestage&name=ActionOnInstance
        getAndReplaceReference(refStr, paramMap)
    } else {
        schemaMap, ok := paramMap[tagSchema].(map[string]interface{})
        if !ok {
            return
        }
        refStr, ok := schemaMap[tagRef].(string)
        if !ok {
            return
        }
        getAndReplaceReference(refStr, schemaMap)
    }
}
