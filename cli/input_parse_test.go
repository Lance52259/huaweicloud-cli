// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

func TestSplitInteractiveInput(t *testing.T) {
	result, err := splitInteractiveInput(util.CliShortName + util.SpaceStr + "\"\"" + model.ConfigureOperate + util.SpaceStr + config.ListOperation)
	assert.Nil(t, err)
	assert.Equal(t, []string{util.CliShortName, model.ConfigureOperate, config.ListOperation}, result)

	result, err = splitInteractiveInput("  \\" + "\ttestA   \ttestB  " + `'testC' "testD  "`)
	assert.Nil(t, err)
	assert.Equal(t, []string{"\ttestA", "testB", "testC", "testD  "}, result)

	result, err = splitInteractiveInput(`'test'` + "  \"\\\n\"")
	assert.Nil(t, err)
	assert.Equal(t, []string{"test", "\n"}, result)

	result, err = splitInteractiveInput("te\"\"''\\stA # this is a test case \n testB")
	assert.Nil(t, err)
	assert.Equal(t, []string{"testA", "#", "this", "is", "a", "test", "case", "testB"}, result)

	result, err = splitInteractiveInput("'testA # this is a test case \n testB'")
	assert.Nil(t, err)
	assert.Equal(t, []string{"testA # this is a test case \n testB"}, result)

	_, err = splitInteractiveInput("\"")
	assert.NotNil(t, err)
	if err != nil {
		assert.EqualError(t, err, "EOF found when expecting closing quote")
	}

	_, err = splitInteractiveInput("\\")
	assert.NotNil(t, err)
	if err != nil {
		assert.EqualError(t, err, "EOF found after escape character")
	}

	_, err = splitInteractiveInput("'t")
	assert.NotNil(t, err)
	if err != nil {
		assert.EqualError(t, err, "EOF found when expecting closing quote")
	}

	_, err = splitInteractiveInput("\"\\")
	assert.NotNil(t, err)
	if err != nil {
		assert.EqualError(t, err, "EOF found after escape character")
	}
}
