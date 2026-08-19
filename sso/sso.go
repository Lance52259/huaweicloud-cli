// Package sso
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package sso

import (
	"fmt"
	"github.com/AlecAivazis/survey/v2"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/url"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

func GetSsoAuth(conf *config.Conf, paramMap common.InputParams) {
	if conf.GetErr != nil {
		if config.NoConfigExistError(conf.GetErr.Error()) {
			if conf.CreateConfiguration(); conf.GetErr != nil {
				util.Errorln(conf.GetErr)
				return
			}
		} else {
			util.Errorln(conf.GetErr)
			return
		}
	}
	if conf.Configuration == nil {
		if conf.CreateConfiguration(); conf.GetErr != nil {
			util.Errorln(conf.GetErr)
			return
		}
	}
	// 判断是否为sso登出操作
	operate, err := checkSsoOperate(paramMap)
	if err != nil {
		util.Errorln(err)
		return
	}
	p, err := conf.BuildSsoProfile(paramMap, operate)
	if err != nil {
		config.HandleEOFErr(err.Error())
		return
	}
	if operate == config.Logout {
		ssoLogout(conf, p)
		return
	}
	buildSsoEndpointWithRegion(p.SsoParam.SsoRegion)
	if err = getSsoToken(p); err != nil {
		config.HandleEOFErr(err.Error())
		// SSO登录失败时,不保留access token、AccountId、AgencyUrn信息
		p.ResetSsoAllAuth()
		if err = conf.Configuration.ModifyAndSaveProfile(*p); err != nil {
			util.DebugAndLog(fmt.Sprintf("Record sso param message to profile %s failed.", p.ProfileName))
		} else if profileKey, _ := config.GetReservedParamValue(paramMap, config.ProfileOldParam); profileKey == util.NullString {
			util.Warnln(util.GetMessageWithTwoParam(util.MSG_CONFIG_SSO_LOGIN_FAILED_ERROR, util.CliShortName, p.ProfileName))
		}
	} else {
		if err = conf.Configuration.ModifyAndSaveProfile(*p); err != nil {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, err.Error())))
		} else {
			util.Infoln(util.GetMessage(util.MSG_CONFIG_SSO_SUCCESS))
		}
	}
}

func checkSsoOperate(paramMap common.InputParams) (string, error) {
	operateKey, operateValue := config.GetReservedParamValue(paramMap, config.Operate)
	if operateKey != util.NullString {
		if !util.IsElemInSlice(operateValue.Value, config.OperateValueList) {
			return util.NullString, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
				config.Operate, util.BracketJoined(config.OperateValueList)))
		}
		return operateValue.Value, nil
	}
	return util.NullString, nil
}

func ssoLogout(conf *config.Conf, p *config.Profile) {
	p.ResetSsoAllAuth()
	if err := conf.Configuration.ModifyAndSaveProfile(*p); err != nil {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, err.Error())))
	} else {
		util.Infoln(util.GetMessage(util.MSG_CONFIG_SSO_LOGOUT_SUCCESS))
	}
}

// 根据access Token获取AccountId
func getAccountId(p *config.Profile, at string) error {
	accountIds, err := sendRequestForAccountId(at)
	if err != nil {
		return err
	}
	if p.SsoParam.AccountName != util.NullString {
		accountId, ok := accountIds[p.SsoParam.AccountName]
		if !ok {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_SSO_LOGIN_PARAM_WRONG_ERROR,
				"AccountName", p.SsoParam.AccountName))
		}
		p.SsoAuth.AccountId = accountId
		return nil
	}

	accountIdQue := buildAccountIdQue(accountIds)
	accountIdAnw := struct {
		AccountName string
	}{}
	if err = survey.Ask(accountIdQue, &accountIdAnw); err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	accountId, ok := accountIds[accountIdAnw.AccountName]
	if !ok {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "no accountId"))
	}

	p.SsoAuth.AccountId = accountId
	return nil
}

// 根据access Token、account Id获取AgencyUrn
func getAgencyUrn(p *config.Profile, at string, accountId string) error {
	permissionSetNames, err := sendRequestForPermissionSetName(at, accountId)
	if err != nil {
		return err
	}

	if p.SsoParam.PermissionSetName != util.NullString {
		agencyUrn, ok := permissionSetNames[p.SsoParam.PermissionSetName]
		if !ok {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_SSO_LOGIN_PARAM_WRONG_ERROR,
				"PermissionSetName", p.SsoParam.PermissionSetName))
		}
		p.SsoAuth.AgencyUrn = agencyUrn
		return nil
	}

	permissionSetNameQue := buildPermissionSetNameQue(permissionSetNames)
	permissionSetNameAnw := struct {
		PermissionSetName string
	}{}

	// 选择权限集名称
	if err = survey.Ask(permissionSetNameQue, &permissionSetNameAnw); err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	agencyUrn, ok := permissionSetNames[permissionSetNameAnw.PermissionSetName]
	if !ok {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "no agencyUrn"))
	}

	p.SsoAuth.AgencyUrn = agencyUrn
	return nil
}

func buildAccountIdQue(accountIds map[string]string) []*survey.Question {
	accountNames := make([]string, 0)
	for accountName := range accountIds {
		accountNames = append(accountNames, accountName)
	}
	return []*survey.Question{
		{
			Name: "accountName",
			Prompt: &survey.Select{
				Message: "Choose account name:",
				Options: accountNames,
			},
		},
	}
}

func buildPermissionSetNameQue(permissionSetNames map[string]string) []*survey.Question {
	permissionSetNameList := make([]string, 0)
	for permissionSetName := range permissionSetNames {
		permissionSetNameList = append(permissionSetNameList, permissionSetName)
	}
	return []*survey.Question{
		{
			Name: "permissionSetName",
			Prompt: &survey.Select{
				Message: "Choose permission set name:",
				Options: permissionSetNameList,
			},
		},
	}
}

func getSsoToken(p *config.Profile) error {
	if p.SsoAuth == nil {
		p.SsoAuth = &config.SsoAuth{ClientIdAndSecret: &config.ClientIdAndSecret{}, AccessTokenResult: &config.AccessTokenResult{}}
	}
	sa := p.SsoAuth
	var err error
	// STEP 01 获取 ClientId、ClientSecret
	if !config.IsClientIdAndSecretValid(sa.ClientIdAndSecret) {
		if sa.ClientIdAndSecret, err = sendRequestForClientIdAndSecret(); err != nil {
			return err
		}
	}

	// STEP 02 获取 DeviceCode
	var deviceCode *DeviceCode
	if deviceCode, err = getDeviceCode(sa, p.SsoParam.StartUrl); err != nil {
		return err
	}

	// 跳转页面,进行用户登录
	msg := visitBrowser(deviceCode.VerificationUri)
	// 避免for循环获取AccountToken过程中打印过多debug信息，设置DebugMode为false
	tempDebugMode := util.DebugMode
	util.DebugMode = false
	// STEP 03 循环获取access token
	var accessTokenResult *config.AccessTokenResult
	accessTokenResult, err = getAccountToken(p, deviceCode, msg)
	if err != nil {
		return err
	}
	// 将accessToken加密设置给profile
	if err = p.SetAccessTokenResult(accessTokenResult); err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	util.DebugMode = tempDebugMode
	// STEP 04 获取AccountId
	if err = getAccountId(p, accessTokenResult.AccessToken); err != nil {
		return err
	}
	// STEP 05 获取AgencyUrn
	return getAgencyUrn(p, accessTokenResult.AccessToken, p.SsoAuth.AccountId)
}

func getAccountToken(p *config.Profile, deviceCode *DeviceCode, msg string) (*config.AccessTokenResult, error) {
	var flag bool
	var err error
	var accessTokenResult *config.AccessTokenResult
	wg := &sync.WaitGroup{}
	wg.Add(1)
	// 用来通知协程结束
	sig := make(chan struct{})
	defer close(sig)
	go func() {
		util.SpinnerDuringBusy(sig, msg)
		wg.Done()
	}()
	for {
		// 如果已超出DeviceCode的有效时间，则结束循环
		if time.Now().Unix() > deviceCode.ExpireAt {
			err = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
				util.GetMessage(util.MSG_CONFIG_SSO_LOGIN_TIMEOUT_ERROR)))
			break
		}
		model.SleepRandomTime(2, 5)
		accessTokenResult, flag, err = sendRequestForAccessToken(p.SsoAuth.ClientIdAndSecret, deviceCode.DeviceCode, p.SsoParam.StartUrl)
		if err == nil || !flag {
			break
		}
	}
	// 向通道发送数据，通知spinner停止，并删除等待打印痕迹
	sig <- struct{}{}
	wg.Wait()
	return accessTokenResult, err
}

func validateBrowserURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL format")
	}
	if u.Scheme != "https" {
		return fmt.Errorf("only https URLs are allowed, got: %s", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("URL must have a host")
	}
	return nil
}

// 跳转浏览器进行SSO登录
func visitBrowser(url string) string {
	if err := validateBrowserURL(url); err != nil {
		util.Warnln(util.GetMessage(util.MSG_VISIT_BROWSER_TIPS))
		util.Noteln(url)
		return util.GetMessage(util.MSG_CONFIG_SSO_LOGIN_LINUX_TIPS)
	}
	var err error
	if util.IsWindows() {
		err = exec.Command(`rundll32`, `url.dll,FileProtocolHandler`, url).Start()
	} else if util.IsMacOS() {
		err = exec.Command(`open`, url).Start()
	} else {
		util.Warnln(util.GetMessage(util.MSG_VISIT_BROWSER_TIPS))
		util.Noteln(url)
		return util.GetMessage(util.MSG_CONFIG_SSO_LOGIN_LINUX_TIPS)
	}
	if err != nil {
		util.Warnln(util.GetMessage(util.MSG_VISIT_BROWSER_TIPS))
		util.Noteln(url)
		return util.GetMessage(util.MSG_CONFIG_SSO_LOGIN_LINUX_TIPS)
	}
	return util.GetMessage(util.MSG_CONFIG_SSO_LOGIN_TIPS)
}

// GetStsTokenBySso 根据accessToken获取或刷新StsToken
func GetStsTokenBySso(c *config.Conf, p *config.Profile) error {
	if p.AuthMode != common.Sso {
		return nil
	}
	if p.SsoAuth == nil || p.SsoAuth.AccessTokenResult == nil {
		return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR, p.ProfileName, util.CliShortName, p.ProfileName))
	}
	if isStsTokenValid(p.SsoAuth.StsToken) {
		return nil
	}
	err := checkAccessTokenExpireAtTime(p)
	if err != nil {
		return err
	}
	var at []byte
	if at, err = p.GetAccessToken(); err != nil {
		return util.UseTagError(err)
	}
	if p.SsoAuth.AccountId == util.NullString {
		if p.SsoParam == nil || p.SsoParam.AccountName == util.NullString {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR,
				p.ProfileName, util.CliShortName, p.ProfileName))
		}
		if err = getAccountId(p, string(at)); err != nil {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_SSO_PARAM_WRONG_ERROR,
				p.ProfileName, "AccountName", p.SsoParam.AccountName))
		}
	}
	if p.SsoAuth.AgencyUrn == util.NullString {
		if p.SsoParam == nil || p.SsoParam.PermissionSetName == util.NullString {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR,
				p.ProfileName, util.CliShortName, p.ProfileName))
		}
		if err = getAgencyUrn(p, string(at), p.SsoAuth.AccountId); err != nil {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_SSO_PARAM_WRONG_ERROR,
				p.ProfileName, "PermissionSetName", p.SsoParam.PermissionSetName))
		}
	}
	if err = getStsTokenAndAssignment(p, string(at)); err != nil {
		return err
	}
	util.ClearByteMemory(at)
	if err = c.Configuration.ModifyAndSaveProfile(*p); err != nil {
		util.DebugAndLog(fmt.Sprintf("Record the sso auth message to profile %s failed.", p.ProfileName))
	}
	return nil
}

func checkAccessTokenExpireAtTime(p *config.Profile) error {
	expireAtTime, err := strconv.ParseInt(p.SsoAuth.AccessTokenResult.ExpiresAt, 10, 64)
	if err != nil {
		return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR,
			p.ProfileName, util.CliShortName, p.ProfileName))
	}
	if expireAtTime-time.Now().Unix() < 60 {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_SSO_LOGIN_EXPIRED_ERROR,
			util.CliShortName, p.ProfileName))
	}
	return nil
}

func isStsTokenValid(stsToken *config.StsToken) bool {
	if stsToken == nil || stsToken.AccessKeyId == util.NullString ||
		stsToken.SecretAccessKey == util.NullString || stsToken.SecurityToken == util.NullString {
		return false
	}
	expireAtTime, err := strconv.ParseInt(stsToken.ExpiresAt, 10, 64)
	return err == nil && expireAtTime > time.Now().Unix()
}

// 根据accessToken获取临时AKSK并赋值给p.SsoAuth.StsToken
func getStsTokenAndAssignment(p *config.Profile, at string) error {
	stsTokenMap, err := sendRequestForStsToken(at, p.SsoAuth.AccountId, p.SsoAuth.AgencyUrn)
	if err != nil {
		return err
	}
	aki, ok := stsTokenMap["access_key_id"].(string)
	if !ok || aki == util.NullString {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no access_key_id."))
	}
	sa, ok := stsTokenMap["secret_access_key"].(string)
	if !ok || sa == util.NullString {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no secret_access_key."))
	}
	st, ok := stsTokenMap["session_token"].(string)
	if !ok || st == util.NullString {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no session_token."))
	}
	et, ok := stsTokenMap["expiration"].(float64)
	if !ok || et == 0 {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no expiration."))
	}
	err = p.SetStsToken([]byte(aki), []byte(sa), []byte(st), strconv.FormatInt(int64(et), 10))
	util.ClearByteMemory([]byte(aki), []byte(sa), []byte(st))
	return err
}

// identityCenter为region级服务，替换oidc.%s.myhuaweicloud.com中的变量为region值
func buildSsoEndpointWithRegion(region string) {
	identityCenterRegionUrl = fmt.Sprintf(identityCenterUrl, region)
}
