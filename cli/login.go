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
	USERNAME = "username"
	PASSWORD = "password"
	DOMAIN_NAME = "domain"
)

func isContainProject(command []string) bool {
    inputSlice := command[2:]

    for index := 0; index < len(inputSlice); index++ {
    	project := config.ParamPrefix + config.PROJECT + "="
    	if strings.Contains(inputSlice[index], project) {
    		return true
		}
	}

	return false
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
	paramMap[config.PROJECT] = "auth.scope.project.id"
}

func isDomainToken(isProject bool, key string, paramMap map[string]string) bool {

	return !isProject && DOMAIN_NAME == key && !config.IsKeyEmpty(paramMap, SCOPE_DOMAIN)
}

func replaceParam(inputSlice []string, paramSlice []string) ([]string, error){
	paramMap := make(map[string]string)

	buildUserAuthMap(paramMap)
	isProject := isContainProject(inputSlice)

	userAuthParam := append(UserAuthentication, config.REGION)
	userAuthParam = append(userAuthParam, config.PROJECT)
	for index := 0; index < len(inputSlice); index++ {
		key, value := getParamDetail(inputSlice[index])

		if !util.IsContainParam(key, userAuthParam) {
			continue
		}

		paramSlice = append(paramSlice, getParamByFormat(paramMap[key],value))
		if isDomainToken(isProject, key, paramMap) {
			paramSlice = append(paramSlice, getParamByFormat(paramMap[SCOPE_DOMAIN],value))
		}
	}

	return paramSlice, nil
}

func getUserAuthParam(input []string) []string {
	var paramSlice []string
	var err error
	equation := "="

	paramSlice = append(paramSlice, "hcloud")
	paramSlice = append(paramSlice, "iam")
	paramSlice = append(paramSlice, "CreateUserToken")
	str := config.ParamPrefix + "auth.identity.methods" + equation + PASSWORD
	paramSlice = append(paramSlice, str)
	paramSlice, err = replaceParam(input, paramSlice)
	if nil != err {
		fmt.Println(err)
		return nil
	}

	return paramSlice
}

func getToken(response *http.Response) (string, error) {
	if meta.IsSuccess(response.StatusCode) && response.Header[config.X_SUBJECT_TOKEN] != nil {
		return response.Header[config.X_SUBJECT_TOKEN][0], nil
	}

	return "", fmt.Errorf("do user Authentication failed")
}

func processUserAuth(ctx *Context) (string, error) {
	/* construct api request */
	var cliRequest meta.CLIRequest

	cliRequest = ctx.command.definition.Request

	region := getValueFromOptions(config.REGION, ctx.inputParams)
	if 0 == len(region) {
		return "", fmt.Errorf("no region in param")
	}

	host, err := meta.GetEndPoint(ctx.command.service, region)
	if nil != err {
		return "", err
	}
	cliRequest.Host = host

	err = ctx.buildPath(&cliRequest)
	if nil != err {
		return "", err
	}

	err = ctx.buildRequestBody(&cliRequest)
	if nil != err {
		return "", err
	}

	body, err := formatRequestData(cliRequest.Body)
	if nil != err {
		return "", err
	}

	url := constructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, "")
	response, err := http.Post(url, "application/json", body)
	if nil != err {
		return "", err
	}

	return getToken(response)
}

func parseUserAuthCommand(ctx *Context, commandStr []string) (err error) {
	var command Command
	command.service = commandStr[1]
	command.operation = commandStr[2]

	command.defFile = getDefFileName(command.service, command.operation)
	command.definition, err = getProductTemplate(command.defFile)
	if nil != err {
		return err
	}

	ParamsLib = getParamsLib(command.definition)
	ctx.command = &command
	ctx.inputParams = commandStr[3:]

	return ctx.transformInputParams(ctx.inputParams)
}

func getIamToken(singleCmd []string) (string, error) {

	paramSlice := getUserAuthParam(singleCmd)
	if nil == paramSlice {
		return "", fmt.Errorf("")
	}

	var ctx = &Context{}
	err := parseUserAuthCommand(ctx, paramSlice)
	if nil != err {
		return "", err
	}

	token, err := processUserAuth(ctx)
	if nil != err {
		return "", err
	}

	return token, nil
}
