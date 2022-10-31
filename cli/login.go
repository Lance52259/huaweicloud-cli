// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io/ioutil"
	"math"
	"net/http"
	"strconv"
	"strings"
)

const (
	xSubjectToken            = "X-Subject-Token"
	identityMethods          = "auth.identity.methods"
	passwordMethod           = "password"
	domainIdScope            = "auth.scope.domain.id"
	domainNameScope          = "auth.scope.domain.name"
	projectIdScope           = "auth.scope.project.id"
	projectNameScope         = "auth.scope.project.name"
	identityTokenId          = "auth.identity.token.id"
	identityUserName         = "auth.identity.password.user.name"
	identityPassword         = "auth.identity.password.user.password"
	identityDomainName       = "auth.identity.password.user.domain.name"
	identityAgencyDomainId   = "auth.identity.assume_role.domain_id"
	identityAgencyDomainName = "auth.identity.assume_role.domain_name"
	identityAgencyName       = "auth.identity.assume_role.agency_name"
)

func buildAgTokenMap(paramMap map[string]string) {
	paramMap[config.AgDomainId] = identityAgencyDomainId
	paramMap[config.AgDomainName] = identityAgencyDomainName
	paramMap[config.AgName] = identityAgencyName
	paramMap[config.SystemProjectId] = projectIdScope
	paramMap[config.Region] = projectNameScope
}

func buildAccountTokenMap(paramMap map[string]string) {
	paramMap[config.UserName] = identityUserName
	paramMap[config.Password] = identityPassword
	paramMap[config.Domain] = identityDomainName
	paramMap[config.SystemProjectId] = projectIdScope
	paramMap[config.Region] = projectNameScope
}

func buildExchangeTokenMap(paramMap map[string]string) {
	paramMap[config.XAuthToken] = identityTokenId
	paramMap[config.Region] = projectNameScope
	paramMap[config.SystemProjectId] = projectIdScope
}

func buildAuthScopeParam(params meta.InputParams, hasProjectIdParam bool, paramMap map[string]string, profile *config.Profile) error {
	if hasProjectIdParam && profile.ProjectId != util.NullString {
		params[paramMap[config.SystemProjectId]] = &meta.InputParamValue{Value: profile.ProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return nil
	}
	if profile.Region != util.NullString {
		params[paramMap[config.Region]] = &meta.InputParamValue{Value: profile.Region, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return nil
	}
	return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli))
}

func replaceObtainTokenParam(certParam meta.InputParams, hasProjectIdParam bool, profile *config.Profile) (meta.InputParams, error) {
	paramMap := make(map[string]string)
	params := meta.InputParams{identityMethods: &meta.InputParamValue{Value: passwordMethod, IsCustom: false, IsEncrypt: false, HasParsed: true}}

	buildAccountTokenMap(paramMap)
	for paramName, paramValue := range certParam {
		if standardParamKey := model.IsContainReservedParam(paramName, config.AccountAuthentication); standardParamKey != util.NullString {
			// 有cli-xx时取cli-xx的值，没有的话取xx的值
			params[paramMap[standardParamKey]] = paramValue
		}
	}
	// 如果是使用委托模式，或者是全局服务，可省略scope字段，IAM默认获取domain级别的Token
	if profile.AuthMode == meta.Agency || config.IsGlobalService {
		return params, nil
	}
	err := buildAuthScopeParam(params, hasProjectIdParam, paramMap, profile)
	return params, err
}

func replaceExchangeTokenParam(hasProjectIdParam, forAgency bool, profile *config.Profile) (meta.InputParams, error) {
	params := meta.InputParams{identityMethods: &meta.InputParamValue{Value: "token", IsCustom: false, IsEncrypt: false, HasParsed: true}}
	// 添加token信息
	tempToken, err := profile.GetEncryptToken()
	if err != nil {
		return params, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthTokenWithCli, err.Error()))
	}

	if tempToken == nil {
		return params, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthTokenWithCli))
	}

	paramMap := make(map[string]string)
	buildExchangeTokenMap(paramMap)
	params[paramMap[config.XAuthToken]] = &meta.InputParamValue{Value: string(tempToken), IsCustom: false, IsEncrypt: true, HasParsed: true}
	if forAgency || config.IsGlobalService {
		return params, nil
	}
	err = buildAuthScopeParam(params, hasProjectIdParam, paramMap, profile)
	return params, err
}

func prepareObtainAccountTokenParam(getTokenCtx *model.Context, certParam meta.InputParams, hasProjectIdParam bool) error {
	bodyParams, err := replaceObtainTokenParam(certParam, hasProjectIdParam, getTokenCtx.Command.Profile)
	if err != nil {
		return util.UseTagError(err)
	}
	getTokenCtx.BodyParams = bodyParams
	return buildIamCommand(getTokenCtx, getAccountTokenApi)
}

func buildExchangeTokenCtx(changeTokenCtx *model.Context, hasProjectIdParam, forAgency bool) error {
	bodyParam, err := replaceExchangeTokenParam(hasProjectIdParam, forAgency, changeTokenCtx.Command.Profile)
	if err != nil {
		return util.UseTagError(err)
	}
	changeTokenCtx.BodyParams = bodyParam
	return buildIamCommand(changeTokenCtx, exchangeTokenApi)
}

func completeIamCommand(iamCommand *model.Command, apiName string) {
	iamCommand.Service = model.IamServer
	iamCommand.Operation = apiName
	iamCommand.IsAutoComplete = util.InteractiveMode
	iamCommand.Definition = &meta.ApiDefinition{Request: meta.CLIRequest{
		Scheme: model.TagHttps, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8"}}
}

// 构建访问iam服务时使用的command对象
func buildIamCommand(iamCtx *model.Context, apiName string) error {
	completeIamCommand(iamCtx.Command, apiName)
	if model.IamApiHost == util.NullString {
		model.IamApiHost = buildIamServiceHost(iamCtx.Command, iamCtx.Command.Profile.Region)
	}
	iamCtx.Command.Definition.Request.Host = model.IamApiHost
	if err := buildIamApiCommand(iamCtx.Command, apiName); err != nil {
		return err
	}
	if len(iamCtx.BodyParams) > 0 {
		iamCtx.Command.Definition.Request.Body = getAuthBody(iamCtx.BodyParams)
	}
	return nil
}

// 构建调用IAM服务的API所需的请求模板
func buildIamApiCommand(iamCommand *model.Command, apiName string) error {
	switch apiName {
	case getAccountTokenApi, exchangeTokenApi, getAgTokenApi:
		iamCommand.Definition.Request.Path = "/v3/auth/tokens"
		iamCommand.Definition.Request.Method = util.PostMethod
		return nil
	case getDomainIdApi:
		iamCommand.Definition.Request.Path = "/v3/auth/domains"
		iamCommand.Definition.Request.Method = util.GetMethod
		return nil
	case createProjectIdApi:
		iamCommand.Definition.Request.Path = "/v3/projects"
		iamCommand.Definition.Request.Method = util.PostMethod
		return nil
	case listRegionsApi:
		iamCommand.Definition.Request.Path = "/v3/regions"
		iamCommand.Definition.Request.Method = util.GetMethod
		return nil
	case getProjectIdApi:
		iamCommand.Definition.Request.Path = "/v3/projects"
		iamCommand.Definition.Request.Method = util.GetMethod
		iamCommand.Definition.Params = []meta.InnerParam{
			{ParamName: "name", ParamType: string(model.StringType), Position: string(model.Query), Required: false, SpecType: meta.CommonFormat, Explode: false},
			{ParamName: "parent_id", ParamType: string(model.StringType), Position: string(model.Query), Required: false, SpecType: meta.CommonFormat, Explode: false},
			{ParamName: "per_page", ParamType: string(model.IntegerType), Position: string(model.Query), Required: false, Minimum: 1, Maximum: 5000, SpecType: meta.CommonFormat, Explode: false},
			{ParamName: "page", ParamType: string(model.IntegerType), Position: string(model.Query), Required: false, Minimum: 1, Maximum: math.MaxInt64, SpecType: meta.CommonFormat, Explode: false},
		}
		return nil
	default:
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, apiName))
	}
}

func obtainTokenFromRsp(response *http.Response) (string, error) {
	if response == nil {
		return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "response is null."))
	}
	util.RecordRequestId(response, true)
	if util.IsSuccess(response.StatusCode) && len(response.Header[xSubjectToken]) > 0 {
		if response.Header[xSubjectToken][0] != util.NullString {
			return response.Header[xSubjectToken][0], nil
		}
		return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "there is no token in the response header."))
	}
	util.CLIDebug(fmt.Sprintf("API response status code is %v.", response.StatusCode))
	if response.Body == nil {
		return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "API response status code is "+strconv.Itoa(response.StatusCode)))
	}
	bodyByte, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	defer response.Body.Close()
	return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, string(bodyByte)))
}

// 构造获取Token时的request
func buildObtainTokenReq(ctx *model.Context, regionValue *meta.InputParamValue) (*http.Request, error) {
	var request *http.Request
	// 构建api请求
	if ctx == nil || ctx.Command == nil || ctx.Command.Definition == nil {
		return request, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "failed to obtain API details"))
	}
	cliRequest := model.GetCliRequestFromCtx(ctx)

	err := buildPath(ctx, &cliRequest, regionValue)
	if err != nil {
		return request, util.UseTagError(err)
	}
	bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
	if err != nil {
		return request, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	body, err := formatRequestData(bodyStr)
	if err != nil {
		return request, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}

	url := model.ConstructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, cliRequest.Query)
	debugUrl := model.ConstructUrl(cliRequest.Scheme, ctx.DebugRequest.Host, ctx.DebugRequest.Path, ctx.DebugRequest.Query)
	request, err = http.NewRequest(cliRequest.Method, url, body)
	if err != nil {
		return request, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	util.CLIDebug("RequestUrl: " + debugUrl)
	return request, nil
}

func processObtainAccountToken(ctx *model.Context, regionValue *meta.InputParamValue) (string, error) {
	request, err := buildObtainTokenReq(ctx, regionValue)
	if err != nil {
		return util.NullString, err
	}
	response, err := model.SendRequest(request, 1)
	if err != nil {
		return util.NullString, util.OpenApiTagError(err)
	}
	return obtainTokenFromRsp(response)
}

func getBodyMap(strArr []string, value string, outParamMap map[string]interface{}) {
	if len(strArr) == 1 {
		if strArr[0] == "methods" {
			tmpValue := make([]interface{}, 1)
			outParamMap[strArr[0]] = tmpValue
			tmpValue[0] = value
		} else {
			outParamMap[strArr[0]] = value
		}
	} else {
		currentKey := strArr[0]
		paramMap := outParamMap
		if tmpMap, ok := outParamMap[currentKey].(map[string]interface{}); ok {
			paramMap = tmpMap
			getBodyMap(strArr[1:], value, paramMap)
		} else {
			tmpKeyMap := make(map[string]interface{})
			paramMap[currentKey] = tmpKeyMap
			getBodyMap(strArr[1:], value, tmpKeyMap)
			return
		}
	}
}

func getAuthBody(params meta.InputParams) map[string]interface{} {
	outParamMap := make(map[string]interface{})
	for paramKey, paramValue := range params {
		strArr := strings.Split(paramKey, util.Separator)
		getBodyMap(strArr, paramValue.Value, outParamMap)
	}
	return outParamMap
}

func obtainAccountToken(ctx *model.Context, profile *config.Profile, regionValue *meta.InputParamValue) error {
	getTokenCtx := model.InitializeMiddleContext(ctx.Command.Conf, profile)
	if err := prepareObtainAccountTokenParam(getTokenCtx, ctx.AuthParams, ctx.Command.HasProjectIdParam); err != nil {
		return err
	}
	token, err := processObtainAccountToken(getTokenCtx, regionValue)
	if err != nil {
		return err
	}
	if err = profile.SetEncryptToken(config.XAuthTokenWithCli, []byte(token)); err != nil {
		return err
	}
	util.ClearStringMemory(token)
	util.CLIDebug("Token obtained.")
	return nil
}

// 用原有token换取调用接口的token
func exchangeCurrentToken(context *model.Context, forAgency bool, profile *config.Profile, regionValue *meta.InputParamValue) error {
	if profile.AuthMode != meta.XAuthToken || len(profile.XAuthToken) == 0 {
		return nil
	}
	exchangeTokenCtx := model.InitializeMiddleContext(context.Command.Conf, profile)
	if err := buildExchangeTokenCtx(exchangeTokenCtx, context.Command.HasProjectIdParam, forAgency); err != nil {
		return err
	}
	token, err := processObtainAccountToken(exchangeTokenCtx, regionValue)
	if err != nil {
		return err
	}
	if err = profile.SetEncryptToken(config.XAuthToken, []byte(token)); err != nil {
		return util.CliTagError(err)
	}
	util.ClearStringMemory(token)
	util.CLIDebug("Token exchanged.")
	return nil
}

// 当传入AK/SK进行，构建mode为AKSK的profile
func buildProfileByAKSK(cliContext *model.Context) error {
	if err := checkModeByAuthParams(cliContext.Options, meta.AkSk); err != nil {
		return err
	}
	return buildTempAKSKProfile(cliContext, cliContext.Command.Profile)
}

// 根据Auth参数校验cli-mode的取值
func checkModeByAuthParams(params meta.InputParams, targetMode meta.AuthMode) error {
	modeKey, modeValue := config.GetReservedParamValue(params, config.Mode)
	if modeKey != util.NullString && modeValue.Value != string(targetMode) {
		return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(targetMode), modeKey, string(targetMode)))
	}
	return nil
}

// 根据命令中的AK/SK构造临时profile
func buildTempAKSKProfile(cliContext *model.Context, tempProfile *config.Profile) error {
	err := config.AllParamForAkSkExist(cliContext.AuthParams)
	if err != nil {
		return util.UseTagError(err)
	}
	tempProfile.AuthMode = meta.AkSk
	err = config.SetConfigKeyAndNonce(tempProfile)
	if err != nil {
		return util.CliTagError(err)
	}
	return config.SetAKSKAuthParam(cliContext.AuthParams, tempProfile)
}

// 根据命令中的用户名密码预构造临时profile
func buildTempTokenProfile(cliContext *model.Context, tempProfile *config.Profile) error {
	err := allParamForAccountExist(cliContext.AuthParams)
	if err != nil {
		return util.UseTagError(err)
	}
	tempProfile.AuthMode = meta.XAuthToken
	if err := config.SetConfigKeyAndNonce(tempProfile); err != nil {
		return util.CliTagError(err)
	}
	return nil
}

// 当传入用户名时,构建mode为Token的profile
func buildProfileByAccount(cliContext *model.Context, regionValue *meta.InputParamValue) error {
	if err := buildTempTokenProfile(cliContext, cliContext.Command.Profile); err != nil {
		return err
	}
	if err := obtainAccountToken(cliContext, cliContext.Command.Profile, regionValue); err != nil {
		util.DebugAndLog("Failed to get token. Cause: " + err.Error())
		// 移动云首次上线，暂无文档链接
		if util.IsECloudEnvironment() {
			return err
		}
		return util.ResetErrorMessage(err, util.GetMessageWithTwoParam(util.MSG_USER_PASSWORD_ACCESS_FAILED_ERROR, err.Error(), util.GetSupportUrl(util.AuthSupport)))
	}
	return nil
}

// 根据命令中的入参token创建临时profile
func buildTempInputTokenProfile(cliContext *model.Context, tempProfile *config.Profile) error {
	tokenKey, tokenValue := config.GetReservedParamValue(cliContext.AuthParams, config.XAuthToken)
	if err := config.SetConfigKeyAndNonce(tempProfile); err != nil {
		return util.CliTagError(err)
	}

	if err := tempProfile.SetEncryptToken(tokenKey, []byte(tokenValue.Value)); err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	tempProfile.AuthMode = meta.XAuthToken
	return nil
}

// 当传入X-Auth-Token时，构建mode为Token的profile
func buildProfileByToken(cliContext *model.Context, regionValue *meta.InputParamValue) error {
	if err := checkModeByAuthParams(cliContext.Options, meta.XAuthToken); err != nil {
		return err
	}
	if err := buildTempInputTokenProfile(cliContext, cliContext.Command.Profile); err != nil {
		return err
	}
	if err := exchangeCurrentToken(cliContext, false, cliContext.Command.Profile, regionValue); err != nil {
		logWhenExchangeTokenFailed(err)
	}
	return nil
}

// 通过region获取目标host,并设置在command.definition.Request.Host中
func buildIamServiceHost(command *model.Command, regionValue string) string {
	if util.IsG42Environment() || util.IsECloudEnvironment() || util.IsBetaEnvironment() {
		util.CLIDebug("The default endpoint will be used.")
		return defaultIamHost
	}
	// 获取endpoints时可能会因上报删除其profile值，故在此之前备份并恢复
	tempProfile := command.Profile
	endpointList, err := getServiceEndpoints(command)
	command.Profile = tempProfile
	if err != nil {
		util.CliLogError(err)
		util.CLIDebug("Failed to obtain endpoints for IAM service, the default endpoint will be used.")
		return defaultIamHost
	}
	return getIamHostByRegion(regionValue, endpointList)
}

// 根据region从endpoint列表中匹配获取服务的host
func getIamHostByRegion(region string, endpointList *meta.EndpointList) string {
	if endpointList == nil || len(endpointList.GroupList) == 0 {
		util.DebugAndLog("No endpoints available for IAM service, the default endpoint will be used.")
		return defaultIamHost
	}
	for _, endpoint := range endpointList.GroupList {
		if region == endpoint.Region {
			return endpoint.Endpoint
		}
	}
	util.DebugAndLog("No endpoints available on " + region + ", the default endpoint will be used.")
	return defaultIamHost
}

// 切换token失败时,打印warning,debug信息,记录日志
func logWhenExchangeTokenFailed(err error) {
	util.CliLogWarning("Failed to exchange token. Cause: " + err.Error())
	util.CLIDebug("Failed to exchange token. Cause: " + err.Error())
	util.Warnln(util.GetMessage(util.MSG_EXCHANGE_CURRENT_TOKEN_FAILED_TIP))
}

func buildTempProfileByParams(ctx *model.Context, regionValue *meta.InputParamValue) error {
	if config.AnyTargetParamExist(config.AgAuthentication, ctx.AuthParams) {
		return buildProfileByAg(ctx, regionValue)
	} else if config.AnyTargetParamExist(config.AkSkAuthentication, ctx.AuthParams) {
		return buildProfileByAKSK(ctx)
	} else if config.AnyTargetParamExist(config.AccountAuthentication, ctx.AuthParams) {
		return buildProfileByAccount(ctx, regionValue)
	} else if config.AnyTargetParamExist(config.TokenAuthentication, ctx.AuthParams) {
		return buildProfileByToken(ctx, regionValue)
	} else {
		return setProfileFromConfig(ctx, regionValue)
	}
}

// 校验入参是否缺少获取权限信息相关的参数
func allParamForAccountExist(certParams meta.InputParams) error {
	uKey, _ := config.GetReservedParamValue(certParams, config.UserName)
	pKey, _ := config.GetReservedParamValue(certParams, config.Password)
	dKey, _ := config.GetReservedParamValue(certParams, config.Domain)
	if uKey == util.NullString || pKey == util.NullString || dKey == util.NullString {
		if uKey == util.NullString {
			uKey = config.UserNameWithCli
		}
		if pKey == util.NullString {
			pKey = config.PasswordWithCli
		}
		if dKey == util.NullString {
			dKey = config.DomainWithCli
		}
		return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, uKey+util.Comma+pKey+util.Comma+dKey))
	}
	return nil
}

func setProfileFromConfig(cliCtx *model.Context, regionValue *meta.InputParamValue) error {
	// 根据命令行输入的--profile字段的值加载profile信息
	err := cliCtx.Command.SetCustomProfile(cliCtx.Options)
	if err != nil {
		agProfile, agErr := buildEcsAgProfile()
		if agErr != nil {
			return err
		}
		cliCtx.Command.Conf.CustomProfile = agProfile
	}
	// 对原customProfile进行值拷贝，避免构造过程中修改原CustomProfile的内容
	tempProfile := *(cliCtx.Command.Conf.CustomProfile)
	modeKey, modeValue := config.GetReservedParamValue(cliCtx.Options, config.Mode)
	if err = tempProfile.SetAuthMode(modeKey, modeValue.Value); err != nil {
		return err
	}
	if cliCtx.Command.Profile.Region != util.NullString {
		tempProfile.Region = cliCtx.Command.Profile.Region
	}
	if cliCtx.Command.Profile.ProjectId != util.NullString {
		tempProfile.ProjectId = cliCtx.Command.Profile.ProjectId
	}
	if cliCtx.Command.Profile.DomainId != util.NullString {
		tempProfile.DomainId = cliCtx.Command.Profile.DomainId
	}
	cliCtx.Command.Profile = &tempProfile
	if cliCtx.Command.Profile.AuthMode == meta.EcsAgency {
		if err = getEcsAgTempAKSK(cliCtx.Command.Profile); err != nil {
			return err
		}
	}
	if err = exchangeCurrentToken(cliCtx, false, cliCtx.Command.Profile, regionValue); err != nil {
		logWhenExchangeTokenFailed(err)
	}
	if cliCtx.Command.Profile.AuthMode == meta.Agency {
		if err = changeAgProfileToTokenProfile(cliCtx, regionValue); err != nil {
			return err
		}
	}
	if err = cliCtx.Command.Profile.IsValid(); err != nil {
		return util.UseTagError(err)
	}
	return nil
}

// 设置profile信息
func setProfile(ctx *model.Context, regionValue *meta.InputParamValue) error {
	var err error
	ctx.Command.Profile = &config.Profile{Region: regionValue.Value}
	if ctx.Command.HasProjectIdParam {
		projectIdKey, projectIdValue, err := getInputProjectId(ctx)
		if err != nil {
			return err
		}
		if err = ctx.Command.Profile.SetProjectId(projectIdKey, projectIdValue); err != nil {
			return util.UseTagError(err)
		}
	}
	if ctx.Command.HasDomainIdParam || config.IsGlobalService {
		domainIdKey, domainIdValue := config.GetReservedParamValue(ctx.AuthParams, config.DomainId)
		if domainIdKey != util.NullString {
			ctx.DomainIdParam = domainIdValue
			if err = ctx.Command.Profile.SetDomainId(domainIdKey, domainIdValue.Value); err != nil {
				return util.UseTagError(err)
			}
		}
	}
	if err = buildTempProfileByParams(ctx, regionValue); err != nil {
		return err
	}
	if ctx.Command.Profile.ProjectId == util.NullString && ctx.Command.HasProjectIdParam && ctx.Command.Profile.AuthMode == meta.AkSk {
		setProjectIdByRemote(ctx, regionValue)
	}
	return nil
}
