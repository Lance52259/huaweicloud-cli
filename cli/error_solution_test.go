// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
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
	processFailedRespBodyAndErrInfo(ctx, "aa", "requestId")
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "aa")

	inputStr := `{"aaa": {"aaaa": "HWCloudCliTest.05","bbbb": "Requested resources not found."}}`
	ctx.Write.(*bytes.Buffer).Reset()
	processFailedRespBodyAndErrInfo(ctx, inputStr, "requestId")
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "HWCloudCliTest.05")

	inputStr = `{"code":"VPC.2502","message":"404 Not Found\n\nThe resource could not be found.\n\n   "}`
	ctx.Write.(*bytes.Buffer).Reset()
	ctx.Command.Service = "vpc"
	processFailedRespBodyAndErrInfo(ctx, inputStr, "requestId")
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "VPC.2502")

	tempWarnMode := util.WarnMode
	util.WarnMode = false
	ctx.Write.(*bytes.Buffer).Reset()
	processFailedRespBodyAndErrInfo(ctx, inputStr, "requestId")
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "VPC.2502")
	util.WarnMode = tempWarnMode

	inputStr = `{"error": {"error_code": "HWCloudCliTest.05","error_msg": "Requested resources not found."}}`
	ctx.Write.(*bytes.Buffer).Reset()
	ctx.Command.Service = "HWCloudCliTest"
	processFailedRespBodyAndErrInfo(ctx, inputStr, "requestId")
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "HWCloudCliTest.05")

	ctx.Command.Output.FilterExpression = "error.error_code"
	ctx.Write.(*bytes.Buffer).Reset()
	processFailedRespBodyAndErrInfo(ctx, inputStr, "requestId")
	assert.Equal(t, `"HWCloudCliTest.05"`+util.NewlineSeparator, ctx.Write.(*bytes.Buffer).String())
	write.Reset()

	util.Station = "test"
	ctx.Write.(*bytes.Buffer).Reset()
	ctx.Command.Service = "VPC"
	inputStr = `{"error": {"error_code": "VPC.2502"}}`
	processFailedRespBodyAndErrInfo(ctx, inputStr, "requestId")
	assert.Equal(t, `"VPC.2502"`+util.NewlineSeparator, ctx.Write.(*bytes.Buffer).String())
	write.Reset()
	util.Station = "cn"
}

func TestGetAPIDiagnosisLink(t *testing.T) {
	assert.Equal(t, util.NullString, getAPIDiagnosisLink(util.NullString, util.NullString, util.NullString))
	assert.Equal(t, `{"request_id":"reqId","error_code":"errCode","error_message":"errMsg"}`,
		getAPIDiagnosisLink("reqId", "errCode", "errMsg"))
}

func TestWarnSolutionsFromAPIDiagnosis(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Output = &util.OutputInfo{OutputFormat: "raw", JsonFilterKey: config.JsonFilterOldParam, FilterExpression: util.NullString}
	ctx.Write = write
	err = ctx.Command.Profile.SetKeyAndNonceByDea(util.IntlDea, util.TrueStr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ctx.Command.Profile.SetAkAndSk(config.AccessKeyParam, config.SecretKeyParam, []byte("testAk"), []byte("testSk"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = warnSolutionsFromAPIDiagnosis(ctx, "HWCloudCliTest.05", "Requested resources not found.")
	util.EqualError(t, err, "no solution available in API Diagnosis response")
	ctx.Command.Service = "ECS"
	err = warnSolutionsFromAPIDiagnosis(ctx, "Ecs.0812", "Current flavor %s can not resize to flavor %s.")
	assert.Nil(t, err)
}

func TestSimplifySolField(t *testing.T) {
	testSol := `<p>请执行驱动检查脚本</p>
<div>
        详细操作，请参见：
        <ul>
<li><a href="https://support.xxx.com/usermanual-xxx/xxx_03_0179.html">XXX实例变更为擎天实例（Linux）</a></li>
<li><a href="https://support.xxx.com/usermanual-xxx/xxx_03_0178.html">XXX实例变更为擎天实例（Windows）</a></li>
</ul>
</div>`
	simplified := simplifySolField(testSol)
	except := `请执行驱动检查脚本         详细操作，请参见：          *XXX实例变更为擎天实例（Linux）("https://support.xxx.com/usermanual-xxx/xxx_03_0179.html") *XXX实例变更为擎天实例（Windows）("https://support.xxx.com/usermanual-xxx/xxx_03_0178.html")`
	assert.Equal(t, except, simplified)
	testSol = `<p>请执行驱动检查脚本</p>
<div>
        详细操作，请参见：
        <ul>
<li><a href="https://support.xxx.com/usermanual-xxx/xxx_03_0179.html">XXX><span>云服务器</span>实例变更为擎天实例（Linux）</a></li>
<li><<strong></>/</strong><a href="https://support.xxx.com/usermanual-xxx/xxx_03_0178.html"><XXX实例<变更为擎天>实例（Windows）</a></li>
</ul>
</div>><`
	simplified = simplifySolField(testSol)
	except = `请执行驱动检查脚本         详细操作，请参见：          *XXX>云服务器实例变更为擎天实例（Linux）("https://support.xxx.com/usermanual-xxx/xxx_03_0179.html") *<</>/<XXX实例<变更为擎天>实例（Windows）("https://support.xxx.com/usermanual-xxx/xxx_03_0178.html") ><`
	assert.Equal(t, except, simplified)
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

func TestErrCodeBelongsToCurrentService(t *testing.T) {
	assert.False(t, errCodeBelongsToCurrentService("DDS.022", "rds"))
	assert.False(t, errCodeBelongsToCurrentService("DDS", "support"))
	assert.True(t, errCodeBelongsToCurrentService("RDS.022", "rds"))
}

func TestErrCodeHasNoService(t *testing.T) {
	assert.True(t, errCodeDeclaredService("DDS.022"))
	assert.False(t, errCodeDeclaredService("401"))
}
