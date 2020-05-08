package cli

import (
        "bytes"
        "fmt"
        "hwcloudcli/config"
        "hwcloudcli/meta"
        "hwcloudcli/util"
        "io"
        "mime/multipart"
        "net/http"
        "os"
        "sort"
        "strconv"
        "strings"
        "time"
)

type Context struct {
        command      *Command
        inputParams  []string /* 参数列表字符串 */
        innerParams  []string /* 内部参数列表字符串 */
        options      []string /* 选项列表字符串 */
        pathParams   []string /* 在path中的参数字符串 */
        bodyParams   []string /* 在body中的参数字符串 */
        queryParams  []string /* 在query中的参数字符串 */
        headerParams []string /* 在header中的参数字符串 */
        formData     []string /* 在formdata中的参数字符串 */
        authParams   []string /* use Anonymous profile */

        jsonInput   map[string]interface{} /* 添加json 输入 */
        profile     *config.Profile        /* 当前配置 */
        cliRequest  *meta.CLIRequest       /* cli 构造的 request */
        cliResponse *http.Response         /* cli 请求的response */

        region    string /* 命令当前region */
        projectId string /* 操作的projectId */
        isHelp    bool   /* 是否帮助 */
}

/*

 */
func (ctx *Context) transformInputParams(inputParams []string) (err error) {

        /* parse params and options */
        for index := 0; index < len(inputParams); index++ {

                if isNoValueParam(inputParams[index]) {
                        continue
                }

                paramKey, paramValue := getParamDetail(inputParams[index])
                if isAuthParam(paramKey) {
                        ctx.authParams = append(ctx.authParams, inputParams[index])
                        continue
                }

                item, paramPosition, err := transformParam(paramKey, paramValue)
                if nil != err {
                        return err
                }

                switch paramPosition {
                case BODY:
                        ctx.bodyParams = append(ctx.bodyParams, item)
                case OPTION:
                        ctx.options = append(ctx.options, item)
                case PATH:
                        ctx.pathParams = append(ctx.pathParams, item)
                case QUERY:
                        ctx.queryParams = append(ctx.queryParams, item)
                case HEADER:
                        ctx.headerParams = append(ctx.headerParams, item)
                case FORM_DATA:
                        ctx.formData = append(ctx.formData, item)
                default:
                        return fmt.Errorf(util.GetMessage2(util.MSG_PARAM_INVALID_POSITION_ERROR,config.Language, item, string(paramPosition)))
                }
        }

        jsonInputMap, err := getInputJsonFile(inputParams)
        if nil != err {
                return err
        }

        sort.Strings(ctx.bodyParams)
        ctx.jsonInput = jsonInputMap
        ctx.inputParams = inputParams

        return
}

func (ctx *Context) useAnonymousProfile(targetParam []string) bool {
        for index := 0; index < len(ctx.authParams); index++ {
                paramKey, _ := getParamDetail(ctx.authParams[index])
                if util.IsContainParam(paramKey, targetParam) {
                        return true
                }
        }

        return false
}

func (ctx *Context) getAnonymousAKSK() (string, string) {

        var accessKey, secretKey string
        for index := 0; index < len(ctx.authParams); index++ {
                authParam := ctx.authParams[index]
                paramKey, paramValue := getParamDetail(authParam)
                if config.ACCESS_KEY == paramKey {
                        accessKey = paramValue
                        continue
                }

                if config.SECRET_KEY == paramKey {
                        secretKey = paramValue
                        continue
                }
        }

        return accessKey, secretKey
}

func (ctx *Context) getRegion() (string, error) {

        region := getValueFromOptions(config.REGION, ctx.options)

        /* only support global endpoint */
        if isNormalGlobalService(ctx.command.service) {
                region = meta.GlobalRegion
        }

        /* find profile */
        if 0 == len(region) {
                region = ctx.profile.Region
                if 0 == len(region) {
                        /* support global endpoint */
                        if isSpecialGlobalService(ctx.command.service) {
                                region = meta.GlobalRegion
                        } else {
                                return "", fmt.Errorf(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP,config.Language))
                        }
                }
        }

        return region, nil
}

func (ctx *Context) buildHost(cliRequest *meta.CLIRequest) error {

        region, err := ctx.getRegion()
        if nil != err {
                return err
        }
        ctx.region = region

        endpoint, err := GetEndPoint(ctx.command.service, region)
        if nil != err {
                return err
        }

        if 0 == len(endpoint) {
                return fmt.Errorf(util.GetMessage2(util.MSG_PARAM_UNSUPPORT_REGION_ERROR,config.Language, ctx.command.service, region))
        }

        if OBS_SERVER == ctx.command.service {
                bucket := getItemValueByName(ctx.headerParams, "Host")
                if len(bucket) > 0 {
                        /* self defined host */
                        if util.IsSelfDefHost(bucket) {
                                cliRequest.Host = bucket
                                return nil
                        }

                        cliRequest.Host = bucket + "."
                }
        }

        cliRequest.Host += endpoint
        util.CLIDebug("endpoint: " + endpoint)

        return nil
}

func getValueFromOptions(targetKey string, options []string) string {
        for index := 0; index < len(options); index++ {
                key, value := getParamDetail(options[index])
                if key == targetKey {
                        return value
                }
        }
        return ""
}

func (ctx *Context) buildPath(cliRequest *meta.CLIRequest) error {

        /* nothing to do */
        if !strings.Contains(cliRequest.Path, "{{") {
                return nil
        }

        /* find path */
        var project string
        templateCtx := make(map[string]string, 10)
        for index := 0; index < len(ctx.pathParams); index++ {
                param := ctx.pathParams[index]
                paramKey, paramValue := getParamDetail(param)
                templateCtx[paramKey] = paramValue
        }

        /* find profile */
        if strings.Contains(cliRequest.Path, "{{project_id}}") && (0 == len(templateCtx[PROJECT_ID])) {
                project = getValueFromOptions(config.PROJECT_ID, ctx.options)
                if 0 != len(project) {
                        templateCtx[PROJECT_ID] = project
                } else {
                        project = ctx.profile.GetProjectId()
                        templateCtx[PROJECT_ID] = project
                        if 0 == len(project) {
                                return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_INVALID_ERROR,config.Language, PROJECT_ID))
                        }
                }
        }

        /* fill other filed */
        ctx.projectId = project
        if nil != ctx.jsonInput {
                cliRequest.Path = util.Render(cliRequest.Path, ctx.jsonInput["path"])
        } else {
                cliRequest.Path = util.Render(cliRequest.Path, templateCtx)
        }

        return nil
}

//如果单个的key对应的是数组 遍历数组拼接query字符串
func addQueryParameters(queryKey string, values []interface{}) (queryStr string, err error) {
        for _, item := range values {
                if v, ok := item.(string); ok {
                        queryStr += "&" + queryKey + "=" + v
                } else if v, ok := item.(float64); ok {
                        queryStr += "&" + queryKey + "=" + strconv.FormatFloat(v, 'f', -1, 64)
                } else if v, ok := item.(bool); ok {
                        queryStr += "&" + queryKey + "=" + strconv.FormatBool(v)
                } else {
                        return queryStr, fmt.Errorf(util.GetMessage1(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR,config.Language, queryKey))
                }
        }
        return queryStr, nil
}

func (ctx *Context) buildQuery(cliRequest *meta.CLIRequest) (err error) {
        var queryStr string
        if nil != ctx.jsonInput {
                queryInput := ctx.jsonInput["query"]
                if queryParam, ok := queryInput.(map[string]interface{}); ok {
                        for queryKey, queryValue := range queryParam {
                                //json中 数据类型有数字 字符串 布尔 Null(匹配字符串转成空字符串"") 数组 和 对象(json对象)
                                //query我们这里不支持复杂对象
                                if strValue, ok := queryValue.(string); ok {
                                        queryStr += "&" + queryKey + "=" + strValue
                                } else if floatValue, ok := queryValue.(float64); ok {
                                        queryStr += "&" + queryKey + "=" + strconv.FormatFloat(floatValue, 'f', -1, 64)
                                } else if boolValue, ok := queryValue.(bool); ok {
                                        queryStr += "&" + queryKey + "=" + strconv.FormatBool(boolValue)
                                } else if arrayValue, ok := queryValue.([]interface{}); ok {
                                        paramStr, err := addQueryParameters(queryKey, arrayValue)
                                        if (err != nil) {
                                                return err
                                        }
                                        queryStr += paramStr
                                } else {
                                        return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR,config.Language, queryKey))
                                }
                        }
                }
        } else {
                for index := 0; index < len(ctx.queryParams); index++ {
                        param := ctx.queryParams[index]
                        paramKey, paramValue := getParamDetail(param)
                        queryStr += "&" + paramKey + "=" + paramValue
                }
        }

        if 0 == len(queryStr) {
                return nil
        }

        cliRequest.Query = "?" + queryStr[1:]
        return nil
}

func (ctx *Context) buildRequestBody(cliRequest *meta.CLIRequest) (err error) {

        if nil != ctx.jsonInput {
                if jsonBody, ok := ctx.jsonInput["body"].(map[string]interface{}); ok {
                        cliRequest.Body, err = util.ConvertMapToJsonStr(jsonBody)
                        if err != nil {
                                return fmt.Errorf(util.GetMessage(util.MSG_PARAM_JSON_PARSE_FAILED_ERROR,config.Language))
                        }
                }

                return
        }

        requestBody, err := getRequestTemplateBody(ctx.command.definition)
        if nil != err {
                return fmt.Errorf(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR,config.Language))
        }

        if nil == requestBody {
                return
        }

        cliRequest.Bodymap, err = buildBody(ctx.bodyParams, requestBody)
        if nil != err {
                return err
        }

        cliRequest.Body, err = util.ConvertMapToJsonStr(cliRequest.Bodymap["body"])
        if err != nil {
                return fmt.Errorf("parse body str failed")
        }

        if util.IsDebug() {
                fmt.Println("---------------------------debug info begin-----------------------------------")
                util.PrintPrettyJson(cliRequest.Body.(string))
                fmt.Println("---------------------------debug info end-----------------------------------")
        }

        return
}

func (ctx *Context) buildFormData(cliRequest *meta.CLIRequest) (err error) {
        if 0 == len(ctx.formData) {
                return
        }

        formDataBuff := &bytes.Buffer{}
        mpWriter := multipart.NewWriter(formDataBuff)

        for index := 0; index < len(ctx.formData); index++ {

                param := ctx.formData[index]
                paramKey, paramValue := getParamDetail(param)
                innerParam, err := getInnerParam(param)
                if nil != err {
                        return err
                }

                if string(FILE) != innerParam.ParamType {
                        err = mpWriter.WriteField(paramKey, paramValue)
                        if nil != err {
                                return err
                        }
                        continue
                }

                formFile, formFileErr := mpWriter.CreateFormFile(paramKey, paramValue)
                if nil != formFileErr {
                        return formFileErr
                }

                file, fileErr := os.Open(paramValue)
                if nil != fileErr {
                        return fileErr
                }

                _, fileCopyErr := io.Copy(formFile, file)
                if nil != fileCopyErr {
                        return fileCopyErr
                }
                _ = file.Close()
        }

        err = mpWriter.Close()
        if nil != err {
                return
        }
        cliRequest.ContentType = mpWriter.FormDataContentType()
        cliRequest.Body = formDataBuff

        return
}

func (ctx *Context) getRequestHeader(cliRequest *meta.CLIRequest) {

        if nil != ctx.jsonInput {
                headerInput := ctx.jsonInput["header"]
                if headerParam, ok := headerInput.(map[string]interface{}); ok {
                        for headerKey, headerValue := range headerParam {
                                //transformParam
                                cliRequest.Headers = append(cliRequest.Headers, config.ParamPrefix+headerKey+"="+headerValue.(string))
                        }
                }
        } else {
                cliRequest.Headers = ctx.headerParams
        }
}

func (ctx *Context) getAuthMode() meta.AuthMode {

        /* obs is special, only support ak/sk mode */
        if OBS_SERVER == ctx.command.service {
                return meta.OBS_AKSK
        }

        /* input first */
        optionValue := getValueFromOptions(config.MODE, ctx.options)
        if 0 != len(optionValue) {
                return meta.AuthMode(optionValue)
        }

        /* profile next */
        return ctx.profile.AuthMode
}

func (ctx *Context) buildRequest(cliRequest *meta.CLIRequest) (err error) {

        err = ctx.buildHost(cliRequest)
        if nil != err {
                return
        }

        err = ctx.buildPath(cliRequest)
        if nil != err {
                return
        }

        err = ctx.buildQuery(cliRequest)
        if nil != err {
                return
        }
        err = ctx.buildRequestBody(cliRequest)
        if nil != err {
                return
        }

        err = ctx.buildFormData(cliRequest)
        if nil != err {
                return
        }

        ctx.getRequestHeader(cliRequest)

        cliRequest.Scheme = "https"
        cliRequest.AuthMode = ctx.getAuthMode()

        return
}

func (ctx *Context) constructCLIRequest() (meta.CLIRequest, error) {

        var cliRequest meta.CLIRequest
        var err error
        cliRequest = ctx.command.definition.Request

        err = ctx.buildRequest(&cliRequest)

        return cliRequest, err
}

//获取endopoint
//endpoint没拿到的场景有两种，一种是返回err；一种是err为nil，但是没有匹配到region，返回的endpoint是空
func GetEndPoint(service, region string) (endpoint string, err error) {

        endpoint = tryGetEndpoint(service, region)
        if len(endpoint) > 0 {
                return
        }

        serviceEndpoint, err := GetServiceEndpoint(service)
        if nil != err {
                return "", err
        }

        return serviceEndpoint.MatchEndpoint(region), nil
}

func tryGetEndpoint(service, region string) (endpoint string) {

        endpointCache, cacheErr := meta.GetEndpointCache(service)
        if nil == cacheErr && !endpointCache.IsExpired() {
                if serviceEndpoint, ok := endpointCache.Data.(*meta.ServiceEndpointInfo); ok {
                        endpoint = serviceEndpoint.MatchEndpoint(region)
                        if len(endpoint) > 0 {
                                return endpoint
                        }
                }
        }

        return ""
}

func GetServiceEndpoint(service string) (*meta.ServiceEndpointInfo, error) {

        remoteEndpoint, remoteErr := getRemoteEndpoint(service)
        if nil == remoteErr {
                /* save file */
                filename := meta.GetFullFileName(service, meta.EndpointFile)
                newCache := meta.NewFileCache(meta.FC_HOST, filename)
                newCache.SetCacheData(remoteEndpoint)
                util.MakeDirIfNotExist(meta.GetServicePath(service))
                _ = newCache.UpdateTime()
                return remoteEndpoint, nil
        }

        /* get remote endpoint failed,  we will try expired endpoint */
        endpointCache, cacheErr := meta.GetEndpointCache(service)
        if nil == cacheErr && endpointCache.IsExpired() {
                if util.IsDebug() {
                        fmt.Println(util.GetMessage(util.MSG_ENDPOINT_REMOTE_FAILED_ERROR,config.Language))
                }

                _ = endpointCache.UpdateTime()
                return endpointCache.Data.(*meta.ServiceEndpointInfo), nil
        }

        return nil, fmt.Errorf(util.GetMessage(util.MSG_ENDPOINT_FAILED_ERROR,config.Language))
}

func SetInnerRequestFlag() {
        if "beta" == meta.EnvType {
                InnerRequestFlag = true
        } else {
                InnerRequestFlag = false
        }
}

func getRemoteEndpoint(service string) (*meta.ServiceEndpointInfo, error) {
        /* one page is enough */
        offset := 0
        endpointUrl := fmt.Sprintf("%s?productshort=%s&limit=%d&offset=%d", config.EndPointsUrl, getServiceName(service), meta.MaxRegionNum, offset)
        util.CLIDebug(fmt.Sprintf("EndPointsUrl=%v", endpointUrl))
        request, err := http.NewRequest("GET", endpointUrl, bytes.NewBuffer([]byte("")))
        if nil != err {
                return nil, err
        }
        response, err := sendRequest(request)
        if nil != err {
                return nil, err
        }

        bodyByte, err := parseResponseBody(response)
        if nil != err {
                return nil, err
        }

        groupInfo, err := parseEndpoint(bodyByte)
        if nil != err {
                return nil, err
        }

        endpointInfo := meta.ServiceEndpointInfo{}
        endpointInfo.Service = service
        endpointInfo.GroupInfo = groupInfo
        endpointInfo.UpdateTime = time.Now().Unix()

        return &endpointInfo, nil
}
