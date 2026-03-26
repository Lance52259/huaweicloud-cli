// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package cli

import (
	"bytes"
	"errors"
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/sso"
	"hwcloudcli/util"
	"io"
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
	if paramMap == nil {
		paramMap = make(map[string]string)
	}
	paramMap[config.AgDomainId] = identityAgencyDomainId
	paramMap[config.AgDomainName] = identityAgencyDomainName
	paramMap[config.AgName] = identityAgencyName
	paramMap[config.ProjectIdOldParam] = projectIdScope
	paramMap[config.RegionOldParam] = projectNameScope
}

func buildAccountTokenMap(paramMap map[string]string) {
	if paramMap == nil {
		paramMap = make(map[string]string)
	}
	paramMap[config.UserNameOldParam] = identityUserName
	paramMap[config.PasswordOldParam] = identityPassword
	paramMap[config.DomainOldParam] = identityDomainName
	paramMap[config.ProjectIdOldParam] = projectIdScope
	paramMap[config.RegionOldParam] = projectNameScope
}

func buildExchangeTokenMap(paramMap map[string]string) {
	if paramMap == nil {
		paramMap = make(map[string]string)
	}
	paramMap[config.XAuthTokenOldParam] = identityTokenId
	paramMap[config.RegionOldParam] = projectNameScope
	paramMap[config.ProjectIdOldParam] = projectIdScope
}

func buildAuthScopeParam(params common.InputParams, hasProjectIdParam bool, paramMap map[string]string, profile *config.Profile) error {
	if hasProjectIdParam && profile.ProjectId != util.NullString {
		params[paramMap[config.ProjectIdOldParam]] = &common.InputParam{Value: profile.ProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return nil
	}
	if profile.Region != util.NullString {
		params[paramMap[config.RegionOldParam]] = &common.InputParam{Value: profile.Region, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return nil
	}
	return errors.New(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam))
}

func replaceObtainTokenParam(certParam common.InputParams, profile *config.Profile, hasProjectIdParam, forAgency bool) (common.InputParams, error) {
	paramMap := make(map[string]string)
	params := common.InputParams{identityMethods: &common.InputParam{Value: passwordMethod, IsCustom: false, IsEncrypt: false, HasParsed: true}}

	buildAccountTokenMap(paramMap)
	for paramName, paramValue := range certParam {
		if standardParamKey := model.IsContainReservedParam(paramName, config.AccountAuthentication); standardParamKey != util.NullString {
			// 有cli-xx时取cli-xx的值，没有的话取xx的值
			params[paramMap[standardParamKey]] = paramValue
		}
	}
	// 如果是使用委托模式，或者是全局服务，可省略scope字段，默认获取domain级别的Token
	if forAgency || config.IsGlobalService {
		return params, nil
	}
	err := buildAuthScopeParam(params, hasProjectIdParam, paramMap, profile)
	return params, err
}

func replaceExchangeTokenParam(profile *config.Profile, hasProjectIdParam bool) (common.InputParams, error) {
	params := common.InputParams{identityMethods: &common.InputParam{Value: "token", IsCustom: false, IsEncrypt: false, HasParsed: true}}
	// 添加token信息
	tempToken, err := profile.GetToken()
	if err != nil {
		return params, errors.New(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthTokenParam, err.Error()))
	}

	if tempToken == nil {
		return params, errors.New(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.XAuthToken), config.XAuthTokenParam))
	}

	paramMap := make(map[string]string)
	buildExchangeTokenMap(paramMap)
	params[paramMap[config.XAuthTokenOldParam]] = &common.InputParam{Value: string(tempToken), IsCustom: false, IsEncrypt: true, HasParsed: true}
	if config.IsGlobalService {
		return params, nil
	}
	err = buildAuthScopeParam(params, hasProjectIdParam, paramMap, profile)
	return params, err
}

func prepareObtainAccountTokenParam(getTokenCtx *model.Context, certParam common.InputParams, hasProjectIdParam, forAgency bool) error {
	bodyParams, err := replaceObtainTokenParam(certParam, getTokenCtx.Command.Profile, hasProjectIdParam, forAgency)
	if err != nil {
		return util.UseTagError(err)
	}
	getTokenCtx.BodyParams = bodyParams
	return buildIamCommand(getTokenCtx, getAccountTokenApi)
}

func buildExchangeTokenCtx(changeTokenCtx *model.Context, hasProjectIdParam bool) error {
	bodyParam, err := replaceExchangeTokenParam(changeTokenCtx.Command.Profile, hasProjectIdParam)
	if err != nil {
		return util.UseTagError(err)
	}
	changeTokenCtx.BodyParams = bodyParam
	return buildIamCommand(changeTokenCtx, exchangeTokenApi)
}

func completeIamCommand(iamCmd *model.Command, apiName string) {
	iamCmd.Service = model.IamServer
	iamCmd.Operation = apiName
	iamCmd.SetAutoComplete(util.InteractiveMode)
	iamCmd.Request = model.CLIRequest{
		Scheme: model.HttpsScheme, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8"}
}

// 构建访问iam服务时使用的command对象
func buildIamCommand(iamCtx *model.Context, apiName string) error {
	completeIamCommand(iamCtx.Command, apiName)
	// iamApiHost:为了避免在同一次调用中多次获取iam的host
	if len(iamApiHost) == 0 {
		iamApiHost = buildIamServiceHost(iamCtx.Command, iamCtx.Command.Profile.Region)
	}
	iamCtx.Command.Request.HostList = iamApiHost
	if err := buildIamApiCommand(iamCtx.Command, apiName); err != nil {
		return err
	}
	if len(iamCtx.BodyParams) > 0 {
		iamCtx.Command.Request.Body = getAuthBody(iamCtx.BodyParams)
	}
	return nil
}

// 构建调用IAM服务的API所需的请求模板
func buildIamApiCommand(iamCmd *model.Command, apiName string) error {
	switch apiName {
	case getAccountTokenApi, exchangeTokenApi, getAgTokenApi:
		iamCmd.Request.Path = "/v3/auth/tokens"
		iamCmd.Request.Method = util.PostMethod
		return nil
	case getAssumeRoleAKSKApi:
		iamCmd.Request.Path = "/v3.0/OS-CREDENTIAL/securitytokens"
		iamCmd.Request.Method = util.PostMethod
		return nil
	case getDomainIdApi:
		iamCmd.Request.Path = "/v3/auth/domains"
		iamCmd.Request.Method = util.GetMethod
		return nil
	case createProjectIdApi:
		iamCmd.Request.Path = "/v3/projects"
		iamCmd.Request.Method = util.PostMethod
		return nil
	case listRegionsApi:
		iamCmd.Request.Path = "/v3/regions"
		iamCmd.Request.Method = util.GetMethod
		return nil
	case getProjectIdApi:
		iamCmd.Request.Path = "/v3/projects"
		iamCmd.Request.Method = util.GetMethod
		iamCmd.Params = []common.InnerParam{
			{Name: []string{"name"}, ParamType: string(model.StringType), Position: string(model.Query), Required: false, SpecType: common.CommonFormat, Explode: false},
			{Name: []string{"parent_id"}, ParamType: string(model.StringType), Position: string(model.Query), Required: false, SpecType: common.CommonFormat, Explode: false},
			{Name: []string{"per_page"}, ParamType: string(model.IntegerType), Position: string(model.Query), Required: false, Minimum: 1, Maximum: 5000, SpecType: common.CommonFormat, Explode: false},
			{Name: []string{"page"}, ParamType: string(model.IntegerType), Position: string(model.Query), Required: false, Minimum: 1, Maximum: math.MaxInt64, SpecType: common.CommonFormat, Explode: false},
		}
		return nil
	default:
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, apiName))
	}
}

// 构造获取Token时的request并发送请求获取token
func obtainAccountTokenFromRemote(ctx *model.Context) ([]byte, error) {
	var token []byte
	cliRequestForObtainToken, bodyStr, err := prepareForObtainToken(ctx)
	if err != nil {
		return token, err
	}
	var obtainTokenUrl string
	var request *http.Request
	for _, host := range cliRequestForObtainToken.HostList {
		obtainTokenUrl = model.ConstructUrl(cliRequestForObtainToken.Scheme, host, cliRequestForObtainToken.Path, cliRequestForObtainToken.Query)
		if request, err = http.NewRequest(cliRequestForObtainToken.Method, obtainTokenUrl, bytes.NewBuffer([]byte(bodyStr))); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			continue
		}
		util.CLIDebug("RequestUrl: " + obtainTokenUrl)
		if token, err = obtainTokenFromReq(request); err == nil {
			return token, nil
		}
		util.CLIDebug(err.Error())
	}
	return token, err
}

// 为获取token构造cliRequest
func prepareForObtainToken(ctx *model.Context) (*model.CLIRequest, string, error) {
	// 构建api请求
	if ctx == nil || ctx.Command == nil {
		return nil, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "failed to obtain API details"))
	}
	cliRequest := model.GetCliRequestFromCtx(ctx)
	if len(cliRequest.HostList) == 0 {
		return nil, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "build request host failed"))
	}
	bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
	if err != nil {
		return &cliRequest, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	return &cliRequest, bodyStr, err
}

// 发送request请求并从Response中解析token信息
func obtainTokenFromReq(request *http.Request) ([]byte, error) {
	request.Header.Add(util.HeaderContentType, model.JsonContentType)
	rsp, err := model.SendRequest(request, 1, false)
	if err != nil {
		return nil, util.OpenApiTagError(err)
	}
	return obtainTokenFromRsp(rsp)
}

// 从Response中解析token信息
func obtainTokenFromRsp(rsp *http.Response) ([]byte, error) {
	if rsp == nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR)))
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
	bodyByte, err := io.ReadAll(rsp.Body)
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

func getAuthBody(params common.InputParams) map[string]interface{} {
	outParamMap := make(map[string]interface{})
	for paramKey, paramValue := range params {
		strArr := strings.Split(paramKey, util.Separator)
		getBodyMap(strArr, paramValue.Value, outParamMap)
	}
	return outParamMap
}

// forAgency：当前获取的token如用于获取Agency token，则此时无从获取此token的scope取值，故使用此参数标识不添加scope参数
func obtainAccountToken(ctx *model.Context, profile *config.Profile, forAgency bool) error {
	getTokenCtx := model.NewMiddleContext(ctx.Command.Conf, ctx.Command.Profile)
	if err := prepareObtainAccountTokenParam(getTokenCtx, ctx.AuthParams, ctx.Command.HasProjectIdParam, forAgency); err != nil {
		return err
	}
	token, err := obtainAccountTokenFromRemote(getTokenCtx)
	if err != nil {
		return err
	}
	if err = profile.SetToken(config.XAuthTokenParam, token); err != nil {
		return err
	}
	util.ClearByteMemory(token)
	util.CLIDebug("Token obtained.")
	return nil
}

// 用原有token换取调用接口的token
func exchangeCurrentToken(ctx *model.Context, profile *config.Profile) error {
	if profile.AuthMode != common.XAuthToken || len(profile.XAuthToken) == 0 {
		return nil
	}
	exchangeTokenCtx := model.NewMiddleContext(ctx.Command.Conf, profile)
	// 已指定X-Project-Id请求头参数时，直接使用用户指定参数换取对应权限的token
	_, projectIdValue := config.GetReservedParamValue(ctx.Options, config.XProjectIdParam)
	if projectIdValue.Value != util.NullString {
		err := exchangeTokenCtx.Command.Profile.SetProjectId(model.ApiParamProjectId, projectIdValue.Value)
		if err != nil {
			return err
		}
		ctx.Command.HasProjectIdParam = true
	}
	if err := buildExchangeTokenCtx(exchangeTokenCtx, ctx.Command.HasProjectIdParam); err != nil {
		return err
	}
	token, err := obtainAccountTokenFromRemote(exchangeTokenCtx)
	if err != nil {
		return err
	}
	if err = profile.SetToken(config.XAuthTokenOldParam, token); err != nil {
		return util.CliTagError(err)
	}
	util.ClearByteMemory(token)
	util.CLIDebug("Token exchanged.")
	return nil
}

// 当传入AK/SK进行，构建mode为AKSK的profile
func buildProfileByAKSK(ctx *model.Context) error {
	if err := checkModeByAuthParams(ctx.Options, common.AkSk); err != nil {
		return err
	}
	return buildTempAKSKProfile(ctx, ctx.Command.Profile)
}

// 根据Auth参数校验cli-mode的取值
func checkModeByAuthParams(params common.InputParams, targetMode common.AuthMode) error {
	modeKey, modeValue := config.GetReservedParamValue(params, config.ModeOldParam)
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
	tempProfile.AuthMode = common.AkSk
	if err = tempProfile.SetKeyAndNonceByDea(getCtxLocalDea(ctx), getCtxAuthEncrypt(ctx)); err != nil {
		return err
	}
	return config.SetAKSKAuthParam(ctx.AuthParams, tempProfile)
}

// 根据命令中的用户名密码预构造临时profile
func buildTempTokenProfile(ctx *model.Context, tempProfile *config.Profile) error {
	err := allParamForAccountExist(ctx.AuthParams)
	if err != nil {
		return err
	}
	tempProfile.AuthMode = common.XAuthToken
	return tempProfile.SetKeyAndNonceByDea(getCtxLocalDea(ctx), getCtxAuthEncrypt(ctx))
}

// 当传入用户名时,构建mode为Token的profile
func buildProfileByAccount(ctx *model.Context) error {
	if err := buildTempTokenProfile(ctx, ctx.Command.Profile); err != nil {
		return err
	}
	modeKey, _ := config.GetReservedParamValue(ctx.Options, config.ModeOldParam)
	if modeKey != util.NullString {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_MODE_CANNOT_EXISTS_WITH_ACCOUNT_ERROR, modeKey))
	}
	if err := obtainAccountToken(ctx, ctx.Command.Profile, false); err != nil {
		util.DebugAndLog("Failed to get token. Cause: " + err.Error())
		return util.ResetErrorMessage(err, util.GetMessageWithTwoParam(util.MSG_USER_PASSWORD_ACCESS_FAILED_ERROR, err.Error(), util.GetSupportUrl(util.AuthSupport)))
	}
	return nil
}

// 根据命令中的入参token创建临时profile
func buildTempInputTokenProfile(ctx *model.Context, tempProfile *config.Profile) error {
	tokenKey, tokenValue := config.GetReservedParamValue(ctx.AuthParams, config.XAuthTokenOldParam)
	if err := tempProfile.SetKeyAndNonceByDea(getCtxLocalDea(ctx), getCtxAuthEncrypt(ctx)); err != nil {
		return err
	}

	if err := tempProfile.SetToken(tokenKey, []byte(tokenValue.Value)); err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	tempProfile.AuthMode = common.XAuthToken
	return nil
}

// 当传入cli-x-auth-token时，构建mode为Token的profile
func buildProfileByToken(ctx *model.Context) error {
	var err error
	if err = checkModeByAuthParams(ctx.Options, common.XAuthToken); err != nil {
		return err
	}
	if err = buildTempInputTokenProfile(ctx, ctx.Command.Profile); err != nil {
		return err
	}
	if err = exchangeCurrentToken(ctx, ctx.Command.Profile); err != nil {
		logWhenExchangeTokenFailed(err)
	}
	return nil
}

// 通过region获取目标host
func buildIamServiceHost(cmd *model.Command, regionValue string) []string {
	if util.IsElemInSlice(util.Station, util.NoIamServiceStation) {
		util.CLIDebug("The default endpoint will be used.")
		return []string{defaultIamHost}
	}
	endpointList, err := resource.GetServiceEndpoints(cmd)
	if err != nil {
		util.CliLogError(err)
		util.CLIDebug("Failed to obtain endpoints for IAM service, the default endpoint will be used.")
		return []string{defaultIamHost}
	}
	return getIamHostByRegion(regionValue, endpointList)
}

// 根据region从endpoint列表中匹配获取IAM的host
func getIamHostByRegion(region string, endpointList *resource.EndpointList) []string {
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
	util.Warnln(util.GetMessage(util.MSG_EXCHANGE_CURRENT_TOKEN_FAILED_TIPS))
}

func buildTempProfileByParams(ctx *model.Context) error {
	if config.AnyTargetParamExist(config.AgAuthentication, ctx.AuthParams) {
		modeKey, modeValue := config.GetReservedParamValue(ctx.Options, config.ModeOldParam)
		if len(modeKey) > 0 {
			if modeValue.Value == string(common.AssumeRole) {
				return buildProfileByAssumeRole(ctx)
			}
			if modeValue.Value == string(common.Agency) {
				return buildProfileByAg(ctx)
			}
		}
		profileKey, profileValue := config.GetReservedParamValue(ctx.Options, config.ProfileOldParam)
		if len(profileKey) > 0 {
			if ctx.Command.Conf.CustomProfile != nil && ctx.Command.Conf.CustomProfile.ProfileName == profileValue.Value {
				if ctx.Command.Conf.CustomProfile.AuthMode == common.AssumeRole {
					return buildProfileByAssumeRole(ctx)
				}
				if ctx.Command.Conf.CustomProfile.AuthMode == common.Agency {
					return buildProfileByAg(ctx)
				}
			}
		}
		if util.IsElemInSlice(util.Station, util.SupportAssumeRoleStation) {
			return buildProfileByAssumeRole(ctx)
		}
		return buildProfileByAg(ctx)
	} else if config.AnyTargetParamExist(config.AkSkAuthentication, ctx.AuthParams) {
		return buildProfileByAKSK(ctx)
	} else if config.AnyTargetParamExist(config.AccountAuthentication, ctx.AuthParams) {
		return buildProfileByAccount(ctx)
	} else if config.AnyTargetParamExist(config.TokenAuthentication, ctx.AuthParams) {
		return buildProfileByToken(ctx)
	} else if isEcsAgencyMode(ctx.Options) {
		return buildProfileByEcsAgency(ctx.Command.Profile, getCtxLocalDea(ctx), getCtxAuthEncrypt(ctx))
	} else {
		return setProfileFromConfig(ctx)
	}
}

// 传入--cli-mode=ecsAgency时，构建配置项中的临时AK/SK
func buildProfileByEcsAgency(p *config.Profile, localDea util.Dea, authEncrypt string) error {
	if err := p.SetKeyAndNonceByDea(localDea, authEncrypt); err != nil {
		return err
	}
	return getEcsAgTempAKSK(p)
}

// 当配置项的认证模式是ecsAgency时，获取配置项中的临时AK/SK
func convertEcsAgProfileToAKSKProfile(p *config.Profile) error {
	if p.AuthMode == common.EcsAgency {
		return getEcsAgTempAKSK(p)
	}
	return nil
}

// 指定认证模式为ecsAgency
func isEcsAgencyMode(optionParams common.InputParams) bool {
	modeKey, modeValue := config.GetReservedParamValue(optionParams, config.ModeOldParam)
	return modeKey != util.NullString && modeValue.Value == string(common.EcsAgency)
}

// 校验入参是否缺少获取权限信息相关的参数
func allParamForAccountExist(certParams common.InputParams) error {
	unKey, _ := config.GetReservedParamValue(certParams, config.UserNameOldParam)
	pwdKey, _ := config.GetReservedParamValue(certParams, config.PasswordOldParam)
	dmKey, _ := config.GetReservedParamValue(certParams, config.DomainOldParam)
	if unKey == util.NullString || pwdKey == util.NullString || dmKey == util.NullString {
		if unKey == util.NullString {
			unKey = config.UserNameParam
		}
		if pwdKey == util.NullString {
			pwdKey = config.PasswordParam
		}
		if dmKey == util.NullString {
			dmKey = config.DomainParam
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, unKey+util.Comma+pwdKey+util.Comma+dmKey))
	}
	return nil
}

// 判断不存在任何配置项
func profileNotExistError(errMessage string) bool {
	return config.NoConfigExistError(errMessage) || config.NoProfileExistError(errMessage)
}

// 根据命令行输入的--cli-profile字段的值,或当前默认配置项,加载profile信息
func setProfileFromConfig(ctx *model.Context) error {
	err := ctx.Command.SetCustomProfile(ctx.Options)
	if err != nil {
		// 不存在配置文件,或不存在任何配置项时,尝试ecsAgency
		if profileNotExistError(err.Error()) {
			agProfile, agErr := buildEcsAgProfile(getCtxLocalDea(ctx), getCtxAuthEncrypt(ctx))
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
	// 模式为SSO时,判断stsToken是否存在或是否过期,若过期或不存在则需根据accessToken刷新stsToken,若accessToken过期,提示用户重新SSO登录
	if err = sso.GetStsTokenBySso(ctx.Command.Conf, ctx.Command.Conf.CustomProfile); err != nil {
		return util.UseTagError(err)
	}
	// 对原customProfile进行值拷贝,避免构造过程中修改原CustomProfile不需要持久化的内容
	tempProfile := *(ctx.Command.Conf.CustomProfile)
	modeKey, modeValue := config.GetReservedParamValue(ctx.Options, config.ModeOldParam)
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
	if err = exchangeCurrentToken(ctx, ctx.Command.Profile); err != nil {
		logWhenExchangeTokenFailed(err)
	}
	if err = convertAgProfileToTokenProfile(ctx); err != nil {
		return err
	}
	if err = convertEcsAgProfileToAKSKProfile(ctx.Command.Profile); err != nil {
		return err
	}
	if err = convertArProfileToAKSKProfile(ctx); err != nil {
		return err
	}
	return ctx.Command.Profile.IsValid()
}

// 设置profile信息
func setProfile(ctx *model.Context, regionValue *common.InputParam) error {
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
		domainIdKey, domainIdValue := config.GetReservedParamValue(ctx.AuthParams, config.DomainIdOldParam)
		if domainIdKey != util.NullString {
			ctx.DomainIdParam = domainIdValue
			if err = ctx.Command.Profile.SetDomainId(domainIdKey, domainIdValue.Value); err != nil {
				return util.UseTagError(err)
			}
		}
	}
	if err = buildTempProfileByParams(ctx); err != nil {
		return err
	}
	if ctx.Command.Profile.ProjectId == util.NullString && ctx.Command.HasProjectIdParam && isNeedGetProjectIdMode(ctx.Command.Profile.AuthMode) {
		setProjectIdByRemote(ctx, regionValue)
	}
	return nil
}

func isNeedGetProjectIdMode(mode common.AuthMode) bool {
	return mode == common.AkSk || mode == common.Sso
}
