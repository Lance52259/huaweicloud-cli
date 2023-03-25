// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package cli

import (
	"github.com/c-bata/go-prompt"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"sort"
	"strings"
)

func parseServices(resultMap map[string]interface{}) []meta.ServiceDefinition {
	serviceArr, ok := resultMap["products"].([]interface{})
	if !ok {
		return nil
	}
	category, ok := resultMap["name"].(string)
	if !ok {
		category = util.NullString
	}
	serviceDefinition := meta.ServiceDefinition{Category: category}
	var serviceDefinitionList []meta.ServiceDefinition
	var suggest prompt.Suggest
	var shortName string
	var description string
	var hasData bool
	var isGlobal bool
	for _, service := range serviceArr {
		if serviceMap, ok := service.(map[string]interface{}); ok {
			shortName, ok = serviceMap["productshort"].(string)
			if !ok || shortName == util.NullString {
				continue
			}
			if hasData, ok = serviceMap["has_data"].(bool); !ok || !hasData {
				continue
			}
			description, ok = serviceMap["name"].(string)
			if !ok || description == util.NullString {
				description = shortName
			}
			suggest.Text = shortName
			suggest.Description = description
			serviceDefinition.Service = suggest
			if isGlobal, ok = serviceMap["is_global"].(bool); ok {
				serviceDefinition.IsGlobal = isGlobal
			}
			serviceDefinitionList = append(serviceDefinitionList, serviceDefinition)
		}
	}
	return serviceDefinitionList
}

// 解析获取service列表的返回数据
func parseServicesDate(responseBodyBytes []byte) ([]meta.ServiceDefinition, error) {
	var services []meta.ServiceDefinition
	var dataMap map[string]interface{}
	if err := util.ConvertStrToMap(string(responseBodyBytes), &dataMap); err != nil {
		return nil, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
	}
	servicesMap, ok := dataMap[groupsStr]
	if !ok {
		return services, util.ApiExplorerTagError(util.GetMessage(util.MSG_APIEXPLORE_HAS_NO_SERVICE_ERROR))
	}
	if dataArr, ok := servicesMap.([]interface{}); ok {
		for _, data := range dataArr {
			if resultMap, ok := data.(map[string]interface{}); ok {
				services = append(services, parseServices(resultMap)...)
			}
		}
	}
	return services, nil
}

// 解析调用APIE接口远程获取的version列表
func parseAPIEVersions(bodyByte []byte, versionList *meta.VersionDefinition) (uint16, error) {
	var dataMap map[string]interface{}
	if err := util.ConvertStrToMap(string(bodyByte), &dataMap); err != nil {
		return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
	}
	if versionList.Count == 0 {
		count, isExist := dataMap["count"]
		if !isExist {
			return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "the response body does not contain 'count' field."))
		}
		num, ok := count.(float64)
		if !ok {
			return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'count' in the response body is not float64 type."))
		}
		versionList.Count = uint16(num)

		isMultipleVersion, isExist := dataMap["is_multiple_version"]
		if !isExist {
			return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "the response body does not contain 'is_multiple_version' field."))
		}
		isMultiple, ok := isMultipleVersion.(bool)
		if !ok {
			return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'is_multiple_version' in the response body is not bool type."))
		}
		versionList.IsMultipleVersion = isMultiple
	}
	versions, ok := dataMap["versions"]
	if !ok {
		return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "the response body does not contain 'versions' field."))
	}
	versionsArr, ok := versions.([]interface{})
	if !ok {
		return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'versions' in the response body is not an array."))
	}
	versionList.Versions = append(versionList.Versions, versionsArr...)
	return versionList.Count, nil
}

// 解析从OBS的Origin文件获取的version列表
func parseOriginVersions(command *model.Command, responseBodyBytes []byte) ([]string, error) {
	var versionList []string
	var dataMap map[string]interface{}
	if err := util.ConvertStrToMap(string(responseBodyBytes), &dataMap); err != nil {
		return versionList, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
	}
	if isMultipleVersion, ok := dataMap["is_multiple_version"]; ok {
		if multiple, ok := isMultipleVersion.(bool); ok {
			command.IsMultipleVersion = multiple
		}
	}
	if versions, ok := dataMap["versions"]; ok {
		if versionSlice, ok := versions.([]interface{}); ok {
			versionList = parseVersions(versionSlice)
		}
	}
	return versionList, nil
}

// 从获取version列表的返回体中取出version列表
func parseVersions(versions []interface{}) []string {
	var versionList []string
	for _, versionStruct := range versions {
		versionMap, ok := versionStruct.(map[string]interface{})
		if !ok {
			continue
		}
		version, ok := versionMap["name"]
		if !ok {
			continue
		}
		if versionStr, ok := version.(string); ok {
			versionList = append(versionList, versionStr)
		}
	}
	// 按字母顺序倒序保存
	sort.Sort(sort.Reverse(sort.StringSlice(versionList)))
	return versionList
}

// 解析调用APIE接口获取的endpoints列表数据
func parseAPIEEndpoints(endpointByte []byte, endpointList *meta.EndpointList) (uint16, error) {
	var endpointCount uint16
	endpointMap := make(map[string]interface{})
	if err := util.ConvertStrToMap(string(endpointByte), &endpointMap); err != nil {
		return endpointCount, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
	}
	count, ok := endpointMap["count"].(float64)
	if !ok || count == 0 {
		return endpointCount, util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
	}
	endpointCount = uint16(count)
	endpointGroupSlice, ok := endpointMap[groupsStr].([]interface{})
	if !ok {
		return endpointCount, util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
	}
	parseEndpoints(endpointGroupSlice, endpointList)
	return endpointCount, nil
}

// 解析从OBS的Origin文件获取的endpoints列表数据
func parseOriginEndpoints(endpointByte []byte, endpointList *meta.EndpointList) error {
	endpointMap := make(map[string]interface{})
	if err := util.ConvertStrToMap(string(endpointByte), &endpointMap); err != nil {
		return util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
	}
	endpointGroupSlice, ok := endpointMap[groupsStr].([]interface{})
	if !ok {
		return util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
	}
	parseEndpoints(endpointGroupSlice, endpointList)
	return nil
}

// 解析获取的endpoints列表数据
func parseEndpoints(endpointGroupSlice []interface{}, endpointList *meta.EndpointList) {
	var endpointDefinition meta.EndpointDefinition
	for _, item := range endpointGroupSlice {
		if itemMap, ok := item.(map[string]interface{}); ok {
			endpointDefinition.Region, ok = itemMap["region_id"].(string)
			if !ok {
				continue
			}
			endpoints, ok := itemMap["domain_urls"].([]interface{})
			if !ok {
				// 此处兼容旧的离线数据包数据
				if domainUrl, ok := itemMap["domain_url"]; ok {
					endpoints = []interface{}{domainUrl}
				} else {
					continue
				}
			}
			var endpointStrList []string
			for _, endpoint := range endpoints {
				if e, ok := endpoint.(string); ok {
					endpointStrList = append(endpointStrList, e)
				}
			}
			endpointDefinition.Endpoints = endpointStrList
			endpointDefinition.GroupId, ok = itemMap["group_id"].(string)
			if !ok {
				endpointList.GroupList = append(endpointList.GroupList, endpointDefinition)
				continue
			}
			endpointList.GroupList = append(endpointList.GroupList, endpointDefinition)
		}
	}
}

// 调用APIE接口返回的operation列表信息保存在入参的operationList中
func parseAPIEOperations(bodyByte []byte, operationList *meta.OperationList) (uint16, error) {
	var apiCount uint16
	var dataMap = make(map[string]interface{})
	err := util.ConvertStrToMap(string(bodyByte), &dataMap)
	if err != nil {
		return apiCount, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
	}
	count, isExist := dataMap["count"].(float64)
	if !isExist {
		return apiCount, util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
	}
	if count == 0 {
		return apiCount, nil
	}
	apiCount = uint16(count)
	apiArr, ok := dataMap["api_basic_infos"].([]interface{})
	if !ok {
		return apiCount, util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
	}
	parseOperations(apiArr, operationList)
	return apiCount, nil
}

// 把从OBS的Origin元数据中拿到的Operation列表保存在入参operationList中
func parseOriginOperations(bodyByte []byte, operationList *meta.OperationList) error {
	var dataMap = make(map[string]interface{})
	err := util.ConvertStrToMap(string(bodyByte), &dataMap)
	if err != nil {
		return util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
	}
	apiArr, ok := dataMap["api_basic_infos"].([]interface{})
	if !ok {
		return util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
	}
	parseOperations(apiArr, operationList)
	return nil
}

func parseOperations(OperationArr []interface{}, operationList *meta.OperationList) {
	var opeDef meta.OperationDefinition
	var opeToLow string
	var desc string
	var version string
	for _, operation := range OperationArr {
		// 接口版本切片
		apiMap, ok := operation.(map[string]interface{})
		if !ok {
			continue
		}
		operation, ok := apiMap["name"].(string)
		if !ok {
			continue
		}
		desc, ok = apiMap["summary"].(string)
		if !ok {
			desc = operation
		}
		version, ok = apiMap["info_version"].(string)
		if !ok {
			version = util.NullString
		}
		// 尚无api信息，就构造一个并赋值当前值
		opeToLow = strings.ToLower(operation)
		opeDef, ok = operationList.ApiList[opeToLow]
		if !ok {
			opeDef.Name = operation
			opeDef.Versions = []string{version}
			opeDef.Suggests = map[string]string{version: desc}
		} else {
			// 在接口opeDef结构体的Versions中添加接口所有版本;Suggests中添加{版本:描述}
			compOperationDefinition(&opeDef, version, desc)
		}
		operationList.ApiList[opeToLow] = opeDef
	}
}

// 解析operation详情信息的返回体
func parseApiDetailsData(responseBodyByte []byte) (*meta.ApiDefinition, error) {
	var dataMap = make(map[string]interface{})
	if err := util.ConvertStrToMap(string(responseBodyByte), &dataMap); err != nil {
		return nil, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
	}
	return getApiDefinition(dataMap)
}
