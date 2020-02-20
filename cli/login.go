package cli

import (
	"../config"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"
)

const (
	SCOPE_DOMAIN = "scope_domain"
)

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

	var params []string
	fourSpace := config.SpaceStr + config.SpaceStr
	paramInfo := config.ParamPrefix + "username" + "\n" + fourSpace + "required" + fourSpace + "string" + fourSpace + "user name"
	params = append(params, paramInfo)
	paramInfo = config.ParamPrefix + "password" + "\n" + fourSpace + "required" + fourSpace + "string" + fourSpace + "user password"
	params = append(params, paramInfo)
	paramInfo = config.ParamPrefix + "domain" + "\n" + fourSpace + "required" + fourSpace + "string" + fourSpace + "domain id"
	params = append(params, paramInfo)
	paramInfo = config.ParamPrefix + "region" + "\n" + fourSpace + "required" + fourSpace + "string" + fourSpace + "region id"
	params = append(params, paramInfo)
	paramInfo = config.ParamPrefix + config.PROJECT + "\n" + fourSpace + "optional" + fourSpace + "string" + fourSpace + "project id"
	params = append(params, paramInfo)

	fmt.Println(config.PARAMS)
	for i := 0; i < len(params); i++ {
		fmt.Println(config.SpaceStr + params[i])
	}
}

func isContainProject(command []string) bool {
    inputSlice := command[3:]

    for index := 0; index < len(inputSlice); index++ {
    	project := config.ParamPrefix + config.PROJECT + "="
    	if strings.Contains(inputSlice[index], project) {
    		return true
		}
	}

	return false
}

func buildLoginParamSlice(key string, value string) string {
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

	return !isProject && "domain" == key  && config.IsKeyEmpty(paramMap, SCOPE_DOMAIN)
}

func checkLoginParam(key string, paramMap map[string]string) error {
	if 0 == len(key) {
		return fmt.Errorf("param error")
	}

	loginParam := []string {"username", "password", "domain", "region", config.PROJECT}
	isValidKey := false
	for index := 0; index < len(loginParam); index++ {
		if key == loginParam[index] {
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

func dealLoginInput(command []string) []string {
	var paramSlice []string
	paramMap := make(map[string]string)
	equation := "="

	paramSlice = append(paramSlice, command[0])
	paramSlice = append(paramSlice, "iam")
	paramSlice = append(paramSlice, "CreateUserToken")
	str := config.ParamPrefix + "auth.identity.methods" + equation + "password"
	paramSlice = append(paramSlice, str)
	//str = config.ParamPrefix + "Content-Type" + equation + "application/json"
	//paramSlice = append(paramSlice, str)
	inputSlice := command[2:]
	buildLoginKeyMap(paramMap)
	isProject := isContainProject(command)
	for index := 0; index < len(inputSlice); index++ {
		key, value := getParamDetail(inputSlice[index])
        err := checkLoginParam(key, paramMap)
        if nil != err {
        	fmt.Println(err)
        	return nil
		}

		paramSlice = append(paramSlice, buildLoginParamSlice(paramMap[key],value))
		if isDomainToken(isProject, key, paramMap) {
			paramSlice = append(paramSlice, buildLoginParamSlice(paramMap[SCOPE_DOMAIN],value))
		}
	}

	return paramSlice
}

func makeLoginRequest(ctx *Context) (*http.Request, string, error) {

	/* construct api request */
	cliRequest, err := constructCLIRequest(ctx)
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

func getLoginParam(commandStr []string) (command Command, err error) {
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

func dealLoginCommand(commandStr []string, ctx *Context) (response *http.Response, err error) {
    var configuration config.Configuration
    var profile config.Profile
    var request *http.Request
    var url string
	var command Command

	if command, err = getLoginParam(commandStr); nil != err {
		return
	}

	ctx.command = &command
	err = ctx.transformInputParams(commandStr[3:])
	if nil != err {
		ctx.command.help()
		return
	}

	if configuration, err = config.LoadConfiguration(); nil != err {
		return
	}

	if profile, err = config.GetProfile(configuration.CurrentProfile); nil != err {
		return
	}
	ctx.profile = &profile

    request, url, err = makeLoginRequest(ctx)
    if nil != err {
    	return
	}

	/* invoke restful api */
	if response, err = sendRequest(url, request); err != nil {
		return
	}

	return response, nil
}

func login(loginParams []string) {
	if IsHelp(loginParams) || 3 > len(loginParams) {
		loginHelp(loginParams[1])
		return
	}

	paramSlice := dealLoginInput(loginParams)
	if nil == paramSlice {
		return
	}

	var ctx = &Context{}
	response, err := dealLoginCommand(paramSlice, ctx)
	if nil != err {
		fmt.Println(err)
		return
	}

	ctx.command.commandType = SYSTEM
	if isSuccess(response.StatusCode) {
		iamSaveToken(response, ctx)
	}
}
