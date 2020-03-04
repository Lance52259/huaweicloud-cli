package cli

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func Test_isContainProject(t *testing.T) {
     cmd := []string {"hcloud", "login", "--project=xxx"}
     result := isContainProject(cmd)
     assert.Equal(t, true, result)

	cmd = []string {"hcloud", "login", "--region=xxx"}
	result = isContainProject(cmd)
	assert.Equal(t, false, result)
}

func Test_getParamByFormat(t *testing.T) {
	result := getParamByFormat("region", "xxx")
	assert.Equal(t, "--region=xxx", result)
}

func Test_isDomainToken(t *testing.T) {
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

func Test_checkLoginParam(t *testing.T) {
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
