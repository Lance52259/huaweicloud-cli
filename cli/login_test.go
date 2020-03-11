package cli

import (
	"github.com/stretchr/testify/assert"
	"sort"
	"testing"
)

func TestIsContainProject(t *testing.T) {
     cmd := []string {"hcloud", "login", "--project=xxx"}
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

func TestCheckLoginParam(t *testing.T) {
    err := checkLoginParam("", nil)
    assert.Equal(t, "param error", err.Error())

    paramMap := make(map[string]string)
    paramMap["region"] = "xxx"
	err = checkLoginParam("test", paramMap)
	assert.Equal(t, "test is invalid param", err.Error())

	err = checkLoginParam("domain", paramMap)
	assert.Equal(t, "domain must input", err.Error())

	err = checkLoginParam("region", paramMap)
	assert.Equal(t, nil, err)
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

func TestBuildLoginParam(t *testing.T) {
	input := []string{"hcloud", "login", "--username=xxx", "--password=xxx", "--domain=xxx", "--region=xxx"}

	paramSlice := buildLoginParam(input)
	expect := []string{"hcloud", "iam", "CreateUserToken", "--auth.identity.methods=password", "--auth.identity.password.user.name=xxx",
		"--auth.identity.password.user.password=xxx", "--auth.identity.password.user.domain.name=xxx", "--auth.scope.domain.name=xxx", "--region=xxx"}

	sort.Strings(paramSlice)
	sort.Strings(expect)
	assert.Equal(t, expect, paramSlice)
}

func TestIsTokenExpired(t *testing.T) {
    result := isTokenExpired("2020-03-06T00:44:07.008000Z")

    assert.Equal(t, true, result)
}