// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package model

import (
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"strings"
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

// GenerateApiSkeleton 生成API参数骨架
func (c *Command) GenerateApiSkeleton() error {
	if len(c.Params) == 0 {
		util.Infoln(util.GetMessage(util.MSG_JSON_SKELETON_NO_PARAM_TIPS))
		return nil
	}
	sf := newSkeletonFile()
	if err := sf.generateSkeleton(c.Params, c.Request, c.Service); err != nil {
		return err
	}
	return sf.saveFile(c.Service, c.Operation)
}

func (sf *skeletonFile) generateSkeleton(params []common.InnerParam, cliReq CLIRequest, service string) error {
	reqBody, err := GetRequestTemplateBody(cliReq)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_REQUEST_BODY_PARSE_ERROR, err.Error()))
	}
	if reqBody != nil {
		sf.params.Body = reqBody
	}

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
	var err error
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
		err = sf.buildBody(p)
	}
	return err
}

// 根据当前参数构建JSON骨架的Header参数的描述信息
func (sf *skeletonFile) buildHeader(p common.InnerParam) {
	name := p.ParamName
	if IsArrayParamType(p.ParamType) {
		name = strings.TrimSuffix(p.ParamName, util.Separator+util.ParamArray)
	}
	sf.params.Header[name] = assignNonBodyDefault(p)
	sf.docs.Header[name] = assignDoc(p)
}

// 根据当前参数构建JSON骨架的Path参数的描述信息
func (sf *skeletonFile) buildPath(p common.InnerParam) {
	name := p.ParamName
	if IsArrayParamType(p.ParamType) {
		name = strings.TrimSuffix(p.ParamName, util.Separator+util.ParamArray)
	}
	sf.params.Path[name] = assignNonBodyDefault(p)
	sf.docs.Path[name] = assignDoc(p)
}

// 根据当前参数构建JSON骨架的Query参数的描述信息
func (sf *skeletonFile) buildQuery(p common.InnerParam) {
	name := p.ParamName
	if IsArrayParamType(p.ParamType) {
		name = strings.TrimSuffix(p.ParamName, util.Separator+util.ParamArray)
	}
	sf.params.Query[name] = assignNonBodyDefault(p)
	sf.docs.Query[name] = assignDoc(p)
}

// 根据当前参数构建JSON骨架的FormData参数的描述信息
func (sf *skeletonFile) buildFormData(p common.InnerParam) {
	name := p.ParamName
	if IsArrayParamType(p.ParamType) {
		name = strings.TrimSuffix(p.ParamName, util.Separator+util.ParamArray)
	}
	sf.params.FormData[name] = assignNonBodyDefault(p)
	sf.docs.FormData[name] = assignDoc(p)
}

// 根据当前参数构建JSON骨架的Cookie参数的描述信息
func (sf *skeletonFile) buildCookie(p common.InnerParam) {
	name := p.ParamName
	if IsArrayParamType(p.ParamType) {
		name = strings.TrimSuffix(p.ParamName, util.Separator+util.ParamArray)
	}
	sf.params.Cookie[name] = assignNonBodyDefault(p)
	sf.docs.Cookie[name] = assignDoc(p)
}

// 根据当前参数构建JSON骨架的Body参数的描述信息
func (sf *skeletonFile) buildBody(p common.InnerParam) error {
	var err error
	// sf.params.Body, err = buildBody(sf.params.Body, p, 0, skeletonParamBody)
	sf.docs.Body, err = buildBody(sf.docs.Body, p, 0, skeletonDocBody)
	return err
}

func assignNonBodyDefault(p common.InnerParam) interface{} {
	skeletonValue := AssignDefault(p)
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
		return util.IsElemInSliceIgnoreCase(param.ParamName, []string{config.XAuthToken, HeaderDate, util.HeaderContentType})
	}
	return util.IsElemInSliceIgnoreCase(param.ParamName, []string{config.XAuthToken, HeaderAuthorization, HeaderDate, util.HeaderContentType})
}

// GetRequestTemplateBody 获取API请求的模板body体,部分API可能没有body体
func GetRequestTemplateBody(cliReq CLIRequest) (interface{}, error) {
	var err error
	if cliReq.Body == nil {
		return nil, nil
	}
	if bodyStr, ok := cliReq.Body.(string); ok {
		if bodyStr == util.NullString {
			// body是空字符串时,反序列化会报错,故避免执行反序列化
			return util.NullString, nil
		}
		var body interface{}
		if err = util.ConvertStrToMap(bodyStr, &body); err != nil {
			util.CLIDebug("Failed to obtain request template body.")
		} else {
			return body, nil
		}
	} else if bodyMap, ok := cliReq.Body.(map[string]interface{}); ok {
		return bodyMap, nil
	} else if bodyArray, ok := cliReq.Body.([]interface{}); ok {
		return bodyArray, nil
	}
	return nil, err
}

// 以"service_operation(_version).json"保存骨架文件
func (sf *skeletonFile) saveFile(service, operation string) error {
	pByte, err := util.ToDefaultStyleByte(sf.params)
	if err != nil {
		util.CLIDebug(util.MSG_JSON_SKELETON_GENERATE_ERROR + err.Error())
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, err.Error()))
	}
	dByte, err := util.ToDefaultStyleByte(sf.docs)
	if err != nil {
		util.CLIDebug(util.MSG_JSON_SKELETON_GENERATE_ERROR + err.Error())
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, err.Error()))
	}
	filePath, err := util.GetDownloadPath(util.NullString, service+util.Underscore+strings.ReplaceAll(operation, util.RefSeparator, util.Underscore), common.JsonSuffix)
	if err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, err.Error()))
	}
	resultByte := append(pByte, sf.splitMsg...)
	resultByte = append(resultByte, dByte...)
	if err = util.WriteFileWithLock(filePath, resultByte); err != nil {
		util.CLIDebug(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, err.Error()))
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, err.Error()))
	}
	util.Infoln(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_SAVE_SUCCESS, filePath))
	return nil
}
