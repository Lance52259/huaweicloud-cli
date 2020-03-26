package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"net/http"
	"sort"
	"testing"
	"hwcloudcli/config"
)

func TestIsContainProject(t *testing.T) {
     cmd := []string {"hcloud", "login", "--project-id=xxx"}
     result := isContainProject(cmd)
     assert.Equal(t, true, result)

	cmd = []string {"hcloud", "login", "--region=xxx"}
	result = isContainProject(cmd)
	assert.Equal(t, false, result)
}

func TestGetParamByFormat(t *testing.T) {
	result := getParamByFormat("region", "xxx")
	assert.Equal(t, "--region=xxx", result)
}

func TestIsDomainToken(t *testing.T) {
	paramMap := make(map[string]string)
	paramMap["scope_domain"] = "xxx"
    result := isDomainToken(true, "domain", paramMap)
    assert.Equal(t, false, result)

	result = isDomainToken(false, "domain", paramMap)
	assert.Equal(t, true, result)

	result = isDomainToken(false, "test", paramMap)
	assert.Equal(t, false, result)

	paramMap["scope_domain"] = ""
	result = isDomainToken(false, "domain", paramMap)
	assert.Equal(t, false, result)

	result = isDomainToken(false, "test", paramMap)
	assert.Equal(t, false, result)
}

func TestBuildUserAuthMap(t *testing.T) {
	expectParamMap := make(map[string]string)
	expectParamMap["username"] = "auth.identity.password.user.name"
	expectParamMap["password"] = "auth.identity.password.user.password"
	expectParamMap["domain"] = "auth.identity.password.user.domain.name"
	expectParamMap[SCOPE_DOMAIN] = "auth.scope.domain.name"
	expectParamMap["region"] = "region"
	expectParamMap[config.PROJECT_ID] = "auth.scope.project.id"

	targetParamMap := make(map[string]string)
	buildUserAuthMap(targetParamMap)
	assert.Equal(t, expectParamMap, targetParamMap)
}

func TestReplaceParam(t *testing.T) {
	var paramSlice []string
	input := []string{"hcloud", "login", "--username=xxx", "--password=xxx", "--domain=xxx", "--region=xxx"}

	paramSlice, err := replaceParam(input, paramSlice)
	expect := []string{"--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
		"--auth.identity.password.user.domain.name=xxx", "--auth.scope.domain.name=xxx", "--region=xxx"}

	assert.Equal(t, nil, err)
	sort.Strings(paramSlice)
	sort.Strings(expect)
	assert.Equal(t, expect, paramSlice)
}

func TestGetUserAuthParam(t *testing.T) {
	input := []string{"hcloud", "ecs", "ListServersDetails", "--offset=1", "--username=xxx", "--password=xxx", "--domain=xxx", "--region=xxx"}

	paramSlice := getUserAuthParam(input)
	expect := []string{"hcloud", "iam", "CreateUserToken", "--auth.identity.methods=password", "--auth.identity.password.user.name=xxx",
		"--auth.identity.password.user.password=xxx", "--auth.identity.password.user.domain.name=xxx", "--auth.scope.domain.name=xxx", "--region=xxx"}

	sort.Strings(paramSlice)
	sort.Strings(expect)
	assert.Equal(t, expect, paramSlice)
}

func TestGetToken(t *testing.T) {
    resp := &http.Response{}
    resp.StatusCode = 401

    token, err := getToken(resp)
    assert.NotNil(t, err)
    assert.Equal(t, "", token)
}

func TestProcessUserAuth(t *testing.T) {
	ctx := &Context{}
	cmd := &Command{}
	def := &meta.ApiDefinition{}

	cmd.definition = def
	ctx.command = cmd
	ctx.inputParams = []string{"hcloud", "ecs", "ListServersDetails", "--offset=1", "--username=xxx", "--password=xxx", "--domain=xxx", "--region=xxx"}
    result, err := processUserAuth(ctx)
    assert.NotNil(t, err)
    assert.Equal(t, "", result)
}

func TestParseUserAuthCommand(t *testing.T) {
	ctx := &Context{}
	commandStr := []string{"hcloud", "iam", "KeystoneCreateUserTokenByPassword", "--auth.identity.methods=password", "--auth.identity.password.user.name=xxx",
		"--auth.identity.password.user.password=xxx", "--auth.identity.password.user.domain.name=xxx", "--auth.scope.domain.name=xxx", "--region=xxx"}
	err := parseUserAuthCommand(ctx, commandStr)
	assert.Nil(t, err)
}