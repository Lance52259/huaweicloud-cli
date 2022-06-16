// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "testing"
    "time"
)

func TestIsConnectError(t *testing.T) {
    statusCode := 401
    assert.False(t, isConnectError(statusCode))

    statusCode = 503
    assert.True(t, isConnectError(statusCode))
}

func TestBuildHttpClient(t *testing.T) {
    result, err := BuildHttpClient(true, 3, 4)
    assert.Nil(t, err)
    assert.Equal(t, time.Duration(3), result.Timeout)

    temp := meta.Environment
    meta.Environment = "test"
    result, err = BuildHttpClient(false, 3, 4)
    assert.Nil(t, err)
    assert.Equal(t, time.Duration(3), result.Timeout)
    meta.Environment = temp

    verify := ClientSkipSecureVerify
    ClientSkipSecureVerify = &SkipSecureVerify{command: &Command{isAutoComplete: true}, profileParam: &meta.UserParamValue{Value: "testBuild", HasParsed: true}}
    result, err = BuildHttpClient(true, 3, 4)
    assert.NotNil(t, err)
    ClientSkipSecureVerify = verify
}

func TestSetProfileForCommandByParam(t *testing.T) {
    ClientSkipSecureVerify = &SkipSecureVerify{command: &Command{}}
    flag, err := setProfileForCommandByParam()
    assert.NotNil(t, err)
    assert.True(t, flag)

    ClientSkipSecureVerify.cliProfileParam = &meta.UserParamValue{Value: "test", HasParsed: true}
    flag, err = setProfileForCommandByParam()
    assert.NotNil(t, err)
    assert.False(t, flag)

    paramMap := meta.UserParams{
        config.ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
        config.AccessKey:    &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true},
        config.SecretKey:    &meta.UserParamValue{Value: "TESTSECRETACCESSKEYIDXXX01", HasParsed: true},
    }
    // 创建只有一个default profile的configuration，然后删除default profile,再判断configuration是否删除
    isSetErr, err := config.Set(paramMap)
    assert.Nil(t, err)
    assert.False(t, isSetErr)
    flag, err = setProfileForCommandByParam()
    assert.Nil(t, err)
    assert.False(t, flag)

    deleteMap := meta.UserParams{config.ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true}}
    config.Delete(deleteMap)
    tempConfig, err := config.GetConfiguration()
    assert.NotNilf(t, err, "error message %s", err)
    assert.Equal(t, config.Configuration{}, tempConfig)
    ClientSkipSecureVerify.cliProfileParam = nil
    flag, err = setProfileForCommandByParam()
    assert.NotNil(t, err)
    assert.True(t, flag)
}

func TestGetMaskingIpData(t *testing.T) {
    message := `Get "https://test.endpoint/cli/latest/version.txt": dial tcp 127.0.0.1:443: i/o timeout`
    data := getMaskingIpData(message)
    assert.Equal(t, `Get "https://test.endpoint/cli/latest/version.txt": dial tcp *.*.*.*:443: i/o timeout`, data)

    message = `Get "https://test.endpoint/cli/latest/version.txt": dial tcp 127.0.1:443: i/o timeout`
    data = getMaskingIpData(message)
    assert.Equal(t, `Get "https://test.endpoint/cli/latest/version.txt": dial tcp 127.0.1:443: i/o timeout`, data)

    message = `Get "https://test.endpoint/cli/latest/version.txt": dial tcp 127.0.0.1: i/o timeout`
    data = getMaskingIpData(message)
    assert.Equal(t, `Get "https://test.endpoint/cli/latest/version.txt": dial tcp *.*.*.*: i/o timeout`, data)

    message = `Get "https://test.endpoint/v4/products?online_cli=true": Proxy Authentication Required`
    data = getMaskingIpData(message)
    assert.Equal(t, `Get "https://test.endpoint/v4/products?online_cli=true": Proxy Authentication Required`, data)

    message = `Get "https://test.endpoint/cli/latest/version.txt": dial tcp 0:0:0:0:0:0:0:1:443: i/o timeout`
    data = getMaskingIpData(message)
    assert.Equal(t, `Get "https://test.endpoint/cli/latest/version.txt": dial tcp *:*:*:*:*:*:*:*:443: i/o timeout`, data)
}

func TestVerificationSkipSecureVerify(t *testing.T) {
    ClientSkipSecureVerify = &SkipSecureVerify{}
    flag, err := verificationSkipSecureVerify()
    assert.Nil(t, err)
    assert.True(t, flag)

    ClientSkipSecureVerify.command = &Command{isAutoComplete: true}
    ClientSkipSecureVerify.isHandled = true
    flag, err = verificationSkipSecureVerify()
    assert.Nil(t, err)
    assert.False(t, flag)

    ClientSkipSecureVerify.isHandled = false
    flag, err = verificationSkipSecureVerify()
    assert.True(t, ClientSkipSecureVerify.isHandled)
    assert.Nil(t, err)
    assert.True(t, flag)

    ClientSkipSecureVerify.isHandled = false
    ClientSkipSecureVerify.cliProfileParam = &meta.UserParamValue{Value: "noProfile", HasParsed: true}
    flag, err = verificationSkipSecureVerify()
    assert.True(t, ClientSkipSecureVerify.isHandled)
    assert.EqualError(t, err, "[USE_ERROR]配置文件不存在,请您执行`"+util.CliShortName+" configure init`初始化配置")
    assert.False(t, flag)

    ClientSkipSecureVerify.command.customProfile = &config.Profile{SkipSecureVerify: util.TrueStr}
    ClientSkipSecureVerify.isHandled = false
    flag, err = verificationSkipSecureVerify()
    assert.True(t, ClientSkipSecureVerify.isHandled)
    assert.Nil(t, err)
    assert.True(t, flag)

    ClientSkipSecureVerify.isHandled = false
    ClientSkipSecureVerify.skipSecureVerifyParam = &meta.UserParamValue{Value: util.FalseStr, HasParsed: true}
    flag, err = verificationSkipSecureVerify()
    assert.True(t, ClientSkipSecureVerify.isHandled)
    assert.Nil(t, err)
    assert.False(t, flag)

    ClientSkipSecureVerify.isHandled = false
    ClientSkipSecureVerify.skipSecureVerifyParam.Value = util.TrueStr
    flag, err = verificationSkipSecureVerify()
    assert.True(t, ClientSkipSecureVerify.isHandled)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessage(util.MSG_INVALID_PARAMETER)).Error())
    assert.False(t, flag)
}

func TestPromptProfilePriority(t *testing.T) {
    ClientSkipSecureVerify = &SkipSecureVerify{
        cliProfileParam: &meta.UserParamValue{Value: "test"},
        profileParam:    &meta.UserParamValue{ParamType: meta.SysAndApiTypeParam},
    }
    promptProfilePriority()
    assert.Equal(t, meta.ApiTypeParam, ClientSkipSecureVerify.profileParam.ParamType)
}

func TestGetUserAgentValue(t *testing.T) {
    meta.Environment = meta.G42GammaEnvironment
    userAgent := getUserAgentValue()
    assert.Equal(t, "G42Cloud-CLI/0.1", userAgent)
    meta.Environment = meta.BetaEnvironment
    err := os.Setenv("STACK", "cloudshell")
    assert.Nil(t, err)
    if err == nil {
        userAgent = getUserAgentValue()
        assert.Equal(t, "CloudShell-CLI/0.1", userAgent)
        err = os.Unsetenv("STACK")
        assert.Nil(t, err)
    }
    userAgent = getUserAgentValue()
    assert.Equal(t, "HCloud-CLI/0.1", userAgent)
}
