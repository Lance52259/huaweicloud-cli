// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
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
