// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

func TestParamTypeIsItem(t *testing.T) {
	assert.False(t, ParamTypeIsItem(util.NullString))
	assert.False(t, ParamTypeIsItem("test"))
	assert.True(t, ParamTypeIsItem(string(ArrayType)))
	assert.True(t, ParamTypeIsItem(string(ArrayTempType)))
	assert.True(t, ParamTypeIsItem(string(arrayFloatType)))
	assert.True(t, ParamTypeIsItem(fmt.Sprintf(string(ArrayTempType), StringType)))
}

func TestCheckIsParamObject(t *testing.T) {
	paramMach, containsParamObject := CheckIsParamObject("aa", "bb")
	assert.False(t, paramMach)
	assert.False(t, containsParamObject)
	paramMach, containsParamObject = CheckIsParamObject(util.ParamObject, "bb")
	assert.True(t, paramMach)
	assert.True(t, containsParamObject)
	paramMach, containsParamObject = CheckIsParamObject("aa.[N].{*}.bb", "aa.[N].aa.bb")
	assert.True(t, paramMach)
	assert.True(t, containsParamObject)
	paramMach, containsParamObject = CheckIsParamObject("aa.[N].aa.bb", "aa.[N].cc.bb")
	assert.False(t, paramMach)
	assert.False(t, containsParamObject)
}

func TestReplaceDigits(t *testing.T) {
	srcParam := "server.nics.2.subnet_id"
	dstParam := replaceDigits(srcParam)
	assert.Equal(t, "server.nics.[N].subnet_id", dstParam)

	srcParam = "servers.nics.1.grouip.2.id"
	dstParam = replaceDigits(srcParam)
	assert.Equal(t, "servers.nics.[N].grouip.[N].id", dstParam)

	srcParam = "server.root_volume.extendparam.resourceSpecCode"
	dstParam = replaceDigits(srcParam)
	assert.Equal(t, "server.root_volume.extendparam.resourceSpecCode", dstParam)
}

func TestGetSystemCommandCustomProfile(t *testing.T) {
	userParams := meta.UserParams{
		config.ProfileFieldWithCli: &meta.UserParamValue{Value: "GetSystemCommandCustomProfile"},
		config.ProfileField:        &meta.UserParamValue{Value: "testGetSystemCommandCustomProfile"},
	}
	command := InitCommand()
	command.Conf.ConfigureErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	err := command.GetSystemCommandCustomProfile(userParams)
	assert.NotNil(t, err)
	assert.Len(t, userParams, 1)
}
