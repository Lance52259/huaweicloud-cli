/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
package util

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestDeleteProfileSuccess(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap["profile"] = "default"
    mesg := GetMessageWithOneParam(MSG_CONFIG_PROFILE_DELETE_SUCCESS, "cn", paramMap["profile"])
    assert.Equal(t, "删除配置成功:default", mesg)

    mesg = GetMessageWithOneParam(MSG_CONFIG_PROFILE_DELETE_SUCCESS, "en", paramMap["profile"])
    assert.Equal(t, "Delete cli-profile successfully: default", mesg)
}