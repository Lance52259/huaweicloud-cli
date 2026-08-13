// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	defaultIamHost = os.Getenv("defaultIamHost")
	system.DepositoryUrl = os.Getenv("Depository")
	resource.ApiExplorerDomain = os.Getenv("Api_Url")
	_ = resource.SetDependencyRequestUrl()
	_ = model.SetDefaultPathAndGlobalMode(model.NewCommand(), []string{})
	util.SetMessageByLang(util.LangCn)
	util.SetLanguageVars(util.MsgLang)
	util.RemovePath(filepath.Join(common.RootPath, common.OfflineMetaRepo), filepath.Join(common.RootPath, common.OnlineMetaRepo))
	config.SaveTimeRecord()
	_ = m.Run()
}

func TestConstructCommand(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	region, err := constructCommand(ctx)
	assert.NotNil(t, err)
	assert.Equal(t, util.NullString, region.Value)
}

var (
	buildBodyTemplateStr = `{
    "paths": {
        "": {
            "": {
                "parameters": [
                    {
                        "ip_address": "",
                        "ipv6_bandwidth": "",
                        "ipv6_enable": "",
                        "subnet_id": ""
                    }
                ],
                "responses": {
                    "": {
                        "ip_address": "",
                        "ipv6_bandwidth": "",
                        "ipv6_enable": "",
                        "subnet_id": ""
                    }
                },
                "schemes": [
                    ""
                ],
                "security": [
                    {
                        "": [
                            ""
                        ]
                    }
                ],
                "x_apigateway_access_control": [
                    ""
                ]
            }
        }
    }
    }`

	buildBodyTargetBody = `{"paths":{"aaaPaths1":{"bbbPaths2":{"parameters":[{"ip_address":"192.xxx.x.xxx","ipv6_bandwidth":"testBandWidth1","ipv6_enable":true,"subnet_id":"testSubnetId1"},{"ip_address":"192.xxx.xx.xxx","ipv6_bandwidth":"testBandWidth2","ipv6_enable":false,"subnet_id":"testSubnetId1"},{}],"responses":{"qqqResponses1":{"ip_address":"192.xxx.xxx.xxx","ipv6_bandwidth":"testBandWidth1","ipv6_enable":true,"subnet_id":"testSubnetId1"},"qqqResponses2":{"ip_address":"192.xxx.xxxx.xxx","ipv6_bandwidth":"testBandWidth1","ipv6_enable":false,"subnet_id":"testSubnetId2"}},"schemes":["dddSchemes1","dddSchemes2"],"security":[{"fffSecurity11":[]},{"fffSecurity11":["eee","rrr"],"iiiSecurity13":["ooo"],"tttSecurity12":["yyyy","uuu"]},{"pppSecurity21":["lll"]},{},{},{"pppSecurity51":[]},{"pppSecurity61":["mmm"]}],"x_apigateway_access_control":["x-apigateway-access-control1","x-apigateway-access-control2"]}}}}`

	paramsForTestBuildBody = []string{
		"--paths.aaaPaths1.bbbPaths2.parameters.1.ip_address=192.xxx.x.xxx",
		"--paths.aaaPaths1.bbbPaths2.parameters.1.ipv6_bandwidth=testBandWidth1",
		"--paths.aaaPaths1.bbbPaths2.parameters.1.ipv6_enable=true",
		"--paths.aaaPaths1.bbbPaths2.parameters.1.subnet_id=testSubnetId1",
		"--paths.aaaPaths1.bbbPaths2.parameters.2.ip_address=192.xxx.xx.xxx",
		"--paths.aaaPaths1.bbbPaths2.parameters.2.ipv6_bandwidth=testBandWidth2",
		"--paths.aaaPaths1.bbbPaths2.parameters.2.ipv6_enable=false",
		"--paths.aaaPaths1.bbbPaths2.parameters.2.subnet_id=testSubnetId1",
		"--paths.aaaPaths1.bbbPaths2.parameters.3={}",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ip_address=192.xxx.xxx.xxx",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_bandwidth=testBandWidth1",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_enable=true",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.subnet_id=testSubnetId1",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ip_address=192.xxx.xxxx.xxx",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ipv6_bandwidth=testBandWidth1",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ipv6_enable=false",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.subnet_id=testSubnetId2",
		"--paths.aaaPaths1.bbbPaths2.schemes.1=dddSchemes1",
		"--paths.aaaPaths1.bbbPaths2.schemes.2=dddSchemes2",
		"--paths.aaaPaths1.bbbPaths2.security.1.fffSecurity11=[]",
		"--paths.aaaPaths1.bbbPaths2.security.2.fffSecurity11.1=eee",
		"--paths.aaaPaths1.bbbPaths2.security.2.fffSecurity11.2=rrr",
		"--paths.aaaPaths1.bbbPaths2.security.2.tttSecurity12.1=yyyy",
		"--paths.aaaPaths1.bbbPaths2.security.2.tttSecurity12.2=uuu",
		"--paths.aaaPaths1.bbbPaths2.security.2.iiiSecurity13.1=ooo",
		"--paths.aaaPaths1.bbbPaths2.security.3.pppSecurity21.1=lll",
		"--paths.aaaPaths1.bbbPaths2.security.4={}",
		"--paths.aaaPaths1.bbbPaths2.security.5={}",
		"--paths.aaaPaths1.bbbPaths2.security.6.pppSecurity51=[]",
		"--paths.aaaPaths1.bbbPaths2.security.7.pppSecurity61.1=mmm",
		"--paths.aaaPaths1.bbbPaths2.x_apigateway_access_control.1=x-apigateway-access-control1",
		"--paths.aaaPaths1.bbbPaths2.x_apigateway_access_control.2=x-apigateway-access-control2",
	}
)

func TestIsServerError(t *testing.T) {
	statusCode := 502
	result := isServerError(statusCode)
	assert.True(t, result)

	statusCode = 201
	result = isServerError(statusCode)
	assert.False(t, result)
}

func TestGetRegionForYaml(t *testing.T) {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "CreateDCSInstance"
	ctx.InputParams = common.InputParams{model.ApiParamProjectId: &common.InputParam{Value: "123", HasParsed: true}, "region": &common.InputParam{Value: "br-iaas-odin1", HasParsed: true}}
	currentRegionValue, currentRegionKey, err := getRegionForYaml(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "br-iaas-odin1", currentRegionValue.Value)
	assert.Equal(t, config.RegionOldParam, currentRegionKey)

	ctx.Command.SetHelp(true)
	currentRegionValue, currentRegionKey, err = getRegionForYaml(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "br-iaas-odin1", currentRegionValue.Value)
	assert.Equal(t, config.RegionOldParam, currentRegionKey)

	ctx.Command.SetHelp(false)
	ctx.InputParams[config.RegionParam] = &common.InputParam{Value: "cn-north-7", HasParsed: true}
	currentRegionValue, currentRegionKey, err = getRegionForYaml(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "cn-north-7", currentRegionValue.Value)
	assert.Equal(t, config.RegionParam, currentRegionKey)

	delete(ctx.InputParams, config.RegionParam)
	delete(ctx.InputParams, config.RegionOldParam)
	ctx.InputParams[config.ProfileParam] = &common.InputParam{Value: "notExistForRegionTest", HasParsed: true}
	currentRegionValue, currentRegionKey, err = getRegionForYaml(ctx)
	assert.NotNil(t, err)
	assert.Equal(t, util.NullString, currentRegionValue.Value)
	assert.Equal(t, util.NullString, currentRegionKey)
	delete(ctx.InputParams, config.ProfileParam)
	ctx.InputParams[config.RegionOldParam] = &common.InputParam{Value: "cn-north-7", HasParsed: true}

	ctx.Command.Service = "RDS"
	ctx.Command.Operation = "CreateInstance/v3"
	ctx.Command.SetAutoComplete(false)
	ctx.Command.SetHelp(false)
	currentRegionValue, currentRegionKey, err = getRegionForYaml(ctx)
	assert.NotNil(t, err)
}

func TestProcessServiceCommand(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "ImportApiIntoApiGroup"
	ctx.Command.SetHelp(true)
	ctx.Write = write
	processServiceCommand(ctx)
	assert.NotNil(t, ctx.Command.Params)

	ctx.Command.SetHelp(false)
	ctx.InputParams = common.InputParams{
		config.RegionParam:                      &common.InputParam{Value: "br-iaas-odin1", HasParsed: true},
		"paths.a.b.parameters.1.ip_address":     &common.InputParam{Value: "Basic address", HasParsed: true},
		"paths.a.b.parameters.1.ipv6_bandwidth": &common.InputParam{Value: "0", HasParsed: true},
		"paths.a.b.responses.c.ipv6_enable":     &common.InputParam{Value: "testEnable", HasParsed: true},
		config.ConnectTimeoutOldParam:           &common.InputParam{Value: "5", HasParsed: true},
		config.ReadTimeoutOldParam:              &common.InputParam{Value: "13", HasParsed: true},
		config.ReadTimeoutParam:                 &common.InputParam{Value: "13", HasParsed: true}}
	processServiceCommand(ctx)
	assert.NotEmpty(t, ctx.BodyParams)

	delete(ctx.InputParams, config.ReadTimeoutParam)
	ctx.InputParams[config.ConnectTimeoutParam] = &common.InputParam{Value: "0", IsCustom: false, IsEncrypt: false, HasParsed: true}
	processServiceCommand(ctx)
	assert.Equal(t, "13", ctx.InputParams[config.ReadTimeoutOldParam].Value)

	ctx.Command.Service = "projectman"
	ctx.Command.Operation = "listprojectsV4/V4"
	ctx.InputParams = common.InputParams{config.RegionParam: &common.InputParam{Value: "cn-north-7", HasParsed: true}}
	processServiceCommand(ctx)
	assert.NotEmpty(t, ctx.Command.ServiceCategory)
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestRestInvoke(t *testing.T) {
	preRequest := &model.CLIRequest{HostList: []string{"test.com"}}
	debugPreRequest := &model.CLIDebugRequest{HostList: []string{"test"}}
	profile := &config.Profile{RetryCount: 0}
	rsp, err := restInvoke(preRequest, debugPreRequest, profile, write)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, "host build error")))
	assert.Nil(t, rsp)

	preRequest.AuthMode = []common.AuthMode{common.AkSk}
	preRequest.Body = []string{"test"}
	rsp, err = restInvoke(preRequest, debugPreRequest, profile, write)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, "invalid request data")))
	assert.Nil(t, rsp)

	preRequest.Body = "test"
	preRequest.Headers = common.InputParams{config.XAuthTokenParam: &common.InputParam{Value: "token", HasParsed: true}}
	rsp, err = restInvoke(preRequest, debugPreRequest, profile, write)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, "missing protocol scheme")))
	assert.Nil(t, rsp)

	preRequest.Scheme = "ftp"
	rsp, err = restInvoke(preRequest, debugPreRequest, profile, write)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, preRequest.Scheme)))
	assert.Nil(t, rsp)

	util.DryRunMode = true
	rsp, err = restInvoke(preRequest, debugPreRequest, profile, write)
	assert.Nil(t, err)
	assert.Nil(t, rsp)
	util.DryRunMode = false
}

func TestIsDryRun(t *testing.T) {
	util.DryRunMode = true
	result := isDryRun()
	assert.True(t, result)
	util.DryRunMode = false
	result = isDryRun()
	assert.False(t, result)
}

func TestRecordNonEndingError(t *testing.T) {
	recordNonEndingError(nil)
	resp := &http.Response{Header: map[string][]string{}, Body: io.NopCloser(bytes.NewBufferString("test"))}
	recordNonEndingError(resp)
	resp.Header = map[string][]string{util.HeaderContentType: {resource.XmlContentType}}
	recordNonEndingError(resp)
	resp.Header = map[string][]string{util.HeaderContentType: {"application/zip"}}
	recordNonEndingError(resp)
	resp.Header = map[string][]string{util.HeaderContentType: {util.HtmlContentType}}
	recordNonEndingError(resp)
}

func TestPromptUpdate(t *testing.T) {
	timeRecordFile := config.TimeRecordFile{}
	timeBytes, err := json.Marshal(timeRecordFile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	path := filepath.Join(common.RootPath, common.TimeRecordFile)
	err = os.WriteFile(path, timeBytes, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	promptUpdate()
	b, err := os.ReadFile(path)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = json.Unmarshal(b, &timeRecordFile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, timeRecordFile.PromptUpdate.IsZero())
}

func TestProcessCommand_obs_migrate_tips_lower(t *testing.T) {
	originalWarnMode := util.WarnMode
	defer func() {
		util.WarnMode = originalWarnMode
	}()
	util.WarnMode = true
	ctx := model.NewContext()
	ctx.Command = model.NewCommand()
	input := []string{util.CliShortName, "obs", "ls"}
	ProcessCommand(ctx, input)
	assert.Equal(t, util.NullString, ctx.Command.Service)
	assert.Contains(t, util.GetMessage(util.MSG_OBS_MIGRATE_TIPS), "obsutil")
	assert.Contains(t, util.GetMessage(util.MSG_OBS_MIGRATE_TIPS), "官方文档：https://support.huaweicloud.com/utiltg-obs/obs_11_0001.html")
}

func TestProcessCommand_obs_migrate_tips_upper(t *testing.T) {
	originalWarnMode := util.WarnMode
	defer func() {
		util.WarnMode = originalWarnMode
	}()
	util.WarnMode = true
	ctx := model.NewContext()
	ctx.Command = model.NewCommand()
	input := []string{util.CliShortName, "OBS"}
	ProcessCommand(ctx, input)
	assert.Equal(t, util.NullString, ctx.Command.Service)
	assert.Contains(t, util.GetMessage(util.MSG_OBS_MIGRATE_TIPS), "官方文档：https://support.huaweicloud.com/utiltg-obs/obs_11_0001.html")
}

func TestProcessCommand_obs_migrate_tips_warn_off(t *testing.T) {
	originalWarnMode := util.WarnMode
	defer func() {
		util.WarnMode = originalWarnMode
	}()
	util.WarnMode = false
	ctx := model.NewContext()
	ctx.Command = model.NewCommand()
	input := []string{util.CliShortName, "obs", "ls"}
	ProcessCommand(ctx, input)
	assert.Equal(t, util.NullString, ctx.Command.Service)
}

func TestProcessCommand_obs_migrate_tips_english(t *testing.T) {
	originalWarnMode := util.WarnMode
	originalLang := util.MsgLang
	defer func() {
		util.WarnMode = originalWarnMode
		util.SetMessageByLang(originalLang)
		util.SetLanguageVars(util.MsgLang)
	}()
	util.SetMessageByLang(util.LangEn)
	util.SetLanguageVars(util.MsgLang)
	ctx := model.NewContext()
	ctx.Command = model.NewCommand()
	input := []string{util.CliShortName, "obs", "ls"}
	ProcessCommand(ctx, input)
	assert.Equal(t, util.NullString, ctx.Command.Service)
	assert.Contains(t, util.GetMessage(util.MSG_OBS_MIGRATE_TIPS), "Official documentation: https://support.huaweicloud.com/intl/en-us/utiltg-obs/obs_11_0001.html")
}

func TestNeedSkpParam(t *testing.T) {
	testCommand := model.NewCommand()
	assert.True(t, cmdNeedSendReq(testCommand))
	testCommand.Service = model.UpdateOperate
	assert.True(t, cmdNeedSendReq(testCommand))
	testCommand.SetHelp(true)
	assert.False(t, cmdNeedSendReq(testCommand))
	testCommand.Service = model.TemplateOperate
	assert.False(t, cmdNeedSendReq(testCommand))
	testCommand.SetHelp(false)
	assert.True(t, cmdNeedSendReq(testCommand))
	testCommand.Service = model.ConfigureOperate
	assert.False(t, cmdNeedSendReq(testCommand))
	testCommand.Service = "ConfiGure"
	assert.False(t, cmdNeedSendReq(testCommand))
	testCommand.Operation = config.SsoOperation
	assert.True(t, cmdNeedSendReq(testCommand))
	testCommand.SetHelp(true)
	assert.False(t, cmdNeedSendReq(testCommand))
	testCommand.SetHelp(false)
	testCommand.Operation = config.SetOperation
	assert.False(t, cmdNeedSendReq(testCommand))

	testCommand.Service = model.MetaOperate
	assert.False(t, cmdNeedSendReq(testCommand))
	testCommand.Operation = config.ClearOperation
	assert.False(t, cmdNeedSendReq(testCommand))
	testCommand.Operation = config.DownloadOperation
	assert.True(t, cmdNeedSendReq(testCommand))
	testCommand.SetHelp(true)
	assert.False(t, cmdNeedSendReq(testCommand))
}

func TestProcessResponse(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Output = &util.OutputInfo{}
	err := processResponse(nil, ctx)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError,
		util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))

	resp := &http.Response{Body: nil}
	err = processResponse(resp, ctx)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError,
		util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))

	resp.Body = io.NopCloser(strings.NewReader(util.NullString))
	err = processResponse(resp, ctx)
	assert.Nil(t, err)

	resp.StatusCode = 203
	err = processResponse(resp, ctx)
	assert.Nil(t, err)

	resp.Header = http.Header{util.HeaderContentType: []string{"application/xml"}}
	resp.StatusCode = 203
	err = processResponse(resp, ctx)
	assert.Nil(t, err)

	resp.Header = http.Header{util.HeaderContentType: []string{"application/octet-stream"}}
	resp.StatusCode = 203
	err = processResponse(resp, ctx)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_RESPONSE_FILE_NAME_UNKNOW_ERROR)))

	resp.Header.Del(util.HeaderContentType)
	resp.StatusCode = 500
	err = processResponse(resp, ctx)
	assert.Nil(t, err)

	resp.Header["X-Request-Id"] = []string{"test"}
	resp.StatusCode = 700
	resp.Body = io.NopCloser(strings.NewReader("test"))
	err = processResponse(resp, ctx)
	assert.Nil(t, err)

	resp.Header[util.HeaderContentType] = []string{"test"}
	err = processResponse(resp, ctx)
	assert.Nil(t, err)
}

func TestProcessResponse_long_body(t *testing.T) {
	repeatStr := strings.Repeat("testBodyStr", 200)
	response := &http.Response{Body: io.NopCloser(bytes.NewBufferString(repeatStr))}
	response.StatusCode = 500
	ctx := model.NewContext()
	err := processResponse(response, ctx)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError,
		util.GetMessageWithOneParam(util.MSG_RESPONSE_FAILED_AND_STATUS_CODE_TIPS, "500")))
}

func TestBuildCommand(t *testing.T) {
	command := model.NewCommand()
	params := buildCommand(command, []string{})
	assert.Equal(t, []string{}, params)
	params = buildCommand(command, []string{util.CliShortName, "--help"})
	assert.Equal(t, []string{"--help"}, params)
	params = buildCommand(command, []string{util.CliShortName, "ecs", "--help"})
	assert.Equal(t, []string{"--help"}, params)
	assert.Equal(t, "ecs", command.Service)
	assert.Equal(t, util.NullString, command.Operation)
	params = buildCommand(command, []string{util.CliShortName, "ecs", "test", "--help"})
	assert.Equal(t, []string{"--help"}, params)
	assert.Equal(t, "ecs", command.Service)
	assert.Equal(t, "test", command.Operation)
}
