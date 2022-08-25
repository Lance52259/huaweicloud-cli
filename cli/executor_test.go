// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	model.OriginRepoUrl = os.Getenv("originRepoUrl")
	defaultIamHost = os.Getenv("defaultIamHost")
	config.DepositoryUrl = os.Getenv("Depository")
	config.ApiExplorerDomain = os.Getenv("Api_Url")
	config.ServicesUrl = config.ApiExplorerDomain + "/v4/products?online_cli=true"
	config.ApiListUrl = config.ApiExplorerDomain + "/v3/apis"
	config.ApiUrl = config.ApiExplorerDomain + "/v4/apis/detail"
	config.EndPointsUrl = config.ApiExplorerDomain + "/v1/groups"
	config.VersionListUrl = config.ApiExplorerDomain + "/v2/versions"
	command := model.InitCommand()
	_ = model.SetDefaultPathLanguageMataMode(command)
	saveTimeRecord(networkPromptType)
	exitCode := m.Run()
	os.Exit(exitCode)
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
	region := &meta.UserParamValue{Value: util.NullString, HasParsed: true}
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

	buildBodyTargetBody = `{
    "body": {
        "paths": {
            "aaaPaths1": {
                "bbbPaths2": {
                    "parameters": [
                        {
                            "ip_address": "192.168.0.128",
                            "ipv6_bandwidth": "f4cef064-c176-xxxx-xxxx-f51c79506666",
                            "ipv6_enable": true,
                            "subnet_id": "157ee789-03ea-xxxx-xxxx-76c92660dd83"
                        },
                        {
                            "ip_address": "192.168.0.111",
                            "ipv6_bandwidth": "f4cef064-c176-xxxx-xxxx-f51c79507777",
                            "ipv6_enable": false,
                            "subnet_id": "157ee789-03ea-xxxx-xxxx-76c92660dd83"
                        }
                    ],
                    "responses": {
                        "qqqResponses1": {
                            "ip_address": "192.168.0.128",
                            "ipv6_bandwidth": "f4cef064-c176-xxxx-xxxx-f51c79506666",
                            "ipv6_enable": true,
                            "subnet_id": "157ee789-03ea-xxxx-xxxx-76c92660dd83"
                        },
                        "qqqResponses2": {
                            "ip_address": "192.168.0.128",
                            "ipv6_bandwidth": "f4cef064-c176-xxxx-xxxx-f51c79506666",
                            "ipv6_enable": false,
                            "subnet_id": "157ee789-xxxx-xxxx-a698-76c92660dd83"
                        }
                    },
                    "schemes": [
                        "dddSchemes1",
                        "dddSchemes2"
                    ],
                    "security": [
                        {
                            "fffSecurity11": [
                                "eee",
                                "rrr"
                            ],
                            "iiiSecurity13": [
                                "ooo"
                            ],
                            "ttttSecurity12": [
                                "yyyy",
                                "uuu"
                            ]
                        },
                        {
                            "pppSecurity21": [
                                "lll"
                            ]
                        }
                    ],
                    "x_apigateway_access_control": [
                        "x-apigateway-access-control1",
                        "x-apigateway-access-control2"
                    ]
                }
            }
        }
    }
    }`

	paramsForTestBuildBody = []string{
		"--paths.aaaPaths1.bbbPaths2.parameters.1.ip_address=192.168.0.128",
		"--paths.aaaPaths1.bbbPaths2.parameters.1.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79506666",
		"--paths.aaaPaths1.bbbPaths2.parameters.1.ipv6_enable=true",
		"--paths.aaaPaths1.bbbPaths2.parameters.1.subnet_id=157ee789-03ea-xxxx-xxxx-76c92660dd83",
		"--paths.aaaPaths1.bbbPaths2.parameters.2.ip_address=192.168.0.111",
		"--paths.aaaPaths1.bbbPaths2.parameters.2.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79507777",
		"--paths.aaaPaths1.bbbPaths2.parameters.2.ipv6_enable=false",
		"--paths.aaaPaths1.bbbPaths2.parameters.2.subnet_id=157ee789-03ea-xxxx-xxxx-76c92660dd83",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ip_address=192.168.0.128",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79506666",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_enable=true",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.subnet_id=157ee789-03ea-xxxx-xxxx-76c92660dd83",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ip_address=192.168.0.128",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ipv6_bandwidth=f4cef064-c176-xxxx-xxxx-f51c79506666",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.ipv6_enable=false",
		"--paths.aaaPaths1.bbbPaths2.responses.qqqResponses2.subnet_id=157ee789-xxxx-xxxx-a698-76c92660dd83",
		"--paths.aaaPaths1.bbbPaths2.schemes.1=dddSchemes1",
		"--paths.aaaPaths1.bbbPaths2.schemes.2=dddSchemes2",
		"--paths.aaaPaths1.bbbPaths2.security.1.fffSecurity11.1=eee",
		"--paths.aaaPaths1.bbbPaths2.security.1.fffSecurity11.2=rrr",
		"--paths.aaaPaths1.bbbPaths2.security.1.ttttSecurity12.1=yyyy",
		"--paths.aaaPaths1.bbbPaths2.security.1.ttttSecurity12.2=uuu",
		"--paths.aaaPaths1.bbbPaths2.security.1.iiiSecurity13.1=ooo",
		"--paths.aaaPaths1.bbbPaths2.security.2.pppSecurity21.1=lll",
		"--paths.aaaPaths1.bbbPaths2.x_apigateway_access_control.1=x-apigateway-access-control1",
		"--paths.aaaPaths1.bbbPaths2.x_apigateway_access_control.2=x-apigateway-access-control2",
	}
)

func TestBuildBody(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, nil)
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "ImportApiIntoApiGroup/v2"
	ctx.Command.IsMultipleVersion = true
	userParams, err := parseInputParamToUserParams(ctx.Command, append(paramsForTestBuildBody, "--cli-region=br-iaas-odin1"))
	assert.Nil(t, err)
	ctx.InputParams = userParams
	region, regionKey, err := getRegionForYaml(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = constructCommand(ctx.Command, region, regionKey)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	bodyMap := make(map[string]interface{})
	err = util.ConvertStrToMap(buildBodyTemplateStr, &bodyMap)
	assert.Nil(t, err)

	templateMap := make(map[string]interface{})
	templateMap[model.ParamPositionBody] = bodyMap
	delete(userParams, config.RegionWithCli)
	objMap, _ := buildBody(userParams, templateMap, ctx.Command.Definition.Params)
	objBodyStr, _ := util.ConvertMapToJsonStr(objMap)

	buildBodyTargetBody = strings.ReplaceAll(buildBodyTargetBody, util.NewlineSeparator, util.NullString)
	buildBodyTargetBody = strings.ReplaceAll(buildBodyTargetBody, util.OneSpaceStr, util.NullString)
	assert.Equal(t, buildBodyTargetBody, objBodyStr)
}

func TestNotNeedPrintBody(t *testing.T) {
	result := notNeedPrintBody("obs", "GetObject")
	assert.True(t, result)
	result = notNeedPrintBody("obs", "AddResource")
	assert.False(t, result)
	result = notNeedPrintBody("HWCloudCliTest", "AddResource")
	assert.False(t, result)
}

func TestIsServerError(t *testing.T) {
	statusCode := 502
	result := isServerError(statusCode)
	assert.True(t, result)

	statusCode = 201
	result = isServerError(statusCode)
	assert.False(t, result)
}

func TestGetRegionForYaml(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "CreateDCSInstance"
	ctx.InputParams = meta.UserParams{
		"project_id": &meta.UserParamValue{Value: "123", HasParsed: true},
		"region":     &meta.UserParamValue{Value: "br-iaas-odin1", HasParsed: true}}
	currentRegionValue, currentRegionKey, err := getRegionForYaml(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "br-iaas-odin1", currentRegionValue.Value)
	assert.Equal(t, config.Region, currentRegionKey)

	ctx.InputParams[config.RegionWithCli] = &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	currentRegionValue, currentRegionKey, err = getRegionForYaml(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "cn-north-7", currentRegionValue.Value)
	assert.Equal(t, config.RegionWithCli, currentRegionKey)

	delete(ctx.InputParams, config.RegionWithCli)
	delete(ctx.InputParams, config.Region)
	ctx.InputParams[config.ProfileFieldWithCli] = &meta.UserParamValue{Value: "notExistForRegionTest", HasParsed: true}
	currentRegionValue, currentRegionKey, err = getRegionForYaml(ctx)
	assert.NotNil(t, err)
	assert.Equal(t, util.NullString, currentRegionValue.Value)
	assert.Equal(t, util.NullString, currentRegionKey)
	delete(ctx.InputParams, config.ProfileFieldWithCli)
	ctx.InputParams[config.Region] = &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}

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
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "ImportApiIntoApiGroup"
	ctx.Command.IsHelp = true
	write.Reset()
	ctx.Write = write
	ctx.InputParams = meta.UserParams{model.ParamHelp: &meta.UserParamValue{Value: util.NullString, HasParsed: true}}
	processServiceCommand(ctx)
	assert.NotNil(t, ctx.Command.Definition)

	ctx.Command.IsHelp = false
	ctx.InputParams = meta.UserParams{
		config.RegionWithCli:                    &meta.UserParamValue{Value: "br-iaas-odin1", HasParsed: true},
		"paths.a.b.parameters.1.ip_address":     &meta.UserParamValue{Value: "Basic xxxxxxxxxxxxxxxxxnMjM0", HasParsed: true},
		"paths.a.b.parameters.1.ipv6_bandwidth": &meta.UserParamValue{Value: "0", HasParsed: true},
		"paths.a.b.responses.c.ipv6_enable":     &meta.UserParamValue{Value: "huuu@cooo", HasParsed: true},
		config.ConnectTimeout:                   &meta.UserParamValue{Value: "5", HasParsed: true},
		config.ReadTimeout:                      &meta.UserParamValue{Value: "13", HasParsed: true},
		config.ReadTimeoutWithCli:               &meta.UserParamValue{Value: "13", HasParsed: true}}
	processServiceCommand(ctx)
	assert.NotEmpty(t, ctx.BodyParams)

	ctx.Write.(*bytes.Buffer).Reset()
	delete(ctx.InputParams, config.ReadTimeoutWithCli)
	ctx.InputParams[config.ConnectTimeoutWithCli] = &meta.UserParamValue{Value: "0", IsCustom: false, IsEncrypt: false, HasParsed: true}
	processServiceCommand(ctx)
	assert.Equal(t, 13, ctx.InputParams[config.ReadTimeout].IntValue)

	ctx.Command.Operation = util.NullString
	ctx.InputParams = meta.UserParams{}
	ctx.Write.(*bytes.Buffer).Reset()
	processServiceCommand(ctx)
	assert.NotEmpty(t, ctx.Command.ServiceCategory)
}

func TestRestoringEmptyValue(t *testing.T) {
	param := map[string]interface{}{
		"body": map[string]interface{}{
			"port": map[string]interface{}{
				"network_id": "a7d98f3c-b42f-460b-96a1-07601e145961",
				"binding:profile": map[string]interface{}{
					"key": "$",
				},
			},
		},
	}
	expect := map[string]interface{}{
		"body": map[string]interface{}{
			"port": map[string]interface{}{
				"network_id": "a7d98f3c-b42f-460b-96a1-07601e145961",
				"binding:profile": map[string]interface{}{
					"key": "",
				},
			},
		},
	}
	result := restoringEmptyValue(param)
	assert.Equal(t, expect, result)
	assert.Equal(t, expect, restoringEmptyValue(expect))
}

func TestTransformMap(t *testing.T) {
	outputMap := transformMap(nil)
	assert.Nil(t, outputMap)

	inputMap := map[interface{}]interface{}{}
	outputMap = transformMap(inputMap)
	assert.Len(t, outputMap, 0)
	inputMap["test"] = map[interface{}]interface{}{true: "test"}
	outputMap = transformMap(inputMap)
	assert.Equal(t, map[string]interface{}{"test": map[string]interface{}{"true": "test"}}, outputMap)

	inputMap["test"] = []interface{}{map[interface{}]interface{}{true: "test"}}
	outputMap = transformMap(inputMap)
	assert.Equal(t, map[string]interface{}{"test": []interface{}{map[string]interface{}{"true": "test"}}}, outputMap)
	delete(inputMap, "test")

	inputMap[1] = map[bool]interface{}{
		true: "ff", false: 3.3,
	}
	inputMap[true] = map[float64]interface{}{
		2.1: "ff",
	}
	outputMap = transformMap(inputMap)
	except := map[string]interface{}{
		"1":    map[bool]interface{}{true: "ff", false: 3.3},
		"true": map[float64]interface{}{2.1: "ff"},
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

func TestNeedSkipParam(t *testing.T) {
	command := &model.Command{}
	assert.True(t, needSkipParam(command))
	command.Service = model.UpdateOperate
	assert.True(t, needSkipParam(command))
	command.Service = model.ConfigureOperate
	assert.False(t, needSkipParam(command))
	command.Service = "ConfiGure"
	assert.False(t, needSkipParam(command))
	command.Service = model.MetaOperate
	assert.False(t, needSkipParam(command))
	command.Operation = config.ClearOperation
	assert.False(t, needSkipParam(command))
	command.Operation = config.DownloadOperation
	assert.True(t, needSkipParam(command))
	command.IsHelp = true
	assert.False(t, needSkipParam(command))
}

func TestSetObjectParamValue(t *testing.T) {
	var aa interface{}
	value := &meta.UserParamValue{
		Value:     "[\"aa\"]",
		IsEncrypt: false,
	}
	upItem := map[string]interface{}{
		"start": aa,
	}
	setObjectParamValue("start", value, upItem)
	assert.EqualValues(t, []interface{}{"aa"}, upItem["start"])

	value = &meta.UserParamValue{
		Value:     "{\"aa\":\"ff\"}",
		IsEncrypt: false,
	}
	setObjectParamValue("start", value, upItem)
	actual := map[string]interface{}{
		"aa": "ff",
	}
	assert.EqualValues(t, actual, upItem["start"])

	value = &meta.UserParamValue{
		Value:     "123",
		IsEncrypt: false,
	}
	setObjectParamValue("start", value, upItem)
	assert.EqualValues(t, 123, upItem["start"])

	value = &meta.UserParamValue{
		Value:     "aa",
		IsEncrypt: false,
	}
	setObjectParamValue("start", value, upItem)
	assert.EqualValues(t, "aa", upItem["start"])

	mode := util.DryRunMode
	util.DryRunMode = true
	value = &meta.UserParamValue{
		Value:     "12345678",
		IsEncrypt: true,
	}
	setObjectParamValue("start", value, upItem)
	assert.EqualValues(t, util.AnonymousString, upItem["start"])
	util.DryRunMode = mode
}

func TestGetContentType(t *testing.T) {
	response := &http.Response{Header: http.Header{}}
	contentType := getContentType(response)
	assert.Equal(t, util.NullString, contentType)
	response.Header["Content-Type"] = []string{"test"}
	contentType = getContentType(response)
	assert.Equal(t, "test", contentType)
}

func TestProcessResponse(t *testing.T) {
	context := &model.Context{Command: &model.Command{Output: &util.OutputInfo{}}}
	processResponse(nil, context)
	response := &http.Response{Body: io.NopCloser(strings.NewReader(util.NullString))}
	processResponse(response, context)

	response.Header = http.Header{"Content-Type": []string{"application/xml"}}
	response.StatusCode = 203
	processResponse(response, context)
	response.Header.Del("Content-Type")
	response.StatusCode = 500
	processResponse(response, context)
	response.Header["X-Request-Id"] = []string{"test"}
	response.StatusCode = 700
	processResponse(response, context)
	response.Header["Content-Type"] = []string{"test"}
	processResponse(response, context)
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
	assert.Equal(t, util.NullString, command.Operation)
	params = buildCommand(command, []string{util.CliShortName, "ecs", "test", "--help"})
	assert.Equal(t, []string{"--help"}, params)
	assert.Equal(t, "ecs", command.Service)
	assert.Equal(t, "test", command.Operation)
}
