package cli

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"net/http"
	"runtime"
	"strings"
	"time"
)

const (
	SCOPE_DOMAIN = "scope_domain"
)

var loginParam = []meta.InnerParam {
	{ParamName: "username", Required: true, ParamType: "string", Usage: "user name"},
    {ParamName: "password", Required: true, ParamType: "string", Usage: "user password"},
    {ParamName: "domain", Required: true, ParamType: "string", Usage: "domain id"},
    {ParamName: "region", Required: true, ParamType: "string", Usage: "region id"},
    {ParamName: config.PROJECT, Required: false, ParamType: "string", Usage: "project id"},
}

func isTokenExpired(s string) bool {
	if 0 != len(s) {
		t, err := time.Parse(time.RFC3339, s)
		if err == nil && t.After(time.Now()) {
			return false
		}
	}

	return true
}

func loginHelp(operation string) {
	config.ShowCliInfo()
	fmt.Println(config.OPERATION)
	fmt.Println(config.SpaceStr + operation)
	fmt.Println()

	fmt.Println(config.DESCRIPTION)
	fmt.Println(config.SpaceStr + "Use for user login.")
	fmt.Println()

	fmt.Println(config.PARAMS)
	param := loginParam
	for index :=0; index < len(param); index ++ {
		fmt.Println(config.SpaceStr + getParamHelpInfo(param[index]))
	}
}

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

func buildLoginKeyMap(paramMap map[string]string) {

	paramMap["username"] = "auth.identity.password.user.name"
	paramMap["password"] = "auth.identity.password.user.password"
	paramMap["domain"] = "auth.identity.password.user.domain.name"
	paramMap[SCOPE_DOMAIN] = "auth.scope.domain.name"
	paramMap["region"] = "region"
	paramMap[config.PROJECT] = "auth.scope.project.id"
}

func isDomainToken(isProject bool, key string, paramMap map[string]string) bool {

	return !isProject && "domain" == key && !config.IsKeyEmpty(paramMap, SCOPE_DOMAIN)
}

func checkLoginParam(key string, paramMap map[string]string) error {
	if 0 == len(key) {
		return fmt.Errorf("param error")
	}

	param := loginParam
	isValidKey := false
	for index := 0; index < len(param); index++ {
		if key == param[index].ParamName {
			isValidKey = true
			break
		}
	}

	if !isValidKey {
		return fmt.Errorf(key + " is invalid param")
	}

	if config.IsKeyEmpty(paramMap, key) {
		return fmt.Errorf(key + " must input")
	}

	return nil
}

func replaceParam(input []string, paramSlice []string) ([]string, error){
	paramMap := make(map[string]string)
	inputSlice := input[2:]


	buildLoginKeyMap(paramMap)
	isProject := isContainProject(input)
	for index := 0; index < len(inputSlice); index++ {
		key, value := getParamDetail(inputSlice[index])
		if config.PROFILE == key {
			paramSlice = append(paramSlice, inputSlice[index])
			continue
		}
		err := checkLoginParam(key, paramMap)
		if nil != err {
			return nil, err
		}

		paramSlice = append(paramSlice, getParamByFormat(paramMap[key],value))
		if isDomainToken(isProject, key, paramMap) {
			paramSlice = append(paramSlice, getParamByFormat(paramMap[SCOPE_DOMAIN],value))
		}
	}

	return paramSlice, nil
}

func buildLoginParam(input []string) []string {
	var paramSlice []string
	var err error
	equation := "="

	paramSlice = append(paramSlice, input[0])
	paramSlice = append(paramSlice, "iam")
	paramSlice = append(paramSlice, "CreateUserToken")
	str := config.ParamPrefix + "auth.identity.methods" + equation + "password"
	paramSlice = append(paramSlice, str)
	paramSlice, err = replaceParam(input, paramSlice)
	if nil != err {
		fmt.Println(err)
		return nil
	}

	return paramSlice
}

func makeLoginRequest(ctx *Context) (*http.Request, string, error) {

	/* construct api request */
	cliRequest, err := ctx.constructCLIRequest()
	if nil != err {
		fmt.Println(err)
		return nil, "",  err
	}

	body, err := formatRequestData(cliRequest.Body)
	if nil != err {
		return nil, "", err
	}

	url := constructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, cliRequest.Query)
	request, err := http.NewRequest(strings.ToUpper(cliRequest.Method), url, body)
	if nil != err {
		return nil, "", err
	}

	request.Header.Add("User-Agent", fmt.Sprintf("HCloud/1.0 ( %s, %s )", runtime.GOOS, runtime.GOARCH))
	if 0 == len(cliRequest.ContentType) {
		request.Header.Add("content-type", "application/json")
	} else {
		request.Header.Add("content-type", cliRequest.ContentType)
	}
	buildHeader(cliRequest.Headers, func(headerParam string) {
		itemKey, itemValue := getParamDetail(headerParam)
		request.Header.Add(itemKey, itemValue)
	})

	return request, url, nil
}

func getLoginTemplate(commandStr []string) (command Command, err error) {
	/* construct command */
	command.service = commandStr[1]
	command.operation = commandStr[2]
	command.defFile = getDefFileName(command.service, command.operation)
	if command.definition, err = getProductTemplate(command.defFile); nil != err {
		return
	}

	/* get params lib from template */
	ParamsLib = getParamsLib(command.definition)

	return
}

func processLogin(commandStr []string, ctx *Context) (*http.Response, error) {

	command, err := getLoginTemplate(commandStr)
	if nil != err {
		return nil, err
	}

	ctx.command = &command
	err = ctx.transformInputParams(commandStr[3:])
	if nil != err {
		ctx.command.help()
		return nil, err
	}

	configuration, err := config.LoadConfiguration()
	if nil != err {
		return nil, err
	}

	profile, err := config.GetProfile(configuration.CurrentProfile)
	if nil != err {
		return nil, err
	}
	ctx.profile = &profile

    request, url, err := makeLoginRequest(ctx)
    if nil != err {
    	return nil, err
	}

	/* invoke restful api */
	response, err := sendRequest(url, request)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func login(singleCmd []string) {
	if IsHelp(singleCmd) || 3 > len(singleCmd) {
		loginHelp(singleCmd[1])
		return
	}

	paramSlice := buildLoginParam(singleCmd)
	if nil == paramSlice {
		return
	}

	var ctx = &Context{}
	response, err := processLogin(paramSlice, ctx)
	if nil != err {
		fmt.Println(err)
		return
	}

	if isSuccess(response.StatusCode) {
		ctx.command.commandType = SYSTEM
		iamSaveToken(response, ctx)
		return
	} else {
		fmt.Println("login failed")
		fmt.Println(response)
		return
	}
}
