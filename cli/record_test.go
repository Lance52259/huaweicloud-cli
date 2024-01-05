// Copyright (c) Huawei Technologies Co., Ltd. 2024-2024. All rights reserved.
package cli

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestInitRecord(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	regionValue := &common.InputParam{Value: "cn-north-7"}
	ctx.Command.Service = "test"
	ctx.Command.Operation = "vpc/v2"
	initRecord(ctx, regionValue)
	assert.Equal(t, "cn-north-7", ctx.Record.RegionId)
	assert.Equal(t, "test", ctx.Record.ProductShort)
	assert.Equal(t, "vpc", ctx.Record.ApiName)
	assert.Equal(t, "v2", ctx.Record.ApiVersion)
	assert.NotEqual(t, 0, ctx.Record.TimeConsuming)

	ctx.Command.Operation = "vpc"
	ctx.Command.Request.Method = "POST"
	ctx.Command.Request.Path = "/v1/{project_id}/vpcs"
	ctx.Record = nil
	initRecord(ctx, regionValue)
	assert.Equal(t, "cn-north-7", ctx.Record.RegionId)
	assert.Equal(t, "test", ctx.Record.ProductShort)
	assert.Equal(t, "vpc", ctx.Record.ApiName)
	assert.Equal(t, util.NullString, ctx.Record.ApiVersion)
	assert.Equal(t, "POST", ctx.Record.Method)
	assert.Equal(t, "/v1/{project_id}/vpcs", ctx.Record.Url)
	assert.NotEqual(t, 0, ctx.Record.TimeConsuming)
}

func TestSendRecord(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sendRecord(ctx, nil)
	assert.Nil(t, ctx.Record)

	ctx.Record = &model.Record{TimeConsuming: time.Now().UnixMilli()}
	ctx.Command.Service = "vpc"
	ctx.Command.Operation = "listvpcs"
	ctx.InputParams = common.InputParams{
		config.ProfileParam:    &common.InputParam{Value: "test", HasParsed: true},
		config.XAuthTokenParam: &common.InputParam{Value: "XAuthToken", HasParsed: true},
		config.RegionOldParam:  &common.InputParam{Value: "cn-north-7", HasParsed: true, IsEncrypt: true},
		config.OutputRowsParam: &common.InputParam{Value: "output", HasParsed: true},
	}
	sendRecord(ctx, &err)
	assert.Equal(t, util.CliShortName+util.OneSpaceStr+"vpc"+util.OneSpaceStr+"listvpcs"+
		" --cli-profile=test --cli-region=****", ctx.Record.CliCommand)

	ctx.InputParams[config.WaiterParam] = &common.InputParam{Value: "waiter", HasParsed: true}
	ctx.Command.Profile = &config.Profile{AuthMode: common.XAuthToken, XAuthToken: "XAuthToken"}
	sendRecord(ctx, &err)
	assert.Equal(t, util.CliShortName+util.OneSpaceStr+"vpc"+util.OneSpaceStr+"listvpcs"+
		" --cli-profile=test --cli-region=****", ctx.Record.CliCommand)
}

func TestSetCliResponse(t *testing.T) {
	record := &model.Record{TimeConsuming: time.Now().UnixMilli()}
	setCliResponse(record, nil)
	assert.Equal(t, util.NullString, record.CliResponse)

	err := errors.New("error")
	setCliResponse(record, &err)
	assert.Equal(t, "error", record.CliResponse)

	record.CliResponse = util.NullString
	err = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test"))
	setCliResponse(record, &err)
	assert.Equal(t, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")), record.CliResponse)

	err = nil
	record.CliResponse = util.NullString
	setCliResponse(record, &err)
	assert.Equal(t, util.NullString, record.CliResponse)
}

func TestSetRecord(t *testing.T) {
	rsp := &http.Response{StatusCode: 502}
	record := &model.Record{TimeConsuming: time.Now().UnixMilli()}
	bodyStr, err := setRecord(rsp, record)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError,
		util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))
	assert.Equal(t, util.NullString, bodyStr)
	assert.False(t, record.Result)

	rsp.StatusCode = 200
	rsp.Body = io.NopCloser(bytes.NewBufferString(`{"test": {"client_id": "failed"}}`))
	bodyStr, err = setRecord(rsp, record)
	assert.Nil(t, err)
	assert.Equal(t, `{"test": {"client_id": "failed"}}`, bodyStr)
	assert.Equal(t, util.NullString, record.RequestId)
	assert.False(t, record.Result)

	rsp.Body = io.NopCloser(bytes.NewBufferString(`{"test": {"client_id": "id"}}`))
	rsp.Header = http.Header{"X-Request-Id": []string{"test"}}
	bodyStr, err = setRecord(rsp, record)
	assert.Nil(t, err)
	assert.Equal(t, `{"test": {"client_id": "id"}}`, bodyStr)
	assert.Equal(t, "test", record.RequestId)
	assert.True(t, record.Result)
}
