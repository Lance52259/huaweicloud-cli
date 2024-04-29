// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"math"
	"strings"
)

type BodyType int

const (
	skeletonParam BodyType = iota // skeleton的param的body体
	skeletonDoc                   // skeleton的doc的body体
)

func newSkeletonFile() *skeletonFile {
	return &skeletonFile{
		params:   newSkeleton(),
		splitMsg: util.NewlineSeparator + util.GetMessage(util.MSG_JSON_SKELETON_IN_FILE_TIPS) + util.NewlineSeparator,
		docs:     newSkeleton(),
	}
}

func newSkeleton() *Skeleton {
	return &Skeleton{
		Header:   make(map[string]interface{}),
		Path:     make(map[string]interface{}),
		Query:    make(map[string]interface{}),
		FormData: make(map[string]interface{}),
		Cookie:   make(map[string]interface{}),
	}
}

func buildSkeletonBody(body interface{}, p common.InnerParam, i int, bt BodyType) (interface{}, error) {
	if i >= len(p.Name) {
		return assignSkeletonValue(p, bt), nil
	}
	name := p.Name[i]
	if name == util.ParamArray {
		if body == nil {
			child, err := buildSkeletonBody(nil, p, i+1, bt)
			return []interface{}{child}, err
		}
		parentArr, ok := body.([]interface{})
		if !ok || len(parentArr) <= 0 {
			return body, util.UseTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.GetParamName(), name)))
		}
		child, err := buildSkeletonBody(parentArr[0], p, i+1, bt)
		parentArr[0] = child
		return parentArr, err
	}
	if name == util.ParamObject {
		name = util.NullString
	}
	if body == nil {
		child, err := buildSkeletonBody(nil, p, i+1, bt)
		return map[string]interface{}{name: child}, err
	}
	parentMap, ok := body.(map[string]interface{})
	if !ok {
		return body, util.UseTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.GetParamName(), p.Name[i])))
	}
	if objMap, ok := parentMap[name]; ok {
		child, err := buildSkeletonBody(objMap, p, i+1, bt)
		parentMap[name] = child
		return parentMap, err
	}
	child, err := buildSkeletonBody(nil, p, i+1, bt)
	parentMap[name] = child
	return parentMap, err
}

func assignSkeletonValue(p common.InnerParam, bt BodyType) interface{} {
	switch bt {
	case skeletonParam:
		return assignDefault(p)
	case skeletonDoc:
		return assignDoc(p)
	default:
		return assignDefault(p)
	}
}

// 给参数赋值其默认值:优先给参数赋值yaml中定义的默认值,或根据其数据类型赋值
func assignDefault(p common.InnerParam) interface{} {
	if DefaultValueValid(p.Default) {
		return p.Default
	}
	switch GetRowParamType(p.ParamType) {
	case string(StringType), string(FileType):
		return util.NullString
	case string(IntegerType):
		return 0
	case string(FloatType), string(NumberType):
		return 0.0
	case string(BooleanType):
		return false
	case string(ObjectType):
		return make(map[string]interface{})
	default:
		return util.NullString
	}
}

func DefaultValueValid(defaultValue interface{}) bool {
	return defaultValue != nil && defaultValue != util.NullString && defaultValue != `""` && defaultValue != `"'`
}

// 给skeleton的doc的body参数赋值
func assignDoc(p common.InnerParam) interface{} {
	return common.InnerParam{
		Required:  p.Required,
		ParamType: GetRowParamType(p.ParamType),
		Usage:     p.Usage,
		Default:   p.Default,
		EnumValue: p.EnumValue,
		MinLength: getBodyDocMin(p.MinLength),
		MaxLength: getBodyDocMax(p.MaxLength),
		MinItems:  getBodyDocMin(p.MinItems),
		MaxItems:  getBodyDocMax(p.MaxItems),
		Minimum:   getBodyDocMin(p.Minimum),
		Maximum:   getBodyDocMax(p.Maximum),
		Pattern:   p.Pattern,
		SpecType:  p.SpecType,
	}
}

func getBodyDocMin(min float64) float64 {
	if min == math.MinInt64 {
		return 0
	}
	return min
}

func getBodyDocMax(max float64) float64 {
	if max == math.MaxInt64 {
		return 0
	}
	return max
}

// GenerateApiSkeleton 生成API参数骨架
func (c *Command) GenerateApiSkeleton() error {
	if len(c.Params) == 0 {
		util.Infoln(util.GetMessage(util.MSG_JSON_SKELETON_NO_PARAM_TIPS))
		return nil
	}
	sf := newSkeletonFile()
	if err := sf.generateSkeleton(c.Params, c.Service); err != nil {
		return err
	}
	return sf.saveFile(c.Service, c.Operation)
}

func (sf *skeletonFile) generateSkeleton(params []common.InnerParam, service string) error {
	var err error
	for _, p := range params {
		if IsHiddenParams(p, service) {
			continue
		}
		if err = sf.buildByPosition(p); err != nil {
			return err
		}
	}
	return nil
}

func (sf *skeletonFile) buildByPosition(p common.InnerParam) error {
	switch p.Position {
	case ParamPositionHeader:
		sf.buildHeader(p)
	case ParamPositionPath:
		sf.buildPath(p)
	case ParamPositionQuery:
		sf.buildQuery(p)
	case ParamPositionFormData:
		sf.buildFormData(p)
	case ParamPositionCookie:
		sf.buildCookie(p)
	case ParamPositionBody:
		return sf.buildBody(p)
	default:
		return nil
	}
	return nil
}

// 根据当前参数构建JSON骨架的Header参数的描述信息
func (sf *skeletonFile) buildHeader(p common.InnerParam) {
	name := GetNonBodyParamName(p)
	sf.params.Header[name] = assignSkeletonNonBody(p, skeletonParam)
	sf.docs.Header[name] = assignSkeletonNonBody(p, skeletonDoc)
}

// 根据当前参数构建JSON骨架的Path参数的描述信息
func (sf *skeletonFile) buildPath(p common.InnerParam) {
	name := GetNonBodyParamName(p)
	sf.params.Path[name] = assignSkeletonNonBody(p, skeletonParam)
	sf.docs.Path[name] = assignSkeletonNonBody(p, skeletonDoc)
}

// 根据当前参数构建JSON骨架的Query参数的描述信息
func (sf *skeletonFile) buildQuery(p common.InnerParam) {
	name := GetNonBodyParamName(p)
	sf.params.Query[name] = assignSkeletonNonBody(p, skeletonParam)
	sf.docs.Query[name] = assignSkeletonNonBody(p, skeletonDoc)
}

// 根据当前参数构建JSON骨架的FormData参数的描述信息
func (sf *skeletonFile) buildFormData(p common.InnerParam) {
	name := GetNonBodyParamName(p)
	sf.params.FormData[name] = assignSkeletonNonBody(p, skeletonParam)
	sf.docs.FormData[name] = assignSkeletonNonBody(p, skeletonDoc)
}

// 根据当前参数构建JSON骨架的Cookie参数的描述信息
func (sf *skeletonFile) buildCookie(p common.InnerParam) {
	name := GetNonBodyParamName(p)
	sf.params.Cookie[name] = assignSkeletonNonBody(p, skeletonParam)
	sf.docs.Cookie[name] = assignSkeletonNonBody(p, skeletonDoc)
}

func GetNonBodyParamName(p common.InnerParam) string {
	if p.Position != ParamPositionBody && IsArrayParamType(p.ParamType) {
		if len(p.Name) == 2 && p.Name[1] == util.ParamArray {
			return p.Name[0]
		}
		util.CliLogError(fmt.Sprintf("Failed to get %s position array parameter name when using. the param is %s.", p.Position, p.GetParamName()))
	}
	return p.GetParamName()
}

// 根据当前参数构建JSON骨架的Body参数的描述信息
func (sf *skeletonFile) buildBody(p common.InnerParam) error {
	var err error
	if p.IsPlaceholder {
		sf.params.Body = assignSkeletonValue(p, skeletonParam)
		sf.docs.Body = assignSkeletonValue(p, skeletonDoc)
		return nil
	}
	if sf.params.Body, err = buildSkeletonBody(sf.params.Body, p, 0, skeletonParam); err != nil {
		return err
	}
	sf.docs.Body, err = buildSkeletonBody(sf.docs.Body, p, 0, skeletonDoc)
	return err
}

func assignSkeletonNonBody(p common.InnerParam, bt BodyType) interface{} {
	skeletonValue := assignSkeletonValue(p, bt)
	if IsArrayParamType(p.ParamType) {
		return []interface{}{skeletonValue}
	}
	return skeletonValue
}

// IsHiddenParams 不需展示部分可以自动补全的参数
func IsHiddenParams(param common.InnerParam, service string) bool {
	if param.Position != ParamPositionHeader {
		return false
	}
	if util.IsElemInSliceIgnoreCase(service, []string{meetingServer}) {
		return util.IsElemInSliceIgnoreCase(param.GetParamName(), []string{config.XAuthTokenOldParam, HeaderDate, util.HeaderContentType})
	}
	return util.IsElemInSliceIgnoreCase(param.GetParamName(), []string{config.XAuthTokenOldParam, HeaderAuthorization, HeaderDate, util.HeaderContentType})
}

// 以"service_operation(_version)_cn-timestamp.json"保存骨架文件
func (sf *skeletonFile) saveFile(service, operation string) error {
	pByte, err := util.ToDefaultStyleByte(sf.params)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, err.Error()))
	}
	dByte, err := jsonMarshalWithIndent(sf.docs)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, err.Error()))
	}
	filePath, err := util.GetDownloadPath(util.NullString,
		fmt.Sprintf("%s_%s_%s", service, strings.ReplaceAll(operation, util.RefSeparator, util.Underscore), util.GetLangFormHeaderLang()), common.JsonSuffix)
	if err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, err.Error()))
	}
	if filePath == util.NullString {
		util.Infoln(util.GetMessage(util.MSG_JSON_SKELETON_SAVE_CANCELED_TIPS))
		return nil
	}
	resultByte := append(pByte, sf.splitMsg...)
	resultByte = append(resultByte, dByte...)
	if err = util.WriteFileWithLock(filePath, resultByte); err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_WRITE_FILE_ERROR, filePath, err.Error())))
	}
	util.Infoln(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_SAVE_SUCCESS, filePath))
	return nil
}

func jsonMarshalWithIndent(t interface{}) ([]byte, error) {
	buffer := &bytes.Buffer{}
	encoder := json.NewEncoder(buffer)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(t)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	err = json.Indent(&buf, buffer.Bytes(), util.NullString, util.Tabs)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
