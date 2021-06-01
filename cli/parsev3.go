// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "encoding/xml"
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "reflect"
    "strings"
)

type ApiRequestBodyMap map[string]interface{}

type ApiRequestBodyItem []interface{}

type xmlMapEntry struct {
    XMLName xml.Name
    Value   string `xml:",chardata"`
}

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

    err = setApiDefinition(paramArr, &apiDefinition, true)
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
    apiDef.Request.XApiExplorerAuth = true
    if xApiexplorerAuth, ok := resultMap[tagXApiExplorerAuth].(bool); ok {
        apiDef.Request.XApiExplorerAuth = xApiexplorerAuth
    }
}

// swagger3.0 获取接口参数顶层数组
// 3.0 将requestBody参数从parameters中独立出来，在标签requestBody标签下
func getParamObjectV3(resultMap map[string]interface{}, apiDef *meta.ApiDefinition) ([]interface{}, error) {
    pathsMap, ok := resultMap[tagPaths].(map[string]interface{})
    if !ok {
        return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_EMPTY_KEY_ERROR, tagPaths))
    }

    pathKey, err := getKeyFromMap(pathsMap)
    if err != nil {
        return nil, err
    }

    getRequestParamV3(resultMap, apiDef, pathKey)
    pathMap, ok := pathsMap[pathKey].(map[string]interface{})
    if !ok {
        util.CLIDebug("Failed to parse the path " + pathKey)
        return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagPaths))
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
        util.CLIDebug("There is no tag for the method parameter in the result.")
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
func getBodyParameterV3(method map[string]interface{}, request *meta.CLIRequest) map[string]interface{} {
    requestBodyMap, ok := method[tagRequestBody].(map[string]interface{})
    if !ok {
        // 没有body参数
        return nil
    }
    contentMap, ok := requestBodyMap[tagContent].(map[string]interface{})
    if !ok || len(contentMap) == 0 {
        // 没有body参数
        util.CLIDebug("There is no body parameter in this openApi.")
        return nil
    }
    var jsonTag string
    // 优先处理media type为：application/json；*/*次之；application/xml再次之；其他情况下，consumer将按application/json处理
    for k := range contentMap {
        if strings.Contains(k, tagApplicationJson) {
            jsonTag = k
            request.ContentType = k
            break
        } else if k == "*/*" {
            jsonTag = k
            request.ContentType = tagApplicationJson
        } else if strings.Contains(k, xmlContentType) {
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

// 将Map序列化为XML格式的字符串
func (bodyMap ApiRequestBodyMap) MarshalXML(encoder *xml.Encoder, startElement xml.StartElement) error {
    if len(bodyMap) == 0 {
        return nil
    }
    err := encoder.EncodeToken(startElement)
    if err != nil {
        return err
    }
    for k, v := range bodyMap {
        switch reflect.TypeOf(v).Kind() {
        case reflect.Map:
            bodies, ok := v.(map[string]interface{})
            if !ok {
                continue
            }
            ps := xml.StartElement{Name: xml.Name{Local: k}}
            err = ApiRequestBodyMap(bodies).MarshalXML(encoder, ps)
            if err != nil {
                return err
            }
        case reflect.Slice, reflect.Array:
            bodies, ok := v.([]interface{})
            if !ok {
                continue
            }
            ps := xml.StartElement{Name: xml.Name{Local: k}}
            err = ApiRequestBodyItem(bodies).MarshalXML(encoder, ps)
            if err != nil {
                return err
            }
        default:
            valueStr, err := util.InterfaceToString(k, v)
            if err != nil {
                return err
            }
            err = encoder.Encode(xmlMapEntry{XMLName: xml.Name{Local: k}, Value: valueStr})
            if err != nil {
                return err
            }
        }

    }
    return encoder.EncodeToken(startElement.End())
}

// 将数组序列化为XML格式的字符串
func (bodyItem ApiRequestBodyItem) MarshalXML(encoder *xml.Encoder, startElement xml.StartElement) error {
    if len(bodyItem) == 0 {
        return nil
    }
    err := encoder.EncodeToken(startElement)
    if err != nil {
        return err
    }
    for _, v := range bodyItem {
        switch reflect.TypeOf(v).Kind() {
        case reflect.Map:
            bodies, ok := v.(map[string]interface{})
            if !ok {
                continue
            }
            ps := xml.StartElement{Name: xml.Name{Local: startElement.Name.Local}}
            err = ApiRequestBodyMap(bodies).MarshalXML(encoder, ps)
            if err != nil {
                return err
            }
        case reflect.Slice, reflect.Array:
            bodies, ok := v.([]interface{})
            if !ok {
                continue
            }
            ps := xml.StartElement{Name: xml.Name{Local: startElement.Name.Local}}
            err = ApiRequestBodyItem(bodies).MarshalXML(encoder, ps)
            if err != nil {
                return err
            }
        default:
            valueStr, err := util.InterfaceToString(startElement.Name.Local, v)
            if err != nil {
                return err
            }
            err = encoder.Encode(xmlMapEntry{XMLName: xml.Name{Local: startElement.Name.Local}, Value: valueStr})
            if err != nil {
                return err
            }
        }

    }

    return encoder.EncodeToken(startElement.End())
}

// 处理parameter中引用schema/definitions的简单类型场景
func getTypeFromRef(schemaMap map[string]interface{}, paramTmp *meta.InnerParam) {
    if refStr, ok := schemaMap[tagRef].(string); ok {
        refTmpArr := strings.Split(refStr, util.RefSeparator)
        refMap, ok := schemaMap[refTmpArr[len(refTmpArr)-1]].(map[string]interface{})
        if !ok {
            util.CLIDebug(fmt.Sprintf("Failed to obtain the ref parameter because %s does not exist.", refStr))
            return
        }
        if paramType, ok := refMap[typeStr].(string); ok {
            paramTmp.ParamType = paramType
        }
    }
}
