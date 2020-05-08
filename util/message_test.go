package util

import (
        "github.com/stretchr/testify/assert"
        "testing"
)

func TestDeleteProfileSuccess(t *testing.T) {
        paramMap := make(map[string]string)
        paramMap["profile"]="default"
        mesg := GetMessage1(MSG_CONFIG_PROFILE_DELETE_SUCCESS,"cn", paramMap["profile"])
        assert.Equal(t, "删除配置成功:default", mesg)

        mesg = GetMessage1(MSG_CONFIG_PROFILE_DELETE_SUCCESS,"en", paramMap["profile"])
        assert.Equal(t, "Delete profile successfully: default", mesg)
}