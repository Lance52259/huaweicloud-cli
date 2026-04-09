// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package cli

import (
	"github.com/c-bata/go-prompt"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
)

const (
	getAccountTokenApi     = "KeystoneCreateUserTokenByPassword/v3"
	exchangeTokenApi       = "KeystoneCreateScopedToken/v3"
	getAgTokenApi          = "KeystoneCreateAgencyToken/v3"
	getAssumeRoleAKSKApi   = "CreateTemporaryAccessKeyByAgency/v3"
	HeaderXDomainId        = "X-Domain-Id"
	HeaderXProjectId       = "X-Project-Id"
	itemInitIndex          = "1"
	objectParamPlaceholder = "key"
	apiParamDomainId       = "domain_id"
	promptDefaultMaxNum    = 10
	maxParamPrintCount     = 10
)

var (
	ecsAgencyAKSKUrl string
	defaultIamHost   string
	iamApiHost       []string
	consoleUrl       string
)

var (
	reqAuthHeader        = []string{config.XAuthTokenOldParam, util.HeaderAuth, util.HeaderSecurityToken}
	commonOptionsForHelp = []string{util.Help, util.Debug, config.Interactive}
	// 需匿名处理的参数
	anonymousParams = []string{config.XAuthTokenParam, config.PasswordParam, config.AccessKeyParam,
		config.SecretKeyParam, config.SecurityTokenParam}
)

var (
	cmdOperations = map[string]func(ctx *model.Context){
		model.VersionOperate:      system.ShowVersion,
		model.UpdateOperate:       system.UpdateCli,
		model.MetaOperate:         system.OperatorMeta,
		model.ConfigureOperate:    system.DoConfigureCmd,
		model.AutoCompleteOperate: system.DoAutoCompleteCmd,
		model.LogOperate:          system.DoLogCmd,
		model.TemplateOperate:     system.DoTemplate,
	}

	systemOperationSuggests = map[string]func() []prompt.Suggest{
		model.ConfigureOperate:    buildConfigureOperateSuggests,
		model.AutoCompleteOperate: buildAutoCompleteOperateSuggests,
		model.LogOperate:          buildLogOperateMap,
		model.TemplateOperate:     buildTemplateOperateSuggests,
		model.MetaOperate:         buildMetaOperateSuggests,
	}
)

var (
	// obs ShareConsole的URL
	obsShareConsole string
	// obs AES的共享密钥前缀
	obsAesShareKeyPrefix string
	// obs AES的共享iv
	obsAesShareIv string
)
