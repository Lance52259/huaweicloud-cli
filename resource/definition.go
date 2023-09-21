// Package resource
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package resource

import (
	"hwcloudcli/model"
	"hwcloudcli/util"
)

var (
	ApiExplorerDomain  string
	ApiDiagnosisDomain string
	servicesUrl        string
	versionListUrl     string
	apiListUrl         string
	endPointsUrl       string
	apiUrl             string
	ErrCenterSolUrl    string // 接口调用失败时，获取解决方案列表
	ApiDiagnosisSolUrl string
)

var (
	apiParamMap      = make(map[string]interface{})
	apiParamRefChain []string // 记录解析api参数过程中的参数调用链，防止参数循环引用
)

const (
	XmlContentType      = "application/xml"
	AddSign             = "&"
	groupsStr           = "groups"
	MultiOpsStandardLen = 2
	typeStr             = "type"
	inStr               = "in"
	minLength           = "minLength"
	maxLength           = "maxLength"
	pattern             = "pattern"
	minItems            = "minItems"
	maxItems            = "maxItems"
	maximum             = "maximum"
	minimum             = "minimum"
	openApiV3           = "3"
)

const (
	tagPaths                = "paths"
	tagConsumes             = "consumes"
	tagGroupId              = "group_id"
	tagEnum                 = "enum"
	tagBasePath             = "base_path"
	tagXApiExplorerAuth     = "x-apiexplorer-auth"
	tagParameters           = "parameters"
	tagRequestBody          = "requestBody"
	tagContent              = "content"
	tagSchema               = "schema"
	tagRef                  = "$ref"
	tagProperties           = "properties"
	tagAdditionalProperties = "additionalProperties"
	tagItems                = "items"
	tagIn                   = "in"
	tagDescription          = "description"
	tagFormat               = "format"
	tagXObfuscated          = "x-obfuscated"
	tagType                 = "type"
	tagObject               = "object"
	tagRequired             = "required"
	tagAllOf                = "allOf"
	TagAnyOf                = "anyOf"
	tagNot                  = "not"
	tagName                 = "name"
	tagMethod               = "method"
	tagCollectionFormat     = "collectionFormat"
	tagStyle                = "style"
	tagExplode              = "explode"
	TagXml                  = "xml"
	TagOneOf                = "oneOf"
	TagBody                 = "body"
	refPrefix               = "#/"
	quoteSeparator          = `"`
)

var (
	requestMethodList = []string{util.GetMethod, util.PostMethod, util.PutMethod, util.PatchMethod, util.DeleteMethod,
		util.HeadMethod, util.OptionsMethod, util.TraceMethod}
	numberTypeList = []string{string(model.IntegerType), string(model.NumberType), string(model.FloatType)}
	arrayParamType = []string{string(model.StringType), string(model.IntegerType), string(model.ObjectType),
		string(model.NumberType), string(model.FloatType), string(model.BooleanType)}
)
