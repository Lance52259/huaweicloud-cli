// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestGetMessageWithOneParam(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap["profile"] = "default"
    mesg := GetMessageWithOneParam(MSG_CONFIG_PROFILE_DELETE_SUCCESS, paramMap["profile"])
    assert.Equal(t, "删除配置成功:default", mesg)
    Language = LangEn
    mesg = GetMessageWithOneParam(MSG_CONFIG_PROFILE_DELETE_SUCCESS, paramMap["profile"])
    assert.Equal(t, "Deleting the configuration of default succeeded.", mesg)
    Language = LangCn
}
