package cli

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"net/http"
	"strings"
)

const (
	SCOPE_DOMAIN = "scope_domain"
	USERNAME     = "username"
	PASSWORD     = "password"
	DOMAIN_NAME  = "domain"
)

func isContainProject(command []string) ([]string,bool) {
	inputSlice := command[2:]
	projectIdParamValue := config.NullString
	project := config.ParamPrefix + config.PROJECT_ID + "="
	for index := 0; index < len(inputSlice); index++ {
		param := inputSlice[index]
		if strings.Contains(param, project) {
			return command,true
		}
		//如果存在 --project_id参数
		if strings.Contains(param, config.ParamPrefix + PROJECT_ID + "=") {
			_, projectIdParamValue = getParamDetail(param)
		}
	}
	//如果--project-id不存在  但存在--project_id参数
	if config.NullString != projectIdParamValue {
		command = append(command,project+projectIdParamValue)
		return command,true
	}
	return command,false
}

func getParamByFormat(key string, value string) string {
	return config.ParamPrefix + key + "=" + value
}

func buildUserAuthMap(paramMap map[string]string) {

	paramMap[USERNAME] = "auth.identity.password.user.name"
	paramMap[PASSWORD] = "auth.identity.password.user.password"
	paramMap[DOMAIN_NAME] = "auth.identity.password.user.domain.name"
	paramMap[SCOPE_DOMAIN] = "auth.scope.domain.name"
	paramMap[config.REGION] = config.REGION
	paramMap[config.PROJECT_ID] = "auth.scope.project.id"
}

func isDomainToken(isProject bool, key string, paramMap map[string]string) bool {

	return !isProject && DOMAIN_NAME == key && !config.IsKeyEmpty(paramMap, SCOPE_DOMAIN)
}

func replaceParam(inputSlice []string, paramSlice []string) ([]string, error) {
	paramMap := make(map[string]string)

	buildUserAuthMap(paramMap)
	inputSlice,isProject := isContainProject(inputSlice)

	userAuthParam := append(UserAuthentication, config.REGION)
	userAuthParam = append(userAuthParam, config.PROJECT_ID)
	for index := 0; index < len(inputSlice); index++ {
		key, value := getParamDetail(inputSlice[index])

		if !util.IsContainParam(key, userAuthParam) {
			continue
		}

		paramSlice = append(paramSlice, getParamByFormat(paramMap[key], value))
		if isDomainToken(isProject, key, paramMap) {
			paramSlice = append(paramSlice, getParamByFormat(paramMap[SCOPE_DOMAIN], value))
		}
	}

	return paramSlice, nil
}

func setAuthParamsByPosition(inputParams []string, ctx *Context) {
	for index := 0; index < len(inputParams); index++ {
		paramKey, _ := getParamDetail(inputParams[index])
		if config.REGION == paramKey {
			ctx.options = append(ctx.options, inputParams[index])
		} else {
			ctx.bodyParams = append(ctx.bodyParams, inputParams[index])
		}

	}
}

func getUserAuthParam(input []string, ctx *Context) error {
	var paramSlice []string
	var err error
	equation := "="
	str := config.ParamPrefix + "auth.identity.methods" + equation + PASSWORD
	paramSlice = append(paramSlice, str)
	paramSlice, err = replaceParam(input, paramSlice)
	if nil != err {
		fmt.Println(err)
		return nil
	}

	var command Command
	ctx.inputParams = paramSlice[:]

	setAuthParamsByPosition(ctx.inputParams, ctx)
	command.definition, err = getAuthTemplate(ctx.bodyParams)
	if nil != err {
		return err
	}

	command.service = "iam"
	ctx.command = &command

	return nil
}

func getToken(response *http.Response) (string, error) {
	if isSuccess(response.StatusCode) && response.Header[config.X_SUBJECT_TOKEN] != nil {
		return response.Header[config.X_SUBJECT_TOKEN][0], nil
	}

	return "", fmt.Errorf(util.GetMessage(util.MSG_AUTH_FAILED_ERROR,config.Language))
}

func processUserAuth(ctx *Context) (string, error) {
	/* construct api request */
	cliRequest := ctx.command.definition.Request

	var region string

        if(meta.EnvType == "beta") {
		region = "cn-north-7"
	} else{
		region = getValueFromOptions(config.REGION, ctx.inputParams)
		if 0 == len(region) {
			return "", fmt.Errorf(util.GetMessage1(util.MSG_PARAM_REQUIRED_MISSING_ERROR,config.Language,config.REGION))
		}
	}

	host, err := GetEndPoint(ctx.command.service, region)
	if nil != err {
		return "", err
	}

	if 0 == len(host) {
		return "",fmt.Errorf(util.GetMessage2(util.MSG_PARAM_UNSUPPORT_REGION_ERROR,config.Language,ctx.command.service, region))
	}

	cliRequest.Host = host

	err = ctx.buildPath(&cliRequest)
	if nil != err {
		return "", err
	}

	bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
	if nil != err {
		return "", err
	}
	body, err := formatRequestData(bodyStr)
	if nil != err {
		return "", err
	}

	url := constructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, "")
	request, err := http.NewRequest("POST", url, body)
	if nil != err {
		return "", err
	}
	util.CLIDebug("processUserAuth by url:"+url)
	response, err := sendRequest(request)
	if nil != err {
		return "", err
	}
	return getToken(response)
}

func getBodyMap(strArr []string, value string, outParamMap map[string]interface{}) {
	if 1 == len(strArr) {
		if "methods" == strArr[0] {
			tmpValue := make([]interface{}, 1)
			outParamMap[strArr[0]] = tmpValue
			tmpValue[0] = value
		} else {
			outParamMap[strArr[0]] = value
		}
	} else {
		key := strArr[0]
		paramMap := outParamMap
		if tmpMap, ok := outParamMap[key].(map[string]interface{}); ok {
			paramMap = tmpMap
			getBodyMap(strArr[1:], value, paramMap)
		} else {
			tmpKeyMap := make(map[string]interface{})
			paramMap[key] = tmpKeyMap
			getBodyMap(strArr[1:], value, tmpKeyMap)
			return
		}
	}
}

func getAuthBody(params []string) map[string]interface{} {

	outParamMap := make(map[string]interface{})
	for index := 0; index < len(params); index++ {
		paramKey, paramValue := getParamDetail(params[index])
		strArr := strings.Split(paramKey, config.Separator)
		getBodyMap(strArr, paramValue, outParamMap)
	}

	return outParamMap
}

func getAuthTemplate(params []string) (*meta.ApiDefinition, error) {
	var apiDef meta.ApiDefinition

	apiDef.Request.Path = "/v3/auth/tokens"
	apiDef.Request.Method = "POST"
	apiDef.Request.Scheme = "https"

	var tmpParam meta.InnerParam
	var tmpParams []meta.InnerParam
	for index := 0; index < len(params); index++ {
		tmpParam.ParamName = params[index]
		tmpParams = append(tmpParams, tmpParam)
	}

	apiDef.Params = tmpParams
	apiDef.Request.Body = getAuthBody(params)

	return &apiDef, nil
}

func getIamToken(singleCmd []string) (string, error) {

	var ctx = &Context{}
	err := getUserAuthParam(singleCmd, ctx)
	if nil != err {
		return "", err
	}

	token, err := processUserAuth(ctx)
	if nil != err {
		return "", err
	}

	return token, nil
}
