// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package cli

import (
	"strings"

	"hwcloudcli/hcopen"
	hcopenCommand "hwcloudcli/hcopen/command"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func handleHcopenCommand(inputCmd []string) {
	hcopenArgs := removeHcopenCliParam(inputCmd[2:])
	hcopen.Run(hcopenArgs)
}

func isHcopenSupportCommand(inputCmd []string) bool {
	if !util.IsElemInSlice(util.Station, util.SupportHcopenCommandStation) {
		return false
	}
	if len(inputCmd) < 2 {
		return false
	}
	return strings.EqualFold(inputCmd[1], model.HcopenOperate)
}

// IsHcopenCommand 判断是否为hcopen命令（导出接口，供main.go早期路由使用）
func IsHcopenCommand(inputCmd []string) bool {
	return isHcopenSupportCommand(inputCmd)
}

// RunHcopenCommand 执行hcopen命令（导出接口，供main.go早期路由使用）
func RunHcopenCommand(inputCmd []string) {
	handleHcopenCommand(inputCmd)
}

func getHcopenOperate() []string {
	return hcopenCommand.RegisteredGroups()
}

func removeHcopenCliParam(inputCmd []string) []string {
	var result []string
	needRemovePrefixes := []string{
		"--cli-profile=", "--profile=",
		"--cli-region=", "--region=",
		"--cli-project-id=", "--project-id=",
		"--cli-domain-id=", "--domain-id=",
		"--cli-domain=", "--domain=",
		"--cli-access-key=", "--access-key=",
		"--cli-secret-key=", "--secret-key=",
		"--cli-security-token=", "--security-token=",
		"--cli-mode=", "--mode=",
		"--cli-lang=", "--lang=",
		"--cli-output=", "--cli-query=",
		"--cli-output-rows=", "--output-rows=",
		"--cli-output-cols=", "--output-cols=",
		"--cli-output-num=", "--output-num=",
		"--cli-custom=", "--custom=",
		"--cli-custom-key=", "--custom-key=",
		"--cli-endpoint=", "--cli-offline",
		"--cli-jsonInput=", "--jsonInput=",
		"--cli-json-filter=", "--json-filter=",
		"--cli-waiter=", "--cli-connect-timeout=",
		"--connect-timeout=", "--cli-read-timeout=",
		"--read-timeout=", "--cli-retry-count=",
		"--retry-count=", "--cli-username=",
		"--username=", "--cli-password=",
		"--password=", "--cli-x-auth-token=",
		"--X-Auth-Token=", "--cli-auth-type=",
		"--cli-warning=", "--cli-x-project-id=",
		"--cli-agree-privacy-statement=", "--cli-auth-encrypt=",
		"--cli-skip-secure-verify=", "--cli-agency-domain-id=",
		"--cli-agency-domain-name=", "--cli-agency-name=",
		"--cli-source-profile=", "--cli-sso-start-url=",
		"--cli-sso-region=", "--cli-sso-account-name=",
		"--cli-sso-permission-set-name=", "--cli-operate=",
		"--debug", "--dryrun", "-y",
	}
	for _, param := range inputCmd {
		skip := false
		for _, prefix := range needRemovePrefixes {
			if strings.HasPrefix(param, prefix) {
				skip = true
				break
			}
		}
		if !skip {
			result = append(result, param)
		}
	}
	return result
}
