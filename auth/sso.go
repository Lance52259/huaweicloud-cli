// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package auth

import (
	"errors"
	"fmt"
	"github.com/AlecAivazis/survey/v2"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

func GetSsoAuth(c *config.Conf, paramMap meta.InputParams) {
	if c.GetErr != nil {
		if config.NoConfigExistError(c.GetErr.Error()) {
			if c.Configuration, c.GetErr = config.CreateConfiguration(); c.GetErr != nil {
				util.Errorln(c.GetErr)
				return
			}
		} else {
			util.Errorln(c.GetErr)
			return
		}
	}
	if c.Configuration == nil {
		if c.Configuration, c.GetErr = config.CreateConfiguration(); c.GetErr != nil {
			util.Errorln(c.GetErr)
			return
		}
	}
	p, err := c.BuildSsoProfile(paramMap)
	if err != nil {
		util.Errorln(err)
		return
	}
	buildSsoEndpointWithRegion(p.SsoParam.SsoRegion)
	if err = getSsoToken(p); err != nil {
		util.Errorln(err)
		if err = c.Configuration.ModifyAndSaveProfile(*p); err != nil {
			util.DebugAndLog(fmt.Sprintf("Record sso param message to profile %s failed.", p.ProfileName))
		} else {
			util.Warnln(util.GetMessageWithTwoParam(util.MSG_CONFIG_SSO_LOGIN_FAILED_ERROR, util.CliShortName, p.ProfileName))
		}
	} else {
		if err = c.Configuration.ModifyAndSaveProfile(*p); err != nil {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, err.Error())))
		} else {
			util.Infoln(util.GetMessage(util.MSG_CONFIG_SSO_SUCCESS))
		}
	}
}

// 根据access Token获取STS Token
func getStsToken(p *config.Profile, at string) error {
	accountIds, err := sendRequestForAccountId(at)
	if err != nil {
		return err
	}
	accountIdQue := buildAccountIdQue(accountIds)
	accountIdAnw := struct {
		AccountName string
	}{}

	err = survey.Ask(accountIdQue, &accountIdAnw)
	if err != nil {
		return err
	}
	accountId, ok := accountIds[accountIdAnw.AccountName]
	if !ok {
		return errors.New("no accountId")
	}
	agencyNames, err := sendRequestForAgencyName(at, accountId)
	if err != nil {
		return err
	}

	agencyNameQue := buildAgencyNameQue(agencyNames)
	agencyNameAnw := struct {
		AgencyName string
	}{}

	// 选择账号名称和委托名称
	err = survey.Ask(agencyNameQue, &agencyNameAnw)
	if err != nil {
		return err
	}
	agencyUrn, ok := agencyNames[agencyNameAnw.AgencyName]
	if !ok {
		return errors.New("no agencyUrn")
	}

	p.SsoAuth.AccountId = accountId
	p.SsoAuth.AgencyUrn = agencyUrn
	return getStsTokenAndAssignment(p, at)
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

func buildAgencyNameQue(agencyNames map[string]string) []*survey.Question {
	agencyNameList := make([]string, 0)
	for agencyName := range agencyNames {
		agencyNameList = append(agencyNameList, agencyName)
	}
	return []*survey.Question{
		{
			Name: "agencyName",
			Prompt: &survey.Select{
				Message: "Choose agency name:",
				Options: agencyNameList,
			},
		},
	}
}

func getSsoToken(p *config.Profile) error {
	sa := p.SsoAuth
	var err error
	// STEP 01 获取 ClientId、ClientSecret
	if sa.ClientIdAndSecret, err = sendRequestForClientIdAndSecret(); err != nil {
		return err
	}
	// STEP 02 获取 DeviceCode
	var deviceCode *DeviceCode
	if deviceCode, err = getDeviceCode(sa, p.SsoParam.StartUrl); err != nil {
		return err
	}

	// 跳转页面,进行用户登录
	visitBrowser(deviceCode.VerificationUri)
	var flag bool
	var accessTokenResult *config.AccessTokenResult
	wg := &sync.WaitGroup{}
	wg.Add(1)
	// 用来通知协程结束
	sig := make(chan struct{})
	defer close(sig)
	go util.SpinnerDuringBusy(sig, wg, util.GetMessage(util.MSG_CONFIG_SSO_LOGIN_TIPS))
	// 避免for循环过程中打印过多debug信息，设置DebugMode为false
	tempDebugMode := util.DebugMode
	util.DebugMode = false
	// STEP 03 循环获取access token
	for {
		// 如果已超出DeviceCode的有效时间，则结束循环
		if time.Now().Unix() > deviceCode.ExpireAt {
			err = util.UseTagError(util.GetMessage(util.MSG_CONFIG_SSO_LOGIN_TIMEOUT_ERROR))
			break
		}
		model.SleepRandomTime(2, 5)
		accessTokenResult, flag, err = sendRequestForAccessToken(sa.ClientIdAndSecret, deviceCode.DeviceCode, p.SsoParam.StartUrl)
		if err == nil || !flag {
			break
		}
	}
	// 向通道发送数据，通知spinner停止，并删除等待打印痕迹
	sig <- struct{}{}
	wg.Wait()
	if err != nil {
		return err
	}
	// 将accessToken加密设置给profile
	if err = p.SetEncryptAccessTokenResult(accessTokenResult); err != nil {
		return err
	}
	util.DebugMode = tempDebugMode
	return getStsToken(p, accessTokenResult.AccessToken)
}

// 跳转浏览器进行SSO登录
func visitBrowser(url string) {
	var err error
	if util.IsWindows() {
		err = exec.Command(`cmd`, `/c`, `start`, url).Start()
	} else if util.IsMacOS() {
		err = exec.Command(`open`, url).Start()
	} else {
		util.Warnln(util.GetMessage(util.MSG_VISIT_BROWSER_TIPS))
		util.Noteln(url)
		return
	}
	if err != nil {
		util.Warnln(util.GetMessage(util.MSG_VISIT_BROWSER_TIPS))
		util.Noteln(url)
	}
}

// 根据accessToken重新获取StsToken
func RefreshStsToken(c *config.Conf, p *config.Profile) error {
	if p.AuthMode != meta.Sso {
		return nil
	}
	expireAtTime, err := strconv.ParseInt(p.ExpiresAt, 10, 64)
	if err == nil && expireAtTime > time.Now().Unix() {
		return nil
	}
	if p.SsoAuth == nil || p.SsoAuth.AccessTokenResult == nil {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR, util.CliShortName, p.ProfileName))
	}
	expireAtTime, err = strconv.ParseInt(p.SsoAuth.AccessTokenResult.ExpireAt, 10, 64)
	if err != nil {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR, util.CliShortName, p.ProfileName))
	}
	if expireAtTime-time.Now().Unix() < 60 {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_SSO_LOGIN_EXPIRED_ERROR, util.CliShortName, p.ProfileName))
	}
	util.Warnln(util.GetMessage(util.MSG_REFRESH_AUTHORIZATION_TIPS))
	at, err := p.GetEncryptAccessToken()
	if err != nil {
		return util.UseTagError(err)
	}
	if err = getStsTokenAndAssignment(p, string(at)); err != nil {
		return err
	}
	if err = c.Configuration.ModifyAndSaveProfile(*p); err != nil {
		util.DebugAndLog(fmt.Sprintf("Record the refreshed sso auth message to profile %s failed.", p.ProfileName))
	}
	return nil
}

// 根据accessToken获取临时AKSK并赋值给profile
func getStsTokenAndAssignment(p *config.Profile, at string) error {
	sts, err := sendRequestForStsToken(at, p.SsoAuth.AccountId, p.SsoAuth.AgencyUrn)
	if err != nil {
		return util.UseTagError(err)
	}
	err = p.SetEncryptAkAndSk(config.AccessKeyWithCli, config.SecretKeyWithCli, []byte(sts.AccessKeyId), []byte(sts.SecretAccessKey))
	if err != nil {
		return util.UseTagError(err)
	}
	err = p.SetEncryptSecurityToken(config.SecurityTokenWithCli, []byte(sts.SessionToken))
	if err != nil {
		return util.UseTagError(err)
	}
	p.ExpiresAt = sts.ExpiresAt
	return nil
}

// identityCenter为region级服务，替换oidc.%s.myhuaweicloud.com中的变量为region值
func buildSsoEndpointWithRegion(region string) {
	identityCenterRegionUrl = fmt.Sprintf(identityCenterUrl, region)
}
