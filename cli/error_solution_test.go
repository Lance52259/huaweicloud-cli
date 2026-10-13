// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/config"
	"hwcloudcli/resource"
	"hwcloudcli/util"
)

func TestProcessFailedRespBodyAndErrInfo_NoOutput(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "VPC"
	ctx.Command.Output = &util.OutputInfo{}
	ctx.Write = write
	processFailedRespBodyAndErrInfo(ctx, "aa")
	assert.Equal(t, ctx.Write.(*bytes.Buffer).String(), "aa\n")
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestProcessFailedRespBodyAndErrInfo(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "VPC"
	ctx.Write = write
	ctx.Command.Output = &util.OutputInfo{OutputFormat: "raw", JsonFilterKey: config.JsonFilterOldParam, FilterExpression: util.NullString}
	util.WarnMode = false
	processFailedRespBodyAndErrInfo(ctx, "aa")
	assert.Equal(t, ctx.Write.(*bytes.Buffer).String(), "aa\n")

	util.WarnMode = true
	inputStr := `{"code":"VPC.2502","message":"404 Not Found\n\nThe resource could not be found.\n\n   "}`
	ctx.Write.(*bytes.Buffer).Reset()
	ctx.Command.Service = "vpc"
	processFailedRespBodyAndErrInfo(ctx, inputStr)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "VPC.2502")
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestFindSolutionForServiceErrorCode(t *testing.T) {
	// 从内置元数据读取 ECS 的错误码
	errs, err := resource.GetMetaReader().GetServiceErrors("ECS")
	assert.Nil(t, err)
	assert.NotEmpty(t, errs)
	first := errs[0].(map[string]interface{})
	code, ok := first["error_code"].(string)
	assert.True(t, ok)
	assert.NotEmpty(t, code)

	es, err := findSolutionForServiceErrorCode(code, "ECS")
	assert.Nil(t, err)
	assert.Equal(t, len(errs), es.totalSolutionLen)
	assert.Len(t, es.filteredSolutions, 1)
	if len(es.filteredSolutions) > 0 {
		sol := es.filteredSolutions[0].(map[string]interface{})
		assert.Equal(t, code, sol["error_code"])
		assert.Equal(t, "ECS", sol["product_short_name"])
	}

	// 不存在的错误码
	es, err = findSolutionForServiceErrorCode("NOT_EXIST", "ECS")
	assert.Nil(t, err)
	assert.Empty(t, es.filteredSolutions)

	// 不存在的服务
	_, err = findSolutionForServiceErrorCode("CODE", "NotExistService")
	assert.NotNil(t, err)
}

func TestParseErrorSolutions(t *testing.T) {
	es := &errorSolutions{source: "test", filteredSolutions: make([]interface{}, 0)}
	parseErrorSolutions(es, []interface{}{}, "TEST.001", "test")
	assert.Equal(t, 0, es.totalSolutionLen)
	assert.Empty(t, es.filteredSolutions)

	es = &errorSolutions{filteredSolutions: make([]interface{}, 0)}
	parseErrorSolutions(es, []interface{}{"not map", 123}, "TEST.001", "test")
	assert.Equal(t, 2, es.totalSolutionLen)
	assert.Empty(t, es.filteredSolutions)

	es = &errorSolutions{filteredSolutions: make([]interface{}, 0)}
	parseErrorSolutions(es, []interface{}{
		map[string]interface{}{"error_code": "TEST.001"},
		map[string]interface{}{"error_code": 123},
		map[string]interface{}{},
	}, "TEST.001", "test")
	assert.Equal(t, 3, es.totalSolutionLen)
	assert.Len(t, es.filteredSolutions, 1)
	if len(es.filteredSolutions) > 0 {
		sol := es.filteredSolutions[0].(map[string]interface{})
		assert.Equal(t, "test", sol["product_short_name"])
	}
}

func TestConvertErrorSolution(t *testing.T) {
	solutionMap := map[string]interface{}{
		"error_code":           "TEST.001",
		"error_message":        "msg1",
		"error_description_zh": "描述1",
		"error_description_en": "desc1",
		"solution_zh":          "解决方案1",
		"solution_en":          "solution1",
	}
	converted := convertErrorSolution(solutionMap, "test")
	assert.Equal(t, "test", converted["product_short_name"])
	assert.Equal(t, "描述1", converted["error_description"])
	assert.Equal(t, "解决方案1", converted["error_solution"])

	util.RequestHeaderLang = util.RequestHeaderEn
	converted = convertErrorSolution(solutionMap, "test")
	assert.Equal(t, "desc1", converted["error_description"])
	assert.Equal(t, "solution1", converted["error_solution"])
	util.RequestHeaderLang = util.RequestHeaderCn
}
