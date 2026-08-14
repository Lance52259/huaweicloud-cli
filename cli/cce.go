// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package cli

import (
	"strings"

	"hwcloudcli/cce"
	cceCommand "hwcloudcli/cce/command"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func handleCceCommand(ctx *model.Context, inputParams common.InputParams, inputCmd []string) {
	if commandHasAuthOrHelp(inputParams) {
		cceCmd := removeCliParam(inputCmd)
		cceCmd, envs := extractCredToEnv(cceCmd)
		cce.RunWithEnvs(cceCmd[2:], envs)
		return
	}

	// 获取当前配置文件
	if err := ctx.Command.SetCustomProfile(inputParams); err != nil {
		util.Errorln(err)
		return
	}
	regionValue := &common.InputParam{Value: getRegionValue(ctx, inputParams)}
	if regionValue.Value == util.NullString {
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIPS)))
		return
	}
	// cce的命令需要project id
	handleProjectId(ctx, inputParams)
	if err := setProfile(ctx, regionValue); err != nil {
		util.Errorln(err)
		return
	}
	ak, sk, st, err := getAkSkFromProfileBytes(ctx.Command.Profile)
	if err != nil {
		util.Errorln(err)
		return
	}
	defer util.ClearByteMemory(ak, sk, st)

	cceCmd := removeCliParam(inputCmd)
	if _, ok := inputParams["region"]; !ok {
		cceCmd = append(cceCmd, "--region="+regionValue.Value)
	}
	if _, ok := inputParams["project-id"]; !ok {
		cceCmd = append(cceCmd, "--project-id="+ctx.Command.Profile.ProjectId)
	}
	envs := map[string][]byte{
		cce.EnvAccessKey:     ak,
		cce.EnvSecretKey:     sk,
		cce.EnvSecurityToken: st,
	}
	cce.RunWithEnvs(cceCmd[2:], envs)
}

func isCceSupportCommand(inputCmd []string) bool {
	if !util.IsElemInSlice(util.Station, util.SupportCceCommandStation) {
		return false
	}
	if len(inputCmd) < 3 {
		return false
	}
	if !strings.EqualFold(inputCmd[1], model.CceOperate) {
		return false
	}
	commandMap := cceCommand.GetRegisteredCommand()
	_, ok := commandMap[inputCmd[2]]
	return ok
}

func getCceOperate() []string {
	commandMap := cceCommand.GetRegisteredCommand()
	operateList := make([]string, 0, len(commandMap))
	for operate := range commandMap {
		operateList = append(operateList, operate)
	}
	return operateList
}

func removeCliParam(inputCmd []string) []string {
	var cceParams []string
	needRemoveParams := []string{"--cli-profile=", "--profile=", "--cli-region=", "--debug"}
	for _, param := range inputCmd {
		skip := false
		for _, needRemoveParam := range needRemoveParams {
			if strings.HasPrefix(param, needRemoveParam) {
				skip = true
				break
			}
		}
		if !skip {
			cceParams = append(cceParams, param)
		}
	}
	return cceParams
}

func getRegionValue(ctx *model.Context, inputParams common.InputParams) string {
	regionValue, containsRegion := inputParams[config.RegionOldParam]
	if containsRegion {
		ctx.Command.Conf.CustomProfile.Region = regionValue.Value
		return regionValue.Value
	}
	regionValue, containsRegion = inputParams[config.RegionParam]
	if containsRegion {
		ctx.Command.Conf.CustomProfile.Region = regionValue.Value
		return regionValue.Value
	}
	return ctx.Command.Conf.CustomProfile.Region
}

func handleProjectId(ctx *model.Context, inputParams common.InputParams) {
	ctx.Command.HasProjectIdParam = true
	projectIdValue, containsProjectId := inputParams[config.ProjectIdOldParam]
	if containsProjectId {
		ctx.AuthParams[config.ProjectIdOldParam] = projectIdValue
	}
}

func commandHasAuthOrHelp(inputParams common.InputParams) bool {
	if _, ok := inputParams["ak"]; ok {
		return true
	}
	if _, ok := inputParams["sk"]; ok {
		return true
	}
	if _, ok := inputParams["security-token"]; ok {
		return true
	}
	if _, ok := inputParams["--help"]; ok {
		return true
	}
	return false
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
			return err
		}
	}
	if ctx.Command.HasDomainIdParam || config.IsGlobalService {
		domainIdKey, domainIdValue := config.GetReservedParamValue(ctx.AuthParams, config.DomainIdOldParam)
		if domainIdKey != util.NullString {
			ctx.DomainIdParam = domainIdValue
			if err = ctx.Command.Profile.SetDomainId(domainIdKey, domainIdValue.
				Value); err != nil {
				return err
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

func getInputProjectId(ctx *model.Context) (systemProjectIdKey string, systemProjectIdValue string, err error) {
	// 从jsonInput获取project_id,project-id
	systemProjectIdKey, systemProjectIdValue = getJsonInputProjectId(ctx)
	if systemProjectIdKey != util.NullString {
		if systemProjectIdValue == util.NullString {
			err = util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, systemProjectIdKey))
			return
		}
		if err = executionWhenCustomInJsonInput(ctx, systemProjectIdValue, false); err != nil {
			err = util.UseTagError(err)
			return
		}
		ctx.PathParams[model.ApiParamProjectId] = &common.InputParam{Value: systemProjectIdValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
		ctx.ProjectIdParam = &common.InputParam{Value: systemProjectIdValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return
	}
	// 从命令行获取project_id,cli-project-id,project-id
	inputProjectId, ok := ctx.AuthParams[model.ApiParamProjectId]
	if ctx.Command.HasProjectIdParam && ok {
		ctx.ProjectIdParam = inputProjectId
		systemProjectIdKey = model.ApiParamProjectId
		systemProjectIdValue = inputProjectId.Value
		return
	}
	projectIdKey, projectIdValue := config.GetReservedParamValue(ctx.AuthParams, config.ProjectIdOldParam)
	if projectIdKey != util.NullString {
		ctx.ProjectIdParam = projectIdValue
		systemProjectIdKey = projectIdKey
		systemProjectIdValue = projectIdValue.Value
		return
	}
	return
}

func getAkSkFromProfileBytes(profile *config.Profile) ([]byte, []byte, []byte, error) {
	if err := profile.IsValid(); err != nil {
		return nil, nil, nil, err
	}
	if profile.AuthMode == common.Sso {
		return profile.GetStsToken()
	} else if profile.AuthMode == common.AkSk {
		return profile.GetAKSKSecToken()
	} else if profile.AuthMode == common.AssumeRole {
		return profile.GetAKSKSecToken()
	}
	return nil, nil, nil, util.UseTagError(
		util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, string(profile.AuthMode),
			util.BracketJoined(config.GetShowModeList())))
}

func extractCredToEnv(cmd []string) ([]string, map[string][]byte) {
	var result []string
	envs := make(map[string][]byte)
	skipNext := false
	for i, arg := range cmd {
		if skipNext {
			skipNext = false
			continue
		}
		switch {
		case strings.HasPrefix(arg, "--ak="):
			envs[cce.EnvAccessKey] = []byte(strings.TrimPrefix(arg, "--ak="))
		case arg == "--ak" && i+1 < len(cmd):
			envs[cce.EnvAccessKey] = []byte(cmd[i+1])
			skipNext = true
		case strings.HasPrefix(arg, "--sk="):
			envs[cce.EnvSecretKey] = []byte(strings.TrimPrefix(arg, "--sk="))
		case arg == "--sk" && i+1 < len(cmd):
			envs[cce.EnvSecretKey] = []byte(cmd[i+1])
			skipNext = true
		case strings.HasPrefix(arg, "--security-token="):
			envs[cce.EnvSecurityToken] = []byte(strings.TrimPrefix(arg, "--security-token="))
		case arg == "--security-token" && i+1 < len(cmd):
			envs[cce.EnvSecurityToken] = []byte(cmd[i+1])
			skipNext = true
		default:
			result = append(result, arg)
		}
	}
	return result, envs
}
