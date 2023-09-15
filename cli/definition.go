// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"github.com/c-bata/go-prompt"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
)

const (
	meetingServer          = "Meeting"
	getAccountTokenApi     = "KeystoneCreateUserTokenByPassword/v3"
	exchangeTokenApi       = "KeystoneCreateScopedToken/v3"
	getAgTokenApi          = "KeystoneCreateAgencyToken/v3"
	HeaderXDomainId        = "X-Domain-Id"
	HeaderXProjectId       = "X-Project-Id"
	maxWaitLoop            = 60 // 5 * 60,  300 seconds, almost 5 minutes
	itemInitIndex          = "1"
	objectParamPlaceholder = "key"
	apiParamDomainId       = "domain_id"
	promptDefaultMaxNum    = 10
	maxParamPrintCount     = 10
	iotdaBasicRegexp       = "^[a-z][a-z0-9-]+(\\.[a-z]{2,}-[a-z]+-\\d{1,2})?\\.(my)?(huaweicloud|myhwclouds).(com|cn)"
)

var (
	ecsAgencyAKSKUrl string
	defaultIamHost   string
	iamApiHost       []string
	consoleUrl       string
)

const (
	service model.CmdType = "SERVICE"
)

var (
	hiddenParams         = []string{config.XAuthToken, model.HeaderAuthorization, model.HeaderDate, util.HeaderContentType}
	denyAkSkHiddenParams = []string{config.XAuthToken, model.HeaderDate, util.HeaderContentType}
	denyAkSkService      = []string{meetingServer}
	reqAuthHeader        = []string{config.XAuthToken, util.HeaderAuth, util.HeaderSecurityToken}
	commonOptionsForHelp = []string{util.Help, util.Debug, config.Interactive}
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

type wrapper struct {
	value interface{} // 保留处理后的参数值，便于body结构体清洗原本用于占位的模板数据
}

type errorSolutions struct {
	source           string
	solName          string
	productShortName string
	totalSolLen      int
	filteredSols     []interface{}
}
