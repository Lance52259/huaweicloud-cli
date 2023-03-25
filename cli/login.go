// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"errors"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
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
		params[paramMap[config.SystemProjectId]] = &meta.InputParam{Value: profile.ProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return nil
	}
	if profile.Region != util.NullString {
		params[paramMap[config.Region]] = &meta.InputParam{Value: profile.Region, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return nil
	}
	return errors.New(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli))
}

func replaceObtainTokenParam(certParam meta.InputParams, hasProjectIdParam bool, profile *config.Profile) (meta.InputParams, error) {
	paramMap := make(map[string]string)
	params := meta.InputParams{identityMethods: &meta.InputParam{Value: passwordMethod, IsCustom: false, IsEncrypt: false, HasParsed: true}}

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
	params := meta.InputParams{identityMethods: &meta.InputParam{Value: "token", IsCustom: false, IsEncrypt: false, HasParsed: true}}
	// 添加token信息
	tempToken, err := profile.GetEncryptToken()
	if err != nil {
		return params, errors.New(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthTokenWithCli, err.Error()))
	}

	if tempToken == nil {
		return params, errors.New(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthTokenWithCli))
	}

	paramMap := make(map[string]string)
	buildExchangeTokenMap(paramMap)
	params[paramMap[config.XAuthToken]] = &meta.InputParam{Value: string(tempToken), IsCustom: false, IsEncrypt: true, HasParsed: true}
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
	if len(iamCtx.Command.Definition.Request.HostList) == 0 {
		iamCtx.Command.Definition.Request.HostList = buildIamServiceHost(iamCtx.Command, iamCtx.Command.Profile.Region)
	}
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

// 构造获取Token时的request并发送请求获取token
func obtainTokenFromRemote(ctx *model.Context, regionValue *meta.InputParam) ([]byte, error) {
	var token []byte
	cliRequest, bodyStr, err := prepareForObtainToken(ctx, regionValue)
	if err != nil {
		return token, err
	}
	var url string
	var debugUrl string
	var body io.Reader
	var request *http.Request
	for _, host := range cliRequest.HostList {
		if body, err = formatRequestData(bodyStr); err != nil {
			return token, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
		}
		url = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
		debugUrl = model.ConstructUrl(cliRequest.Scheme, host, ctx.DebugRequest.Path, ctx.DebugRequest.Query)
		if request, err = http.NewRequest(cliRequest.Method, url, body); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			continue
		}
		util.CLIDebug("RequestUrl: " + debugUrl)
		if token, err = obtainTokenFromReq(request); err != nil {
			util.CLIDebug(err.Error())
			err = util.OpenApiTagError(err)
			continue
		}
	}
	return token, err
}

// 为获取token构造cliRequest
func prepareForObtainToken(ctx *model.Context, regionValue *meta.InputParam) (*meta.CLIRequest, string, error) {
	// 构建api请求
	if ctx == nil || ctx.Command == nil || ctx.Command.Definition == nil {
		return nil, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "failed to obtain API details"))
	}
	cliRequest := model.GetCliRequestFromCtx(ctx)
	if len(cliRequest.HostList) == 0 {
		return nil, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "build request host failed"))
	}
	if err := buildPath(ctx, &cliRequest, regionValue); err != nil {
		return &cliRequest, util.NullString, util.UseTagError(err)
	}
	bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
	if err != nil {
		return &cliRequest, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	return &cliRequest, bodyStr, err
}

// 发送request请求并从Response中解析token信息
func obtainTokenFromReq(request *http.Request) ([]byte, error) {
	rsp, err := model.SendRequest(request, 1, false)
	if err != nil {
		return nil, err
	}
	return obtainTokenFromRsp(rsp)
}

// 从Response中解析token信息
func obtainTokenFromRsp(rsp *http.Response) ([]byte, error) {
	if rsp == nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "response is null."))
	}
	if util.IsSuccess(rsp.StatusCode) && len(rsp.Header[xSubjectToken]) > 0 {
		if rsp.Header[xSubjectToken][0] != util.NullString {
			return []byte(rsp.Header[xSubjectToken][0]), nil
		}
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "there is no token in the response header."))
	}
	util.CLIDebug(fmt.Sprintf("API response status code is %v.", rsp.StatusCode))
	util.RecordRequestId(rsp, true)
	if rsp.Body == nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "API response status code is "+strconv.Itoa(rsp.StatusCode)))
	}
	bodyByte, err := ioutil.ReadAll(rsp.Body)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	defer rsp.Body.Close()
	return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, string(bodyByte)))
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

func obtainAccountToken(ctx *model.Context, profile *config.Profile, regionValue *meta.InputParam) error {
	getTokenCtx := model.InitializeMiddleContext(ctx.Command.Conf, profile)
	if err := prepareObtainAccountTokenParam(getTokenCtx, ctx.AuthParams, ctx.Command.HasProjectIdParam); err != nil {
		return err
	}
	token, err := obtainTokenFromRemote(getTokenCtx, regionValue)
	if err != nil {
		return err
	}
	if err = profile.SetEncryptToken(config.XAuthTokenWithCli, token); err != nil {
		return err
	}
	util.ClearByteMemory(token)
	util.CLIDebug("Token obtained.")
	return nil
}

// 用原有token换取调用接口的token
func exchangeCurrentToken(ctx *model.Context, forAgency bool, profile *config.Profile, regionValue *meta.InputParam) error {
	if profile.AuthMode != meta.XAuthToken || len(profile.XAuthToken) == 0 {
		return nil
	}
	exchangeTokenCtx := model.InitializeMiddleContext(ctx.Command.Conf, profile)
	if err := buildExchangeTokenCtx(exchangeTokenCtx, ctx.Command.HasProjectIdParam, forAgency); err != nil {
		return err
	}
	token, err := obtainTokenFromRemote(exchangeTokenCtx, regionValue)
	if err != nil {
		return err
	}
	if err = profile.SetEncryptToken(config.XAuthToken, token); err != nil {
		return util.CliTagError(err)
	}
	util.ClearByteMemory(token)
	util.CLIDebug("Token exchanged.")
	return nil
}

// 当传入AK/SK进行，构建mode为AKSK的profile
func buildProfileByAKSK(ctx *model.Context) error {
	if err := checkModeByAuthParams(ctx.Options, meta.AkSk); err != nil {
		return err
	}
	return buildTempAKSKProfile(ctx, ctx.Command.Profile)
}

// 根据Auth参数校验cli-mode的取值
func checkModeByAuthParams(params meta.InputParams, targetMode meta.AuthMode) error {
	modeKey, modeValue := config.GetReservedParamValue(params, config.Mode)
	if modeKey != util.NullString && modeValue.Value != string(targetMode) {
		return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_MODE_NOT_MATCH_OTHER_AUTH_PARAMS_ERROR, string(targetMode), modeKey, string(targetMode)))
	}
	return nil
}

// 根据命令中的AK/SK构造临时profile
func buildTempAKSKProfile(ctx *model.Context, tempProfile *config.Profile) error {
	err := config.AllParamForAkSkExist(ctx.AuthParams)
	if err != nil {
		return util.UseTagError(err)
	}
	tempProfile.AuthMode = meta.AkSk
	if err = config.SetConfigKeyAndNonce(tempProfile); err != nil {
		return util.CliTagError(err)
	}
	return config.SetAKSKAuthParam(ctx.AuthParams, tempProfile)
}

// 根据命令中的用户名密码预构造临时profile
func buildTempTokenProfile(ctx *model.Context, tempProfile *config.Profile) error {
	err := allParamForAccountExist(ctx.AuthParams)
	if err != nil {
		return util.UseTagError(err)
	}
	tempProfile.AuthMode = meta.XAuthToken
	if err = config.SetConfigKeyAndNonce(tempProfile); err != nil {
		return util.CliTagError(err)
	}
	return nil
}

// 当传入用户名时,构建mode为Token的profile
func buildProfileByAccount(ctx *model.Context, regionValue *meta.InputParam) error {
	if err := buildTempTokenProfile(ctx, ctx.Command.Profile); err != nil {
		return err
	}
	modeKey, _ := config.GetReservedParamValue(ctx.Options, config.Mode)
	if modeKey != util.NullString {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_MODE_CANNOT_EXISTS_WITH_ACCOUNT_ERROR, modeKey))
	}
	if err := obtainAccountToken(ctx, ctx.Command.Profile, regionValue); err != nil {
		util.DebugAndLog("Failed to get token. Cause: " + err.Error())
		return util.ResetErrorMessage(err, util.GetMessageWithTwoParam(util.MSG_USER_PASSWORD_ACCESS_FAILED_ERROR, err.Error(), util.GetSupportUrl(util.AuthSupport)))
	}
	return nil
}

// 根据命令中的入参token创建临时profile
func buildTempInputTokenProfile(ctx *model.Context, tempProfile *config.Profile) error {
	tokenKey, tokenValue := config.GetReservedParamValue(ctx.AuthParams, config.XAuthToken)
	if err := config.SetConfigKeyAndNonce(tempProfile); err != nil {
		return util.CliTagError(err)
	}

	if err := tempProfile.SetEncryptToken(tokenKey, []byte(tokenValue.Value)); err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	tempProfile.AuthMode = meta.XAuthToken
	return nil
}

// 当传入cli-x-auth-token时，构建mode为Token的profile
func buildProfileByToken(ctx *model.Context, regionValue *meta.InputParam) error {
	var err error
	if err = checkModeByAuthParams(ctx.Options, meta.XAuthToken); err != nil {
		return err
	}
	if err = buildTempInputTokenProfile(ctx, ctx.Command.Profile); err != nil {
		return err
	}
	if err = exchangeCurrentToken(ctx, false, ctx.Command.Profile, regionValue); err != nil {
		logWhenExchangeTokenFailed(err)
	}
	return nil
}

// 通过region获取目标host
func buildIamServiceHost(command *model.Command, regionValue string) []string {
	if util.IsElemInSlice(util.Station, util.NoIamServiceStation) {
		util.CLIDebug("The default endpoint will be used.")
		return []string{defaultIamHost}
	}
	// 获取endpoints时可能会因上报删除其profile值，故在此之前备份并恢复
	tempProfile := command.Profile
	endpointList, err := getServiceEndpoints(command)
	command.Profile = tempProfile
	if err != nil {
		util.CliLogError(err)
		util.CLIDebug("Failed to obtain endpoints for IAM service, the default endpoint will be used.")
		return []string{defaultIamHost}
	}
	return getIamHostByRegion(regionValue, endpointList)
}

// 根据region从endpoint列表中匹配获取IAM的host
func getIamHostByRegion(region string, endpointList *meta.EndpointList) []string {
	if endpointList == nil || len(endpointList.GroupList) == 0 {
		util.DebugAndLog("No endpoints available for IAM service, the default endpoint will be used.")
		return []string{defaultIamHost}
	}
	for _, endpoint := range endpointList.GroupList {
		if region == endpoint.Region {
			return endpoint.Endpoints
		}
	}
	util.DebugAndLog("No endpoints available on " + region + ", the default endpoint will be used.")
	return []string{defaultIamHost}
}

// 切换token失败时,打印warning,debug信息,记录日志
func logWhenExchangeTokenFailed(err error) {
	util.CliLogWarning("Failed to exchange token. Cause: " + err.Error())
	util.CLIDebug("Failed to exchange token. Cause: " + err.Error())
	util.Warnln(util.GetMessage(util.MSG_EXCHANGE_CURRENT_TOKEN_FAILED_TIP))
}

func buildTempProfileByParams(ctx *model.Context, regionParam *meta.InputParam) error {
	if config.AnyTargetParamExist(config.AgAuthentication, ctx.AuthParams) {
		return buildProfileByAg(ctx, regionParam)
	} else if config.AnyTargetParamExist(config.AkSkAuthentication, ctx.AuthParams) {
		return buildProfileByAKSK(ctx)
	} else if config.AnyTargetParamExist(config.AccountAuthentication, ctx.AuthParams) {
		return buildProfileByAccount(ctx, regionParam)
	} else if config.AnyTargetParamExist(config.TokenAuthentication, ctx.AuthParams) {
		return buildProfileByToken(ctx, regionParam)
	} else if isEcsAgencyMode(ctx.Options) {
		return buildProfileByEcsAgency(ctx.Command.Profile)
	} else {
		return setProfileFromConfig(ctx, regionParam)
	}
}

// 传入--cli-mode=ecsAgency时，构建配置项中的临时AK/SK
func buildProfileByEcsAgency(p *config.Profile) error {
	if err := config.SetConfigKeyAndNonce(p); err != nil {
		return util.CliTagError(err)
	}
	return getEcsAgTempAKSK(p)
}

// 指定认证模式为ecsAgency
func isEcsAgencyMode(optionParams meta.InputParams) bool {
	modeKey, modeValue := config.GetReservedParamValue(optionParams, config.Mode)
	return modeKey != util.NullString && modeValue.Value == string(meta.EcsAgency)
}

// 校验入参是否缺少获取权限信息相关的参数
func allParamForAccountExist(certParams meta.InputParams) error {
	unKey, _ := config.GetReservedParamValue(certParams, config.UserName)
	pwdKey, _ := config.GetReservedParamValue(certParams, config.Password)
	dmKey, _ := config.GetReservedParamValue(certParams, config.Domain)
	if unKey == util.NullString || pwdKey == util.NullString || dmKey == util.NullString {
		if unKey == util.NullString {
			unKey = config.UserNameWithCli
		}
		if pwdKey == util.NullString {
			pwdKey = config.PasswordWithCli
		}
		if dmKey == util.NullString {
			dmKey = config.DomainWithCli
		}
		return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, unKey+util.Comma+pwdKey+util.Comma+dmKey))
	}
	return nil
}

// 判断不存在任何配置项
func profileNotExistError(errMessage string) bool {
	return config.NoConfigExistError(errMessage) || config.NoProfileExistError(errMessage)
}

// 根据命令行输入的--cli-profile字段的值，或当前默认配置项，加载profile信息
func setProfileFromConfig(ctx *model.Context, regionValue *meta.InputParam) error {
	err := ctx.Command.SetCustomProfile(ctx.Options)
	if err != nil {
		// 不存在配置文件，或不存在任何配置项时，尝试ecsAgency
		if profileNotExistError(err.Error()) {
			agProfile, agErr := buildEcsAgProfile()
			if agErr != nil {
				// 此错误不会返回，故在debug中提示错误
				util.CLIDebug(agErr.Error())
				return err
			}
			ctx.Command.Conf.CustomProfile = agProfile
		} else {
			return err
		}
	}
	// 对原customProfile进行值拷贝，避免构造过程中修改原CustomProfile的内容
	tempProfile := *(ctx.Command.Conf.CustomProfile)
	modeKey, modeValue := config.GetReservedParamValue(ctx.Options, config.Mode)
	if err = tempProfile.SetAuthMode(modeKey, modeValue.Value); err != nil {
		return err
	}
	if ctx.Command.Profile.Region != util.NullString {
		tempProfile.Region = ctx.Command.Profile.Region
	}
	if ctx.Command.Profile.ProjectId != util.NullString {
		tempProfile.ProjectId = ctx.Command.Profile.ProjectId
	}
	if ctx.Command.Profile.DomainId != util.NullString {
		tempProfile.DomainId = ctx.Command.Profile.DomainId
	}
	ctx.Command.Profile = &tempProfile
	if err = exchangeCurrentToken(ctx, false, ctx.Command.Profile, regionValue); err != nil {
		logWhenExchangeTokenFailed(err)
	}
	if err = convertAgProfileToTokenProfile(ctx, regionValue); err != nil {
		return err
	}
	if err = ctx.Command.Profile.IsValid(); err != nil {
		return util.UseTagError(err)
	}
	return nil
}

// 设置profile信息
func setProfile(ctx *model.Context, regionValue *meta.InputParam) error {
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
