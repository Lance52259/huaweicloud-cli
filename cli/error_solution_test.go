// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package cli

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

func TestProcessFailedRespBodyAndErrInfo(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Output = &util.OutputInfo{OutputFormat: "raw", JsonFilterKey: config.JsonFilterOldParam, FilterExpression: util.NullString}
	ctx.Write = write
	processFailedRespBodyAndErrInfo(ctx, "aa")
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "aa")

	inputStr := `{"aaa": {"aaaa": "HWCloudCliTest.05","bbbb": "Requested resources not found."}}`
	ctx.Write.(*bytes.Buffer).Reset()
	processFailedRespBodyAndErrInfo(ctx, inputStr)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "HWCloudCliTest.05")

	inputStr = `{"code":"VPC.2502","message":"404 Not Found\n\nThe resource could not be found.\n\n   "}`
	ctx.Write.(*bytes.Buffer).Reset()
	ctx.Command.Service = "vpc"
	processFailedRespBodyAndErrInfo(ctx, inputStr)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "VPC.2502")

	tempWarnMode := util.WarnMode
	util.WarnMode = false
	ctx.Write.(*bytes.Buffer).Reset()
	processFailedRespBodyAndErrInfo(ctx, inputStr)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "VPC.2502")
	util.WarnMode = tempWarnMode

	inputStr = `{"error": {"error_code": "HWCloudCliTest.05","error_msg": "Requested resources not found."}}`
	ctx.Write.(*bytes.Buffer).Reset()
	ctx.Command.Service = "HWCloudCliTest"
	processFailedRespBodyAndErrInfo(ctx, inputStr)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "HWCloudCliTest.05")

	ctx.Command.Output.FilterExpression = "error.error_code"
	ctx.Write.(*bytes.Buffer).Reset()
	processFailedRespBodyAndErrInfo(ctx, inputStr)
	assert.Equal(t, `"HWCloudCliTest.05"`+util.NewlineSeparator, ctx.Write.(*bytes.Buffer).String())
	write.Reset()

	util.Station = "test"
	ctx.Write.(*bytes.Buffer).Reset()
	ctx.Command.Service = "VPC"
	inputStr = `{"error": {"error_code": "VPC.2502"}}`
	processFailedRespBodyAndErrInfo(ctx, inputStr)
	assert.Equal(t, `"VPC.2502"`+util.NewlineSeparator, ctx.Write.(*bytes.Buffer).String())
	write.Reset()
	util.Station = "cn"
}

func TestNeedAddProductParamInRequest(t *testing.T) {
	assert.False(t, needAddProductParamInRequest(util.NullString, "rds"))
	assert.False(t, needAddProductParamInRequest("dds", "RDS.022"))
	assert.True(t, needAddProductParamInRequest("rds", "RDS.022"))
}

func TestErrCodeBelongsToCurrentService(t *testing.T) {
	assert.False(t, errCodeBelongsToCurrentService("rds", "DDS.022"))
	assert.False(t, errCodeBelongsToCurrentService("support", "DDS"))
	assert.True(t, errCodeBelongsToCurrentService("rds", "RDS.022"))
}

func TestErrCodeHasNoService(t *testing.T) {
	assert.True(t, errCodeDeclaredService("DDS.022"))
	assert.False(t, errCodeDeclaredService("401"))
}

func TestWarnSolFromErrCenter(t *testing.T) {
	err, query := warnSolutionsFromErrCenter(util.NullString, model.IamServer)
	util.EqualError(t, err, "error code is empty")
	assert.Equal(t, util.RefSeparator+model.IamServer, query)

	err, query = warnSolutionsFromErrCenter("1106", model.IamServer)
	assert.Nil(t, err)
	assert.Equal(t, "?keyword=1106&productshort=iam", query)

	err, query = warnSolutionsFromErrCenter("not exist", "test")
	util.EqualError(t, err, "no solution available in Error Center response")
	assert.Equal(t, "/test", query)

	err, query = warnSolutionsFromErrCenter("VPC.0003", "test")
	util.EqualError(t, err, "no solution available for current service in Error Center response")
	assert.Equal(t, "?keyword=VPC.0003", query)
}

func TestParseErrorSolutions_errorCenter(t *testing.T) {
	es := &errorSolutions{source: "Error Center", solutionName: "error_list", productShortName: "product_short_name", totalSolutionLen: 0, filteredSolutions: make([]interface{}, 0)}
	parseErrorSolutions(es, []interface{}{}, "test")
	assert.Empty(t, es.filteredSolutions)

	var testValue map[string]interface{}
	parseErrorSolutions(es, testValue, "test")
	assert.Empty(t, es.filteredSolutions)

	testValue = map[string]interface{}{"error_list": map[string]interface{}{}}
	parseErrorSolutions(es, testValue, "test")
	assert.Empty(t, es.filteredSolutions)

	testValue["error_list"] = []interface{}{}
	parseErrorSolutions(es, testValue, "test")
	assert.Empty(t, es.filteredSolutions)

	testSol := map[string]interface{}{
		"product_short_name": "test1",
		"title":              "测试",
		"error_description":  "测试描述",
		"error_solution":     "测试解决方案",
		"error_code":         "TEST.001",
		"error_message":      "This is a test solution."}
	testValue["error_list"] = []interface{}{testSol}
	parseErrorSolutions(es, testValue, "test")
	assert.Equal(t, es.totalSolutionLen, 1)
	assert.Empty(t, es.filteredSolutions)

	testSol["product_short_name"] = "test"
	parseErrorSolutions(es, testValue, "test")
	assert.Equal(t, es.totalSolutionLen, 1)
	assert.Len(t, es.filteredSolutions, 1)
	if len(es.filteredSolutions) > 0 {
		assert.Equal(t, testSol, es.filteredSolutions[0])
	}
}
