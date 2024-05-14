// Copyright (c) Huawei Technologies Co., Ltd. 2024-2024. All rights reserved.
package cli

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
	"testing"
	"time"
)

func TestSetApiMsg_NoVersion(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	regionValue := &common.InputParam{Value: "cn-north-7"}
	ctx.Record = model.NewRecord()
	ctx.Command.Service = "test"
	ctx.Command.Operation = "vpc"
	ctx.Command.Request.Method = "POST"
	ctx.Command.Request.Path = "/v1/{project_id}/vpcs"
	setApiMsg(ctx, regionValue)
	assert.Equal(t, "cn-north-7", ctx.Record.RegionId)
	assert.Equal(t, "test", ctx.Record.ProductShort)
	assert.Equal(t, "vpc", ctx.Record.ApiName)
	assert.Equal(t, util.NullString, ctx.Record.ApiVersion)
	assert.Equal(t, "POST", ctx.Record.Method)
	assert.Equal(t, "/v1/{project_id}/vpcs", ctx.Record.Url)
	assert.NotEqual(t, 0, ctx.Record.TimeConsuming)
}

func TestSetApiMsg_HasVersion(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	regionValue := &common.InputParam{Value: "cn-north-7"}
	ctx.Record = model.NewRecord()
	ctx.Command.Service = "test"
	ctx.Command.Operation = "vpc/v2"
	setApiMsg(ctx, regionValue)
	assert.Equal(t, "cn-north-7", ctx.Record.RegionId)
	assert.Equal(t, "test", ctx.Record.ProductShort)
	assert.Equal(t, "vpc", ctx.Record.ApiName)
	assert.Equal(t, "v2", ctx.Record.ApiVersion)
	assert.NotEqual(t, 0, ctx.Record.TimeConsuming)
}

func TestSendRecord(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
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
	err = ctx.Command.Profile.SetToken(config.XAuthTokenParam, []byte("XAuthToken"))
	ctx.Command.Profile.AuthMode = common.XAuthToken
	sendRecord(ctx, &err)
	assert.Equal(t, util.CliShortName+util.OneSpaceStr+"vpc"+util.OneSpaceStr+"listvpcs"+
		" --cli-profile=test --cli-region=****", ctx.Record.CliCommand)
}

func TestSetCliResponse_CliTagError(t *testing.T) {
	record := &model.Record{TimeConsuming: time.Now().UnixMilli()}
	err := errors.New("error")
	setCliResponse(record, &err)
	assert.Equal(t, "error", record.CliResponse)
}

func TestSetCliResponse_NoCliTagError(t *testing.T) {
	record := &model.Record{TimeConsuming: time.Now().UnixMilli()}
	err := util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test"))
	setCliResponse(record, &err)
	assert.Equal(t, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")), record.CliResponse)

}

func TestSetCliResponse_ErrorIsNil(t *testing.T) {
	record := &model.Record{TimeConsuming: time.Now().UnixMilli()}
	setCliResponse(record, nil)
	assert.Equal(t, util.NullString, record.CliResponse)

	var err error
	record.CliResponse = util.NullString
	setCliResponse(record, &err)
	assert.Equal(t, util.NullString, record.CliResponse)
}

func TestSetApiResponse_recordIsNil(t *testing.T) {
	var record *model.Record
	rsp := &http.Response{StatusCode: 502}
	setApiResponse(rsp, record, util.NullString)
	assert.Nil(t, record)
}

func TestSetApiResponse_StatusCodeIsSuccess(t *testing.T) {
	record := &model.Record{}
	rsp := &http.Response{StatusCode: 200}
	setApiResponse(rsp, record, util.NullString)
	assert.True(t, record.Result)
	assert.Equal(t, 200, record.StatusCode)

	rsp.Header = http.Header{"X-Request-Id": []string{"test"}}
	setApiResponse(rsp, record, `{"test": {"client_id": "Failed"}}`)
	assert.False(t, record.Result)
	assert.Equal(t, 200, record.StatusCode)
	assert.Equal(t, "test", record.RequestId)
}

func TestSetApiResponse_StatusCodeIsFailed(t *testing.T) {
	record := &model.Record{}
	rsp := &http.Response{StatusCode: 502}
	setApiResponse(rsp, record, util.NullString)
	assert.False(t, record.Result)
	assert.Equal(t, 502, record.StatusCode)
}

func TestSetCliCommand_HideParam(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Record = &model.Record{}
	ctx.Command.Service = "vpc"
	ctx.Command.Operation = "listvpcs"
	ctx.InputParams = common.InputParams{
		config.OutputRowsParam: &common.InputParam{Value: "output", HasParsed: true},
	}
	setCliCommand(ctx)
	assert.Equal(t, util.CliShortName+" vpc listvpcs", ctx.Record.CliCommand)
}

func TestSetCliCommand_EncryptParam(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Record = &model.Record{}
	ctx.Command.Service = "vpc"
	ctx.Command.Operation = "listvpcs"
	ctx.InputParams = common.InputParams{
		config.XAuthTokenParam: &common.InputParam{Value: "test", HasParsed: true},
		config.RegionOldParam:  &common.InputParam{Value: "cn-north-7", HasParsed: true, IsEncrypt: true},
		config.SecretKeyParam:  &common.InputParam{Value: "test", HasParsed: true},
	}
	setCliCommand(ctx)
	assert.Equal(t, util.CliShortName+" vpc listvpcs --cli-region=**** --cli-secret-key=****", ctx.Record.CliCommand)
}

func TestSetCliCommand_SortParam(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Record = &model.Record{}
	ctx.Command.Service = "vpc"
	ctx.Command.Operation = "listvpcs"
	ctx.InputParams = common.InputParams{
		"1":      &common.InputParam{Value: "1", HasParsed: true},
		"1.1":    &common.InputParam{Value: "1.1", HasParsed: true},
		"test.1": &common.InputParam{Value: "test.1", HasParsed: true},
		"2":      &common.InputParam{Value: "2", HasParsed: true},
		"3":      &common.InputParam{Value: "3", HasParsed: true},
	}
	setCliCommand(ctx)
	assert.Equal(t, util.CliShortName+" vpc listvpcs --1.1=1.1 --1=1 --2=2 --3=3 --test.1=test.1", ctx.Record.CliCommand)
}
