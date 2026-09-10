// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func TestIsHcopenSupportCommand(t *testing.T) {
	originalStation := util.Station
	defer func() { util.Station = originalStation }()

	inputCmd := []string{util.CliName, model.HcopenOperate, "roadmap", "list"}
	assert.True(t, isHcopenSupportCommand(inputCmd))

	inputCmd = []string{util.CliName, model.HcopenOperate}
	assert.True(t, isHcopenSupportCommand(inputCmd))

	inputCmd = []string{util.CliName, "ecs"}
	assert.False(t, isHcopenSupportCommand(inputCmd))

	inputCmd = []string{util.CliName}
	assert.False(t, isHcopenSupportCommand(inputCmd))

	assert.False(t, isHcopenSupportCommand([]string{}))
	assert.False(t, isHcopenSupportCommand(nil))

	util.Station = "g42"
	assert.False(t, isHcopenSupportCommand([]string{util.CliName, model.HcopenOperate, "roadmap"}))
}

func TestGetHcopenOperate(t *testing.T) {
	ops := getHcopenOperate()
	assert.Len(t, ops, 3)
	assert.Contains(t, ops, "roadmap")
	assert.Contains(t, ops, "icon")
	assert.Contains(t, ops, "template")
}

func TestRemoveHcopenCliParam(t *testing.T) {
	input := []string{"roadmap", "list", "--cli-profile=default", "--cli-region=cn-north-1", "--json", "--debug"}
	result := removeHcopenCliParam(input)
	assert.Equal(t, []string{"roadmap", "list", "--json"}, result)

	assert.Nil(t, removeHcopenCliParam([]string{}))
	assert.Nil(t, removeHcopenCliParam(nil))
}

func TestRemoveHcopenCliParamAllFlags(t *testing.T) {
	input := []string{
		"icon", "download", "open-capability",
		"--cli-profile=default", "--profile=dev",
		"--cli-region=cn-north-1", "--region=cn-south-1",
		"--cli-project-id=xxx", "--project-id=yyy",
		"--cli-domain-id=ddd", "--domain-id=eee",
		"--cli-domain=dom", "--domain=dom2",
		"--cli-access-key=ak", "--access-key=ak2",
		"--cli-secret-key=sk", "--secret-key=sk2",
		"--cli-security-token=st", "--security-token=st2",
		"--cli-mode=AKSK", "--mode=Sts",
		"--cli-lang=zh", "--lang=en",
		"--cli-output=json", "--cli-query=items",
		"--cli-output-rows=items", "--output-rows=items",
		"--cli-output-cols=id", "--output-cols=id",
		"--cli-output-num=true", "--output-num=false",
		"--cli-custom=true", "--custom=false",
		"--cli-custom-key=k", "--custom-key=k2",
		"--cli-endpoint=ep", "--cli-offline",
		"--cli-jsonInput={}", "--jsonInput={}",
		"--cli-json-filter=.", "--json-filter=.",
		"--cli-waiter=w", "--cli-connect-timeout=5",
		"--connect-timeout=10", "--cli-read-timeout=5",
		"--read-timeout=10", "--cli-retry-count=3",
		"--retry-count=5", "--cli-username=u",
		"--username=u2", "--cli-password=p",
		"--password=p2", "--cli-x-auth-token=t",
		"--X-Auth-Token=t2", "--cli-auth-type=token",
		"--cli-warning=true", "--cli-x-project-id=pid",
		"--cli-agree-privacy-statement=true", "--cli-auth-encrypt=true",
		"--cli-skip-secure-verify=true", "--cli-agency-domain-id=agid",
		"--cli-agency-domain-name=agname", "--cli-agency-name=agency",
		"--cli-source-profile=src", "--cli-sso-start-url=url",
		"--cli-sso-region=cn-north-1", "--cli-sso-account-name=acct",
		"--cli-sso-permission-set-name=perm", "--cli-operate=list",
		"--debug", "--dryrun", "-y",
		"--out", "/tmp/test.svg",
	}
	result := removeHcopenCliParam(input)
	assert.Equal(t, []string{"icon", "download", "open-capability", "--out", "/tmp/test.svg"}, result)
}
