// Package resource
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package resource

import (
	"github.com/c-bata/go-prompt"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"math"
)

var (
	ApiExplorerDomain  string
	NemoDomain         string
	servicesUrl        string
	versionListUrl     string
	apiListUrl         string
	endPointsUrl       string
	apiUrl             string
	ErrCenterSolUrl    string // 接口调用失败时，获取解决方案列表
	ApiDiagnosisSolUrl string // 调用API诊断接口，获取解决方案
	ReportUrl          string // 记录用户命令
)

var (
	apiParamMap      = make(map[string]interface{})
	apiParamRefChain []string // 记录解析api参数过程中的参数调用链，防止参数循环引用
)

const (
	XmlContentType                   = "application/xml"
	AddSign                          = "&"
	groupsStr                        = "groups"
	MultiOpsStandardLen              = 2
	typeStr                          = "type"
	minLength                        = "minLength"
	maxLength                        = "maxLength"
	pattern                          = "pattern"
	minItems                         = "minItems"
	maxItems                         = "maxItems"
	maximum                          = "maximum"
	minimum                          = "minimum"
	openApiV3                        = "3"
	tagPaths                         = "paths"
	tagConsumes                      = "consumes"
	tagGroupId                       = "group_id"
	tagEnum                          = "enum"
	tagBasePath                      = "base_path"
	tagXApiExplorerAuth              = "x-apiexplorer-auth"
	tagParameters                    = "parameters"
	tagRequestBody                   = "requestBody"
	tagContent                       = "content"
	tagSchema                        = "schema"
	tagRef                           = "$ref"
	tagProperties                    = "properties"
	tagAdditionalProperties          = "additionalProperties"
	tagItems                         = "items"
	tagIn                            = "in"
	tagDescription                   = "description"
	tagFormat                        = "format"
	tagXObfuscated                   = "x-obfuscated"
	tagType                          = "type"
	tagObject                        = "object"
	tagRequired                      = "required"
	tagAllOf                         = "allOf"
	TagAnyOf                         = "anyOf"
	TagOneOf                         = "oneOf"
	tagNot                           = "not"
	tagName                          = "name"
	tagMethod                        = "method"
	tagCollectionFormat              = "collectionFormat"
	tagStyle                         = "style"
	tagExplode                       = "explode"
	TagXml                           = "xml"
	TagBody                          = "body"
	refPrefix                        = "#/"
	quoteSeparator                   = `"`
	metaDataExpireTime         int64 = 60 * 60 * 24 // 一天
	flowControlErrorStatusCode       = 429          // 触发APIExplorer服务流控错误码
)

var (
	requestMethodList = []string{util.GetMethod, util.PostMethod, util.PutMethod, util.PatchMethod, util.DeleteMethod,
		util.HeadMethod, util.OptionsMethod, util.TraceMethod}
	numberTypeList = []string{string(model.IntegerType), string(model.NumberType), string(model.FloatType)}
	arrayParamType = []string{string(model.StringType), string(model.IntegerType), string(model.ObjectType),
		string(model.NumberType), string(model.FloatType), string(model.BooleanType)}
)

var (
	cliDataExpireTime = map[CacheType]int64{
		ServiceCacheType:   metaDataExpireTime,
		OperationCacheType: metaDataExpireTime,
		ParamCacheType:     math.MaxInt64, // 长期有效
		EndpointCacheType:  metaDataExpireTime,
	}
)

type CacheType string

const (
	ServiceCacheType   CacheType = "FC_SERVICES"
	OperationCacheType CacheType = "FC_OPERATION"
	ParamCacheType     CacheType = "FC_PARAMS"
	EndpointCacheType  CacheType = "FC_ENDPOINT"
)

type (
	ServiceList struct {
		Description  string              `json:"description"`
		UpdateTime   int64               `json:"updateTime"`
		Items        []ServiceDefinition `json:"items,omitempty"`
		GlobalServer []string            `json:"globalServer,omitempty"`
	}

	ServiceDefinition struct {
		Service  prompt.Suggest
		Category string
		IsGlobal bool
	}

	OperationList struct {
		UpdateTime int64                          `json:"updateTime"`
		IsMultiple bool                           `json:"isMultiple"`
		ApiList    map[string]OperationDefinition `json:"apiList,omitempty"`
	}

	OperationDefinition struct {
		Name     string
		Versions []string
		Suggests map[string]string
	}

	VersionDefinition struct {
		Count             uint16
		IsMultipleVersion bool
		Versions          []interface{}
	}

	EndpointList struct {
		Service    string               `json:"service"`
		GroupList  []EndpointDefinition `json:"groupInfo"`
		UpdateTime int64                `json:"updateTime"`
	}

	EndpointDefinition struct {
		Region    string   `json:"region"`
		GroupId   string   `json:"groupId"`
		Endpoint  string   `json:"endpoint,omitempty"`
		Endpoints []string `json:"endpoints,omitempty"`
	}

	ApiDefinition struct {
		Params      []common.InnerParam
		Description string
		Request     model.CLIRequest
		GroupId     string
		UpdateTime  int64
		CLIVersion  string
	}
)
