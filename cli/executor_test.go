// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	defaultIamHost = os.Getenv("defaultIamHost")
	system.DepositoryUrl = os.Getenv("Depository")
	apiExplorerDomain = os.Getenv("Api_Url")
	apiDiagnosisDomain = os.Getenv("nemoUrl")
	_ = SetDependencyRequestUrl()
	_ = model.SetDefaultPathAndGlobalMode(&model.Command{}, []string{})
	util.SetMessageByLang(util.LangCn)
	util.SetLanguageVars(util.MsgLang)
	util.RemovePath(filepath.Join(meta.RootPath, meta.OfflineMetaRepo), filepath.Join(meta.RootPath, meta.OnlineMetaRepo))
	config.SaveTimeRecord()
	_ = m.Run()
}

func TestConstructCommand(t *testing.T) {
	command, _, err := getAndConstructCommandForTest(commonServiceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "HWCloudCliTest", command.Service)
	assert.Equal(t, "ImportApiIntoApiGroup/v1", command.Operation)
	assert.Equal(t, service, command.CommandType)
	assert.False(t, command.IsHelp)
	region := &meta.InputParam{Value: util.NullString, HasParsed: true}
	err = constructCommand(command, region, config.RegionWithCli)
	assert.NotNil(t, err)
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

	buildBodyTargetBody = `{"body":{"paths":{"aaaPaths1":{"bbbPaths2":{"parameters":[{"ip_address":"192.xxx.x.xxx","ipv6_bandwidth":"testBandWidth1","ipv6_enable":true,"subnet_id":"testSubnetId1"},{"ip_address":"192.xxx.xx.xxx","ipv6_bandwidth":"testBandWidth2","ipv6_enable":false,"subnet_id":"testSubnetId1"},{}],"responses":{"qqqResponses1":{"ip_address":"192.xxx.xxx.xxx","ipv6_bandwidth":"testBandWidth1","ipv6_enable":true,"subnet_id":"testSubnetId1"},"qqqResponses2":{"ip_address":"192.xxx.xxxx.xxx","ipv6_bandwidth":"testBandWidth1","ipv6_enable":false,"subnet_id":"testSubnetId2"}},"schemes":["dddSchemes1","dddSchemes2"],"security":[{"fffSecurity11":[]},{"fffSecurity11":["eee","rrr"],"iiiSecurity13":["ooo"],"tttSecurity12":["yyyy","uuu"]},{"pppSecurity21":["lll"]},{},{},{"pppSecurity51":[]},{"pppSecurity61":["mmm"]}],"x_apigateway_access_control":["x-apigateway-access-control1","x-apigateway-access-control2"]}}}}}`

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
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn},
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "CreateDCSInstance"
	ctx.InputParams = meta.InputParams{"project_id": &meta.InputParam{Value: "123", HasParsed: true}, "region": &meta.InputParam{Value: "br-iaas-odin1", HasParsed: true}}
	currentRegionValue, currentRegionKey, err := getRegionForYaml(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "br-iaas-odin1", currentRegionValue.Value)
	assert.Equal(t, config.Region, currentRegionKey)

	ctx.Command.IsHelp = true
	currentRegionValue, currentRegionKey, err = getRegionForYaml(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "br-iaas-odin1", currentRegionValue.Value)
	assert.Equal(t, config.Region, currentRegionKey)

	ctx.Command.IsHelp = false
	ctx.InputParams[config.RegionWithCli] = &meta.InputParam{Value: "cn-north-7", HasParsed: true}
	currentRegionValue, currentRegionKey, err = getRegionForYaml(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "cn-north-7", currentRegionValue.Value)
	assert.Equal(t, config.RegionWithCli, currentRegionKey)

	delete(ctx.InputParams, config.RegionWithCli)
	delete(ctx.InputParams, config.Region)
	ctx.InputParams[config.ProfileFieldWithCli] = &meta.InputParam{Value: "notExistForRegionTest", HasParsed: true}
	currentRegionValue, currentRegionKey, err = getRegionForYaml(ctx)
	assert.NotNil(t, err)
	assert.Empty(t, currentRegionValue.Value)
	assert.Empty(t, currentRegionKey)
	delete(ctx.InputParams, config.ProfileFieldWithCli)
	ctx.InputParams[config.Region] = &meta.InputParam{Value: "cn-north-7", HasParsed: true}

	ctx.Command.Service = "RDS"
	ctx.Command.Operation = "CreateInstance/v3"
	ctx.Command.IsAutoComplete = false
	ctx.Command.IsHelp = false
	currentRegionValue, currentRegionKey, err = getRegionForYaml(ctx)
	assert.NotNil(t, err)
}

func TestSetArray(t *testing.T) {
	bodyMap := make([]interface{}, 0)
	assert.Equal(t, []interface{}{}, setArray(bodyMap))

	bodyMap = append(bodyMap, map[interface{}]interface{}{"id": "11", "type": 0})
	assert.Equal(t, []interface{}{map[string]interface{}{"id": "11", "type": 0}}, setArray(bodyMap))

	bodyMap[0] = []interface{}{"id"}
	assert.Equal(t, []interface{}{[]interface{}{"id"}}, setArray(bodyMap))
}

func TestProcessServiceCommand(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn},
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "ImportApiIntoApiGroup"
	ctx.Command.IsHelp = true
	ctx.Write = write
	ctx.InputParams = meta.InputParams{model.ParamHelp: &meta.InputParam{Value: util.NullString, HasParsed: true}}
	processServiceCommand(ctx)
	assert.NotNil(t, ctx.Command.Definition)

	ctx.Command.IsHelp = false
	ctx.InputParams = meta.InputParams{
		config.RegionWithCli:                    &meta.InputParam{Value: "br-iaas-odin1", HasParsed: true},
		"paths.a.b.parameters.1.ip_address":     &meta.InputParam{Value: "Basic address", HasParsed: true},
		"paths.a.b.parameters.1.ipv6_bandwidth": &meta.InputParam{Value: "0", HasParsed: true},
		"paths.a.b.responses.c.ipv6_enable":     &meta.InputParam{Value: "testEnable", HasParsed: true},
		config.ConnectTimeout:                   &meta.InputParam{Value: "5", HasParsed: true},
		config.ReadTimeout:                      &meta.InputParam{Value: "13", HasParsed: true},
		config.ReadTimeoutWithCli:               &meta.InputParam{Value: "13", HasParsed: true}}
	processServiceCommand(ctx)
	assert.NotEmpty(t, ctx.BodyParams)

	delete(ctx.InputParams, config.ReadTimeoutWithCli)
	ctx.InputParams[config.ConnectTimeoutWithCli] = &meta.InputParam{Value: "0", IsCustom: false, IsEncrypt: false, HasParsed: true}
	processServiceCommand(ctx)
	assert.Equal(t, "13", ctx.InputParams[config.ReadTimeout].Value)

	ctx.Command.Service = "projectman"
	ctx.Command.Operation = "listprojectsV4/V4"
	ctx.InputParams = meta.InputParams{config.RegionWithCli: &meta.InputParam{Value: "cn-north-7", HasParsed: true}}
	processServiceCommand(ctx)
	assert.NotEmpty(t, ctx.Command.ServiceCategory)
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestRestoringEmptyValue(t *testing.T) {
	param := map[string]interface{}{
		"body": map[string]interface{}{
			"port": map[string]interface{}{
				"network_id": "testNetworkId",
				"binding:profile": map[string]interface{}{
					"paramKey": util.ParamWithEmptyValue,
				},
			},
		},
	}
	expect := map[string]interface{}{
		"body": map[string]interface{}{
			"port": map[string]interface{}{
				"network_id": "testNetworkId",
				"binding:profile": map[string]interface{}{
					"paramKey": util.NullString,
				},
			},
		},
	}
	result := restoringEmptyValue(param)
	assert.Equal(t, expect, result)
	assert.Equal(t, expect, restoringEmptyValue(expect))
}

func TestAddBodyPrefix(t *testing.T) {
	assert.Equal(t, "body.test", addBodyPrefix("test"))
}

func TestRestInvoke(t *testing.T) {
	preRequest := &meta.CLIRequest{HostList: []string{"test.com"}}
	debugPreRequest := &meta.CLIDebugRequest{HostList: []string{"test"}}
	profile := &config.Profile{RetryCount: 0}
	rsp, err := restInvoke(preRequest, debugPreRequest, profile, write)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, "host build error")))
	assert.Nil(t, rsp)

	preRequest.AuthMode = []meta.AuthMode{meta.AkSk}
	preRequest.Body = []string{"test"}
	rsp, err = restInvoke(preRequest, debugPreRequest, profile, write)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, "invalid request data")))
	assert.Nil(t, rsp)

	preRequest.Body = "test"
	preRequest.Headers = meta.InputParams{config.XAuthTokenWithCli: &meta.InputParam{Value: "token", HasParsed: true}}
	rsp, err = restInvoke(preRequest, debugPreRequest, profile, write)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, "parse \"://test.com\": missing protocol scheme")))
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

func TestRecordNonEndingError(t *testing.T) {
	resp := &http.Response{Header: map[string][]string{}, Body: ioutil.NopCloser(bytes.NewBufferString("test"))}
	recordNonEndingError(resp)
	resp.Header = map[string][]string{"Content-Type": {xmlContentType}}
	recordNonEndingError(resp)
	resp.Header = map[string][]string{"Content-Type": {"application/zip"}}
	recordNonEndingError(resp)
	resp.Header = map[string][]string{"Content-Type": {htmlContentType}}
	recordNonEndingError(resp)
}

func TestTransformMap(t *testing.T) {
	outputMap := transformMap(nil)
	assert.Nil(t, outputMap)

	inputMap := map[interface{}]interface{}{}
	outputMap = transformMap(inputMap)
	assert.Len(t, outputMap, 0)
	inputMap["test"] = map[interface{}]interface{}{true: "test"}
	outputMap = transformMap(inputMap)
	assert.Equal(t, map[string]interface{}{"test": map[string]interface{}{util.TrueStr: "test"}}, outputMap)

	inputMap["test"] = []interface{}{map[interface{}]interface{}{true: "test"}}
	outputMap = transformMap(inputMap)
	assert.Equal(t, map[string]interface{}{"test": []interface{}{map[string]interface{}{util.TrueStr: "test"}}}, outputMap)
	delete(inputMap, "test")

	inputMap[1] = map[bool]interface{}{
		true: "ff", false: 3.3,
	}
	inputMap[true] = map[float64]interface{}{
		2.1: "ff",
	}
	outputMap = transformMap(inputMap)
	except := map[string]interface{}{
		"1":          map[bool]interface{}{true: "ff", false: 3.3},
		util.TrueStr: map[float64]interface{}{2.1: "ff"},
	}
	assert.Equal(t, except, outputMap)
}

func TestGetRequestTemplateBody(t *testing.T) {
	mapBody, err := getRequestTemplateBody(nil)
	assert.Nil(t, err)
	assert.Nil(t, mapBody)

	apiDefinition := &meta.ApiDefinition{Request: meta.CLIRequest{Body: util.NullString}}
	mapBody, err = getRequestTemplateBody(apiDefinition)
	assert.Nil(t, err)
	assert.Nil(t, mapBody)

	apiDefinition = &meta.ApiDefinition{Request: meta.CLIRequest{Body: "test"}}
	mapBody, err = getRequestTemplateBody(apiDefinition)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "invalid character")
	}
	assert.Equal(t, map[string]interface{}{}, mapBody)

	apiDefinition = &meta.ApiDefinition{Request: meta.CLIRequest{Body: "{\"test\": \"test\"}"}}
	mapBody, err = getRequestTemplateBody(apiDefinition)
	assert.Nil(t, err)
	assert.Equal(t, map[string]interface{}{"body": map[string]interface{}{"test": "test"}}, mapBody)

	apiDefinition = &meta.ApiDefinition{Request: meta.CLIRequest{Body: map[interface{}]interface{}{"test": "test"}}}
	mapBody, err = getRequestTemplateBody(apiDefinition)
	assert.Nil(t, err)
	assert.Equal(t, map[string]interface{}{"body": map[string]interface{}{"test": "test"}}, mapBody)

	apiDefinition = &meta.ApiDefinition{Request: meta.CLIRequest{Body: []interface{}{"test"}}}
	mapBody, err = getRequestTemplateBody(apiDefinition)
	assert.Nil(t, err)
	assert.Equal(t, map[string]interface{}{"body": []interface{}{"test"}}, mapBody)
}

func TestPromptUpdate(t *testing.T) {
	timeRecordFile := config.TimeRecordFile{}
	timeBytes, err := json.Marshal(timeRecordFile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	path := filepath.Join(meta.RootPath, meta.TimeRecordFile)
	err = ioutil.WriteFile(path, timeBytes, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	promptUpdate()
	b, err := ioutil.ReadFile(path)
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

func TestHandleObsCommand(t *testing.T) {
	input := []string{util.CliShortName, model.ObsOperate, config.Help}
	util.Station = "ecloud"
	handleObsCommand(input)
	util.Station = "cn"
	util.InteractiveMode = true
	handleObsCommand(input)
	util.InteractiveMode = false
	input[2] = model.UpdateOperate
	handleObsCommand(input)
}

func TestNeedSkpParam(t *testing.T) {
	command := &model.Command{}
	assert.True(t, needSkpParam(command))
	command.Service = model.UpdateOperate
	assert.True(t, needSkpParam(command))
	command.Service = model.ConfigureOperate
	assert.False(t, needSkpParam(command))
	command.Service = "ConfiGure"
	assert.False(t, needSkpParam(command))
	command.Service = model.MetaOperate
	assert.False(t, needSkpParam(command))
	command.Operation = config.ClearOperation
	assert.False(t, needSkpParam(command))
	command.Operation = config.DownloadOperation
	assert.True(t, needSkpParam(command))
	command.IsHelp = true
	assert.False(t, needSkpParam(command))
}

func TestGetContentType(t *testing.T) {
	response := &http.Response{Header: http.Header{}}
	contentType := getContentType(response)
	assert.Empty(t, contentType)
	response.Header["Content-Type"] = []string{"test"}
	contentType = getContentType(response)
	assert.Equal(t, "test", contentType)
}

func TestProcessResponse(t *testing.T) {
	ctx := &model.Context{Command: &model.Command{Output: &util.OutputInfo{}}}
	processResponse(nil, ctx)
	response := &http.Response{Body: io.NopCloser(strings.NewReader(util.NullString))}
	processResponse(response, ctx)

	response.Header = http.Header{"Content-Type": []string{"application/xml"}}
	response.StatusCode = 203
	processResponse(response, ctx)
	response.Header.Del("Content-Type")
	response.StatusCode = 500
	processResponse(response, ctx)
	response.Header["X-Request-Id"] = []string{"test"}
	response.StatusCode = 700
	processResponse(response, ctx)
	response.Header["Content-Type"] = []string{"test"}
	processResponse(response, ctx)
}

func TestBuildCommand(t *testing.T) {
	command := &model.Command{}
	params := buildCommand(command, []string{})
	assert.Equal(t, []string{}, params)
	params = buildCommand(command, []string{util.CliShortName, "--help"})
	assert.Equal(t, []string{"--help"}, params)
	params = buildCommand(command, []string{util.CliShortName, "ecs", "--help"})
	assert.Equal(t, []string{"--help"}, params)
	assert.Equal(t, "ecs", command.Service)
	assert.Empty(t, command.Operation)
	params = buildCommand(command, []string{util.CliShortName, "ecs", "test", "--help"})
	assert.Equal(t, []string{"--help"}, params)
	assert.Equal(t, "ecs", command.Service)
	assert.Equal(t, "test", command.Operation)
}
