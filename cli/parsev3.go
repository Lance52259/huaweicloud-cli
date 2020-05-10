package cli

import (
        "fmt"
        "hwcloudcli/config"
        "hwcloudcli/meta"
        "hwcloudcli/util"
)
//根据swagger3.0规范  解析APIExplorer返回的api详情数据
func parseAndReturnApiDefinitionV3(resultMap map[string]interface{}) (*meta.ApiDefinition, error) {
        var apiDefinition meta.ApiDefinition

        paramArr, err := getParamObjectV3(resultMap, &apiDefinition)
        if nil != err {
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
        if nil != err {
                return nil, err
        }

        return &apiDefinition, nil
}

//swagger3.0 获取接口参数顶层数组
//3.0 将requestBody参数从parameters中独立出来，在标签resuestBody标签下
func getParamObjectV3(resultMap map[string]interface{}, apiDef *meta.ApiDefinition) ([]interface{}, error) {
        pathsMap, ok := resultMap[TAG_PATHS].(map[string]interface{})
        if !ok {
                util.CLIDebug("parsev3.getParamObjectV3 failed:paths not exist")
                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
        }

        pathKey, err := getKeyFromMap(pathsMap)
        if nil != err {
                return nil, err
        }

        apiDef.Request.Path = pathKey
        pathMap, ok := pathsMap[pathKey].(map[string]interface{})
        if !ok {
                util.CLIDebug(fmt.Sprintf("parsev3.getParamObjectV3 failed:path %s parse failed",pathKey))
                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
        }
        //获取公共参数
        commonParamArr, ok := pathMap[TAG_PARAMETERS].([]interface{})
        if(!ok){
                util.CLIDebug("No common parameters")
        }
        method, err := getOperationObject(resultMap, pathMap, apiDef)
        if nil != err {
                return nil, err
        }

        setApiDefinitionDescription(method, apiDef)

        /* 首先从 parameters 数组中拿到非body参数 */
        paramsArr, ok := method[TAG_PARAMETERS].([]interface{})
        if !ok {
                paramsArr = commonParamArr
                util.CLIDebug("no method parameters tag in result")
        }else{
                if(commonParamArr != nil){
                        //公共参数存在
                        paramsArr,err = mergeCommonParameters(commonParamArr,paramsArr)
                        if(err != nil){
                                return nil, err
                        }
                }

        }
        /* 然后从requestBody里拿body参数 */
        bodyMap := getBodyParameterV3(method)
        if (bodyMap == nil) {
                //没有body参数
                return paramsArr, nil
        }
        paramsArr = append(paramsArr, bodyMap)
        return paramsArr, nil
}

//requestBody->content->application/json->schema 这个顺序获取body定义
func getBodyParameterV3(method map[string]interface{}) map[string]interface{} {
        requestBodyMap, ok := method[TAG_REQUESTBODY].(map[string]interface{})
        if (!ok) {
                //没有body参数
                return nil
        }
        contentMap, ok := requestBodyMap[TAG_CONTENT].(map[string]interface{})
        if (!ok) {
                //没有body参数
                return nil
        }
        applicationMap, ok := contentMap[TAG_APPLICATION_JSON].(map[string]interface{})
        if (!ok) {
                //没有body参数
                return nil
        }
        applicationMap[TAG_IN] = string(BODY)
        applicationMap[TAG_DESCRIPTION] = requestBodyMap[TAG_DESCRIPTION]
        applicationMap[TAG_REQUIRED] = requestBodyMap[TAG_REQUIRED]
        return applicationMap
}

//将参数中的$ref引用的对象放在参数对象中
func setReference(paramMap map[string]interface{}) {
        refStr,ok :=paramMap[TAG_REF].(string)
        if(ok){
                //parameters 中直接引用对象  productshort=servicestage&name=ActionOnInstance
                getAndReplaceReference(refStr, paramMap)

        }else{
                schemaMap, ok := paramMap[TAG_SCHEMA].(map[string]interface{})
                if !ok {
                        util.CLIDebug("parsev3.setReference no schema tag in param")
                        return
                }
                refStr, ok := schemaMap[TAG_REF].(string)
                if !ok {
                        util.CLIDebug("parsev3.setReference no  $ref tag in schema")
                        return
                }
                getAndReplaceReference(refStr, schemaMap)
        }
}
