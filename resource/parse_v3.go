// Package resource
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package resource

import (
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strings"
)

// 根据swagger3.0规范  解析APIExplorer服务返回的api详情数据
func parseAndReturnApiDefinitionV3(resultMap map[string]interface{}) (*ApiDefinition, error) {
	var apiDefinition ApiDefinition
	// 设置consumes
	if consumers, ok := resultMap[tagConsumes].(string); ok && len(consumers) > 0 && consumers != "*/*" {
		apiDefinition.Request.ContentType = strings.Split(consumers, quoteSeparator)[1]
	}
	// 设置groupId
	if groupId, ok := resultMap[tagGroupId].(string); ok && len(groupId) > 0 {
		apiDefinition.GroupId = groupId
	}

	paramArr, err := getParamObjectV3(resultMap, &apiDefinition)
	if err != nil {
		return nil, err
	}

	apiParamMap = resultMap
	for i := range paramArr {
		apiParamRefChain = []string{}
		paramMap, ok := paramArr[i].(map[string]interface{})
		if ok {
			setReference(paramMap)
		}
	}

	if err = setApiDefinition(paramArr, &apiDefinition, true); err != nil {
		return nil, err
	}

	return &apiDefinition, nil
}

func getRequestParamV3(resultMap map[string]interface{}, apiDef *ApiDefinition, pathKey string) {
	if basePath, ok := resultMap[tagBasePath].(string); ok && basePath != util.RefSeparator {
		// 若base_path有值且不为“/”，则路径先拼接base_path的值
		apiDef.Request.Path = basePath
	}
	apiDef.Request.Path += pathKey
	// 设置x-apiexplorer-auth
	apiDef.Request.XApiExplorerAuth = true
	if xApiexplorerAuth, ok := resultMap[tagXApiExplorerAuth].(bool); ok {
		apiDef.Request.XApiExplorerAuth = xApiexplorerAuth
	}
}

// swagger3.0 获取接口参数顶层数组
// 3.0 将requestBody参数从parameters中独立出来，在标签requestBody标签下
func getParamObjectV3(resultMap map[string]interface{}, apiDef *ApiDefinition) ([]interface{}, error) {
	pathsMap, ok := resultMap[tagPaths].(map[string]interface{})
	if !ok {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_EMPTY_KEY_ERROR, tagPaths))
	}

	pathKey, err := getKeyFromMap(pathsMap)
	if err != nil {
		return nil, err
	}

	getRequestParamV3(resultMap, apiDef, pathKey)
	pathMap, ok := pathsMap[pathKey].(map[string]interface{})
	if !ok {
		util.CLIDebug("Failed to parse path " + pathKey)
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagPaths))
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
		util.CLIDebug("There is no method parameter in the result.")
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
	bodyMap := getBodyParameterV3(method, &(apiDef.Request))
	if bodyMap == nil {
		// 没有body参数
		return paramsArr, nil
	}
	paramsArr = append(paramsArr, bodyMap)
	return paramsArr, nil
}

// requestBody->content->application/json->schema 这个顺序获取body定义
func getBodyParameterV3(method map[string]interface{}, request *model.CLIRequest) map[string]interface{} {
	requestBodyMap, ok := method[tagRequestBody].(map[string]interface{})
	if !ok {
		// 没有body参数
		return nil
	}
	contentMap, ok := requestBodyMap[tagContent].(map[string]interface{})
	if !ok || len(contentMap) == 0 {
		// 没有body参数
		util.CLIDebug("There is no body parameter in the result.")
		return nil
	}
	var jsonTag string
	// 优先处理media type为：application/json；*/*次之；application/xml再次之；其他情况下，consumer将按application/json处理
	for k := range contentMap {
		if strings.Contains(k, model.JsonContentType) {
			jsonTag = k
			request.ContentType = k
			break
		} else if k == "*/*" {
			jsonTag = k
			request.ContentType = model.JsonContentType
		} else if strings.Contains(k, XmlContentType) {
			if jsonTag == "*/*" {
				continue
			}
			jsonTag = k
			request.ContentType = k
		} else if jsonTag == util.NullString {
			jsonTag = k
		}
	}
	applicationMap, ok := contentMap[jsonTag].(map[string]interface{})
	if !ok {
		// 没有body参数
		return nil
	}
	applicationMap[tagIn] = string(model.Body)
	applicationMap[tagDescription] = requestBodyMap[tagDescription]
	applicationMap[tagRequired] = requestBodyMap[tagRequired]
	return applicationMap
}

// 将参数中的$ref引用的对象放在参数对象中
func setReference(paramMap map[string]interface{}) {
	refStr, ok := paramMap[tagRef].(string)
	if ok {
		// parameters中直接引用对象
		getAndReplaceReference(refStr, paramMap)
		return
	}
	/*
		以下为处理parameters中在schema中引用对象
		"post": {
			"operationId": "CreateMavenRepo",
			"parameters": [
				{
					"in": "body",
					"name": "CreateMavenRepoRequestBody",
					"required": true,
					"schema": {"$ref": "#/definitions/IDERepositoryDO"}
				}
			]
		}
	*/
	schemaMap, ok := paramMap[tagSchema].(map[string]interface{})
	if !ok {
		return
	}
	refStr, ok = schemaMap[tagRef].(string)
	if ok {
		getAndReplaceReference(refStr, schemaMap)
		return
	}
	/*
		以下为处理API3.0规范下,Body体为数组类型的场景
		"delete": {
			"requestBody": {
				"content": {
					"application/json": {
						"schema": {
							"type": "array",
							"minItems": 1,
							"maxItems": 10,
							"items": {"$ref": "#/components/schemas/Key"}
						}
					}
				}
			}
		}
	*/
	tagItemsMap, ok := schemaMap[tagItems].(map[string]interface{})
	if !ok {
		return
	}
	refStr, ok = tagItemsMap[tagRef].(string)
	if !ok {
		return
	}
	getAndReplaceReference(refStr, schemaMap)
}

/*
处理parameter中引用schema/definitions的简单类型场景

	"parameters": {
		"Limit": {
			"description": "单页最大结果数。",
			"in": "query",
			"name": "limit",
			"required": false,
			"schema": {"$ref": "#/components/schemas/Limit"}
		}
	}

	"components": {
		"schemas": {
			"Limit": {
				"default": 100,
				"description": "单页最大结果数。",
				"format": "int32",
				"maximum": 200,
				"minimum": 1,
				"type": "integer"
			}
		}
	}
*/
func setTypeAndRangeFromRef(schemaMap map[string]interface{}, paramTmp *common.InnerParam) {
	if refStr, ok := schemaMap[tagRef].(string); ok {
		refTmpArr := strings.Split(refStr, util.RefSeparator)
		refMap, ok := schemaMap[refTmpArr[len(refTmpArr)-1]].(map[string]interface{})
		if !ok {
			util.CLIDebug(fmt.Sprintf("Failed to obtain $ref parameter. Cause: %s does not exist.", refStr))
			return
		}
		if paramType, ok := refMap[typeStr].(string); ok {
			paramTmp.ParamType = paramType
			setParamRange(paramType, refMap, paramTmp)
		}
	}
}
