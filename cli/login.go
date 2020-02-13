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
	paramInfo = config.ParamPrefix + "project" + "\n" + fourSpace + "optional" + fourSpace + "string" + fourSpace + "project id"
	params = append(params, paramInfo)

	fmt.Println(config.PARAMS)
	for i := 0; i < len(params); i++ {
		fmt.Println(config.SpaceStr + params[i])
	}
}

func isContainProject(command []string) bool {
    var inputSlice []string

    inputSlice = command[3:]
    for index := 0; index < len(inputSlice); index++ {
    	if strings.Contains(inputSlice[index], "--project-id=") {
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
	paramMap["project-id"] = "auth.scope.project.id"
}

func isDomainToken(isProject bool, key string, paramMap map[string]string) bool {

	return !isProject && "domain" == key  && config.IsKeyEmpty(paramMap, SCOPE_DOMAIN)
}

func dealLoginInput(command []string) []string {
	var inputSlice []string
	var paramSlice []string
	paramMap := make(map[string]string)
	equation := "="

	paramSlice = append(paramSlice, command[0])
	paramSlice = append(paramSlice, "iam")
	paramSlice = append(paramSlice, "CreateUserToken")
	str := config.ParamPrefix + "auth.identity.methods" + equation + "password"
	paramSlice = append(paramSlice, str)
	str = config.ParamPrefix + "Content-Type" + equation + "application/json"
	paramSlice = append(paramSlice, str)

	inputSlice = command[2:]
	buildLoginKeyMap(paramMap)
	isProject := isContainProject(command)
	for index := 0; index < len(inputSlice); index++ {
		key, value := getParamDetail(inputSlice[index])
		if config.IsKeyEmpty(paramMap, key) {
			fmt.Println(key + "must input")
			return nil
		}
		paramSlice = append(paramSlice, buildLoginParamSlice(paramMap[key],value))
		if isDomainToken(isProject, key, paramMap) {
			paramSlice = append(paramSlice, buildLoginParamSlice(paramMap[SCOPE_DOMAIN],value))
		}
	}

	return paramSlice
}

func makeLoginRequest(command *Command) (*http.Request, string, error) {
	/* construct api request */
	apiRequest, err := constructAPIRequest(command)
	if nil != err {
		fmt.Println(err)
		return nil, "",  err
	}

	body, err := formatRequestData(apiRequest.Body)
	if nil != err {
		return nil, "", err
	}

	url := constructUrl(apiRequest.Scheme, apiRequest.Host, apiRequest.Path, apiRequest.Query)
	request, err := http.NewRequest(strings.ToUpper(apiRequest.Method), url, body)
	if nil != err {
		return nil, "", err
	}

	request.Header.Add("User-Agent", fmt.Sprintf("HCloud/1.0 ( %s, %s )", runtime.GOOS, runtime.GOARCH))
	if 0 == len(apiRequest.ContentType) {
		request.Header.Add("content-type", "application/json")
	} else {
		request.Header.Add("content-type", apiRequest.ContentType)
	}
	buildHeader(apiRequest.Headers, func(headerParam string) {
		itemKey, itemValue := getParamDetail(headerParam)
		request.Header.Add(itemKey, itemValue)
	})

	return request, url, nil
}

func getLoginParam(commandStr []string, command *Command) (err error) {
	/* construct command */
	command.service = commandStr[1]
	command.operation = commandStr[2]
	command.paramSlice = commandStr[3:]
	command.defFile = getDefFileName(command.service, command.operation)
	if command.definition, err = getProductTemplate(command.defFile); nil != err {
		return err
	}

	/* get params lib from template */
	ParamsLib = getParamsLib(command.definition)

	/* parse params and options if has params  */
	err = getInnerParamsAndOptions(command)
	if nil != err {
		fmt.Print(err)
		return err
	}

	return nil
}

func dealLoginCommand(commandStr []string, command *Command) (response *http.Response, err error) {
    var configuration config.Configuration
    var profile config.Profile
    var request *http.Request
    var url string

	if err = getLoginParam(commandStr, command); nil != err {
		return
	}

	if configuration, err = config.LoadConfiguration(); nil != err {
		return
	}

	if profile, err = config.GetProfile(configuration.CurrentProfile); nil != err {
		return
	}
	command.profile = &profile

    request, url, err = makeLoginRequest(command)
    if nil != err {
    	return
	}

	/* invoke restful api */
	if response, err = sendRequest(url, request); err != nil {
		return
	}

	return response, nil
}

func login(command []string) {
	if IsHelp(command) {
		loginHelp(command[1])
		return
	}

	paramSlice := dealLoginInput(command)
	if nil == paramSlice {
		return
	}

	var cli Command
	response, err := dealLoginCommand(paramSlice, &cli)
	if nil != err {
		fmt.Println(err)
		return
	}

	cli.commandType = SYSTEM
	if isSuccess(response.StatusCode) {
		iamSaveToken(response, &cli)
	}

	return
}
