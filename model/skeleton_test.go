// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"math"
	"strings"
	"testing"
)

func TestNewSkeleton(t *testing.T) {
	except := &Skeleton{
		Header:   make(map[string]interface{}),
		Path:     make(map[string]interface{}),
		Query:    make(map[string]interface{}),
		FormData: make(map[string]interface{}),
		Cookie:   make(map[string]interface{}),
	}
	assert.Equal(t, except, newSkeleton())
}

func TestNewSkeletonFile(t *testing.T) {
	except := &skeletonFile{
		params:   newSkeleton(),
		splitMsg: util.NewlineSeparator + util.GetMessage(util.MSG_JSON_SKELETON_IN_FILE_TIPS) + util.NewlineSeparator,
		docs:     newSkeleton(),
	}
	assert.Equal(t, except, newSkeletonFile())
}

var (
	apiParam = []common.InnerParam{
		{Name: []string{"X-Client"}, Position: ParamPositionHeader, Required: true, ParamType: string(StringType)},
		{Name: []string{"project_id"}, Position: ParamPositionPath, Required: true, ParamType: string(StringType)},
		{Name: []string{"query_id"}, Position: ParamPositionQuery, Required: true, ParamType: string(StringType)},
		{Name: []string{"formData_id"}, Position: ParamPositionFormData, Required: true, ParamType: string(StringType)},
		{Name: []string{"cookie_id"}, Position: ParamPositionCookie, Required: true, ParamType: string(StringType)},
		{Name: []string{"server", "flavor"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType)},
		{Name: []string{"server", "image"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType)},
		{Name: []string{"server", "name"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType), MinLength: 1, MaxLength: 64},
		{Name: []string{"server", "nics", util.ParamArray, "subnet_id"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType)},
		{Name: []string{"server", "root_volume", "volumetype"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType), EnumValue: []interface{}{"SATA", "SAS", "SSD", "GPSSD", "co-p1", "uh-l1", "ESSD", "GPSSD2", "ESSD2"}},
		{Name: []string{"server", "vpcid"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType), Pattern: "testPattern", MaxLength: math.MaxInt64},
		{Name: []string{"dry_run"}, Position: ParamPositionBody, ParamType: string(BooleanType)},
		{Name: []string{"server", "auto_terminate_time"}, Position: ParamPositionBody, ParamType: string(StringType), MinLength: 8, MaxLength: 26},
		{Name: []string{"server", "data_volumes", util.ParamArray, "cluster_id"}, Position: ParamPositionBody, ParamType: string(StringType), SpecType: "oneOf"},
		{Name: []string{"server", "count"}, Position: ParamPositionBody, ParamType: string(IntegerType), Default: 1, Minimum: 1, Maximum: 500},
		{Name: []string{"server", "data_volumes", util.ParamArray, "cluster_type"}, Position: ParamPositionBody, ParamType: string(StringType), EnumValue: []interface{}{"DSS"}},
		{Name: []string{"server", "data_volumes", util.ParamArray, "extend", "specCode"}, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"server", "data_volumes", util.ParamArray, "extend", "type"}, Position: ParamPositionBody, ParamType: string(NumberType)},
		{Name: []string{"server", "description"}, Position: ParamPositionBody, ParamType: string(StringType), MaxLength: 85},
		{Name: []string{"server", "extend", "CB_CSBS_BACKUP"}, Position: ParamPositionBody, ParamType: string(FloatType), Default: 6.6, Minimum: 5.5, Maximum: 8.8},
		{Name: []string{"server", "extend", "chargingMode"}, Position: ParamPositionBody, ParamType: string(StringType), EnumValue: []interface{}{"prePaid", "postPaid"}},
		{Name: []string{"server", "data_volumes", util.ParamArray, "extend", "resourceType"}, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"server", "metadata", util.ParamObject}, Position: ParamPositionBody, ParamType: string(StringType), MaxLength: 255},
		{Name: []string{"server", "nics", util.ParamArray, "allowed_pairs", util.ParamArray, "ii_address"}, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"server", "nics", util.ParamArray, "allowed_pairs", util.ParamArray, "mc_address"}, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"server", "nics", util.ParamArray, "ii_address"}, Position: ParamPositionBody, ParamType: string(ObjectType)},
		{Name: []string{"server", "nics", util.ParamArray, "iiv6_bandwidth", "id"}, Position: ParamPositionBody, ParamType: string(FileType)},
		{Name: []string{"server", "nics", util.ParamArray, "iiv6_enable"}, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"server", "as.scheduler_hints", "dedicated_host_id"}, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"server", "as.scheduler_hints", "group"}, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"server", "root_volume", "extend", "specCode"}, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"server", "s_groups", util.ParamArray, "id"}, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"server", "server_tags", util.ParamArray, "key"}, Position: ParamPositionBody, ParamType: string(StringType)},
		{Name: []string{"server", "tags", util.ParamArray}, Position: ParamPositionBody, ParamType: string(ArrayStringType), MinItems: 2, MaxItems: 4},
	}

	apiSkeletonBodyParam = map[string]interface{}{
		"dry_run": false,
		"server": map[string]interface{}{
			"as.scheduler_hints": map[string]interface{}{
				"dedicated_host_id": util.NullString,
				"group":             util.NullString},
			"auto_terminate_time": util.NullString,
			"count":               1,
			"data_volumes": []interface{}{map[string]interface{}{
				"cluster_id":   util.NullString,
				"cluster_type": util.NullString,
				"extend": map[string]interface{}{
					"resourceType": util.NullString,
					"specCode":     util.NullString,
					"type":         float64(0)}}},
			"description": util.NullString,
			"extend": map[string]interface{}{
				"CB_CSBS_BACKUP": 6.6,
				"chargingMode":   util.NullString},
			"flavor":   util.NullString,
			"image":    util.NullString,
			"metadata": map[string]interface{}{util.NullString: util.NullString},
			"name":     util.NullString,
			"nics": []interface{}{map[string]interface{}{
				"allowed_pairs": []interface{}{map[string]interface{}{
					"ii_address": util.NullString,
					"mc_address": util.NullString}},
				"ii_address":     map[string]interface{}{},
				"iiv6_bandwidth": map[string]interface{}{"id": util.NullString},
				"iiv6_enable":    util.NullString,
				"subnet_id":      util.NullString}},
			"root_volume": map[string]interface{}{
				"extend": map[string]interface{}{
					"specCode": util.NullString},
				"volumetype": util.NullString},
			"s_groups": []interface{}{map[string]interface{}{
				"id": util.NullString}},
			"server_tags": []interface{}{map[string]interface{}{
				"key": util.NullString}},
			"tags":  []interface{}{util.NullString},
			"vpcid": util.NullString}}

	apiSkeletonBodyDoc = map[string]interface{}{
		"dry_run": common.InnerParam{ParamType: "boolean"},
		"server": map[string]interface{}{
			"as.scheduler_hints": map[string]interface{}{
				"dedicated_host_id": common.InnerParam{ParamType: "string"},
				"group":             common.InnerParam{ParamType: "string"}},
			"auto_terminate_time": common.InnerParam{ParamType: "string", MinLength: 8, MaxLength: 26},
			"count":               common.InnerParam{ParamType: "integer", Default: 1, Minimum: 1, Maximum: 500},
			"data_volumes": []interface{}{map[string]interface{}{
				"cluster_id":   common.InnerParam{ParamType: "string", SpecType: "oneOf"},
				"cluster_type": common.InnerParam{ParamType: "string", EnumValue: []interface{}{"DSS"}},
				"extend": map[string]interface{}{
					"resourceType": common.InnerParam{ParamType: "string"},
					"specCode":     common.InnerParam{ParamType: "string"},
					"type":         common.InnerParam{ParamType: "number"}}}},
			"description": common.InnerParam{ParamType: "string", MaxLength: 85},
			"extend": map[string]interface{}{
				"CB_CSBS_BACKUP": common.InnerParam{ParamType: "float", Default: 6.6, Minimum: 5.5, Maximum: 8.8},
				"chargingMode":   common.InnerParam{ParamType: "string", EnumValue: []interface{}{"prePaid", "postPaid"}}},
			"flavor":   common.InnerParam{Required: true, ParamType: "string"},
			"image":    common.InnerParam{Required: true, ParamType: "string"},
			"metadata": map[string]interface{}{util.NullString: common.InnerParam{ParamType: "string", MaxLength: 255}},
			"name":     common.InnerParam{Required: true, ParamType: "string", MinLength: 1, MaxLength: 64},
			"nics": []interface{}{map[string]interface{}{
				"allowed_pairs": []interface{}{map[string]interface{}{
					"ii_address": common.InnerParam{ParamType: "string"},
					"mc_address": common.InnerParam{ParamType: "string"}}},
				"ii_address":     common.InnerParam{ParamType: "object"},
				"iiv6_bandwidth": map[string]interface{}{"id": common.InnerParam{ParamType: "file"}},
				"iiv6_enable":    common.InnerParam{ParamType: "string"},
				"subnet_id":      common.InnerParam{Required: true, ParamType: "string"}}},
			"root_volume": map[string]interface{}{
				"extend": map[string]interface{}{
					"specCode": common.InnerParam{ParamType: "string"}},
				"volumetype": common.InnerParam{Required: true, ParamType: "string", EnumValue: []interface{}{"SATA", "SAS", "SSD", "GPSSD", "co-p1", "uh-l1", "ESSD", "GPSSD2", "ESSD2"}}},
			"s_groups": []interface{}{map[string]interface{}{
				"id": common.InnerParam{ParamType: "string"}}},
			"server_tags": []interface{}{map[string]interface{}{
				"key": common.InnerParam{ParamType: "string"}}},
			"tags":  []interface{}{common.InnerParam{ParamType: "string", MinItems: 2, MaxItems: 4}},
			"vpcid": common.InnerParam{Required: true, ParamType: "string", Pattern: "testPattern"}}}
)

func TestBuildBody_SkeletonDoc(t *testing.T) {
	// 新建SkeletonBodyDoc
	s := newSkeletonFile()
	p := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray, "cc"}, ParamType: string(StringType)}
	var err error
	s.docs.Body, err = buildSkeletonBody(s.docs.Body, p, 0, skeletonDoc)
	assert.Nil(t, err)
	except := map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{
			util.NullString: []interface{}{map[string]interface{}{"cc": assignDoc(p)}}}}}
	assert.Equal(t, except, s.docs.Body)

	// 追加SkeletonBodyDoc
	p = common.InnerParam{Name: []string{"rr", util.ParamArray, "ee", "pp", util.ParamObject}, ParamType: string(StringType)}
	s.docs.Body, err = buildSkeletonBody(s.docs.Body, p, 0, skeletonDoc)
	assert.Nil(t, err)
	except = map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{
			util.NullString: []interface{}{map[string]interface{}{"cc": assignDoc(p)}},
			"ee":            map[string]interface{}{"pp": map[string]interface{}{util.NullString: assignDoc(p)}},
		}}}
	assert.Equal(t, except, s.docs.Body)

	// 追加SkeletonBodyDoc时错误:array层级追加的不是array
	p = common.InnerParam{Name: []string{"rr", "uu", "ee", "pp", util.ParamObject}, ParamType: string(StringType)}
	s.docs.Body, err = buildSkeletonBody(s.docs.Body, p, 0, skeletonDoc)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.GetParamName(), "uu"))))
	assert.Equal(t, except, s.docs.Body)

	// 追加SkeletonBodyDoc时错误:map层级追加的不是map
	p = common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamArray, "pp", util.ParamObject}, ParamType: string(StringType)}
	s.docs.Body, err = buildSkeletonBody(s.docs.Body, p, 0, skeletonDoc)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.GetParamName(), util.ParamArray))))
	assert.Equal(t, except, s.docs.Body)
}

func TestAssignSkeletonValue_SkeletonParam(t *testing.T) {
	innerParam := common.InnerParam{Name: []string{"test"}, Default: "testValue", ParamType: string(StringType),
		Position: "body"}
	result := assignSkeletonValue(innerParam, skeletonParam)
	assert.Equal(t, "testValue", result)
}

func TestAssignSkeletonValue_SkeletonDoc(t *testing.T) {
	innerParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray, "cc"},
		IsPlaceholder: true, ParamType: string(ObjectType)}
	result := assignSkeletonValue(innerParam, skeletonDoc)
	assert.Equal(t, common.InnerParam{ParamType: "object"}, result)
}

func TestAssignSkeletonValue_Default(t *testing.T) {
	result := assignSkeletonValue(common.InnerParam{}, BodyType(2))
	assert.Equal(t, util.NullString, result)
}

func TestAssignDefault(t *testing.T) {
	innerParam := common.InnerParam{Name: []string{"test"}, Default: "testValue", ParamType: string(StringType), Position: "body"}
	assert.Equal(t, innerParam.Default, assignDefault(innerParam))
	innerParam.Default = util.NullString
	assert.Equal(t, util.NullString, assignDefault(innerParam))
	innerParam.ParamType = string(ObjectType)
	assert.Equal(t, map[string]interface{}{}, assignDefault(innerParam))
	innerParam.ParamType = string(BooleanType)
	assert.Equal(t, false, assignDefault(innerParam))
	innerParam.ParamType = string(IntegerType)
	assert.Equal(t, 0, assignDefault(innerParam))
	innerParam.ParamType = string(FloatType)
	assert.Equal(t, float64(0), assignDefault(innerParam))
	innerParam.ParamType = "array<array<array<number>>>"
	assert.Equal(t, float64(0), assignDefault(innerParam))
	innerParam.ParamType = util.NullString
	assert.Equal(t, util.NullString, assignDefault(innerParam))
}

func TestGenerateApiSkeleton(t *testing.T) {
	cmd := NewCommand()
	cmd.Service = "testService"
	cmd.Operation = "testOperation"
	fileName, err := util.GetDownloadPath(util.NullString,
		fmt.Sprintf("%s_%s_%s", cmd.Service, strings.ReplaceAll(cmd.Operation, util.RefSeparator, util.Underscore), util.GetLangFormHeaderLang()), common.JsonSuffix)
	assert.Nil(t, err)
	if util.IsPathExist(fileName) {
		util.RemovePath(fileName)
	}
	assert.Nil(t, cmd.GenerateApiSkeleton())
	assert.False(t, util.IsPathExist(fileName))

	cmd.Params = apiParam
	assert.Nil(t, cmd.GenerateApiSkeleton())
	assert.True(t, util.IsPathExist(fileName))
	util.RemovePath(fileName)
}

func TestGenerateSkeleton(t *testing.T) {
	cmd := NewCommand()
	cmd.Service = "testService"
	cmd.Operation = "testOperation"
	sf := newSkeletonFile()
	cmd.Params = apiParam
	cmd.Params = append(cmd.Params,
		common.InnerParam{Name: []string{HeaderDate}, Position: ParamPositionHeader, Required: true, ParamType: string(StringType)})
	assert.Nil(t, sf.generateSkeleton(cmd.Params, cmd.Service))
	exceptParam := &Skeleton{
		Header:   map[string]interface{}{"X-Client": util.NullString},
		Path:     map[string]interface{}{"project_id": util.NullString},
		Query:    map[string]interface{}{"query_id": util.NullString},
		FormData: map[string]interface{}{"formData_id": util.NullString},
		Cookie:   map[string]interface{}{"cookie_id": util.NullString},
		Body:     apiSkeletonBodyParam}
	assert.Equal(t, exceptParam, sf.params)
	exceptDoc := &Skeleton{
		Header:   map[string]interface{}{"X-Client": common.InnerParam{Required: true, ParamType: "string"}},
		Path:     map[string]interface{}{"project_id": common.InnerParam{Required: true, ParamType: "string"}},
		Query:    map[string]interface{}{"query_id": common.InnerParam{Required: true, ParamType: "string"}},
		FormData: map[string]interface{}{"formData_id": common.InnerParam{Required: true, ParamType: "string"}},
		Cookie:   map[string]interface{}{"cookie_id": common.InnerParam{Required: true, ParamType: "string"}},
		Body:     apiSkeletonBodyDoc}
	assert.Equal(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildByPosition_ParamPositionHeader(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{Name: []string{"testHeader", util.ParamArray}, Position: ParamPositionHeader, Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	exceptParams := newSkeleton()
	exceptParams.Header = map[string]interface{}{"testHeader": []interface{}{util.NullString}}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := newSkeleton()
	exceptDoc.Header = map[string]interface{}{"testHeader": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}}
	assert.Equal(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildByPosition_ParamPositionPath(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{Name: []string{"testPath", util.ParamArray}, Position: ParamPositionPath, Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	exceptParams := newSkeleton()
	exceptParams.Path = map[string]interface{}{"testPath": []interface{}{util.NullString}}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := newSkeleton()
	exceptDoc.Path = map[string]interface{}{"testPath": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}}
	assert.Equal(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildByPosition_ParamPositionQuery(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{Name: []string{"testQuery", util.ParamArray}, Position: ParamPositionQuery,
		Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	exceptParams := newSkeleton()
	exceptParams.Query = map[string]interface{}{"testQuery": []interface{}{util.NullString}}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := newSkeleton()
	exceptDoc.Query = map[string]interface{}{"testQuery": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}}
	assert.Equal(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildByPosition_ParamPositionCookie(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{
		Name: []string{"testCookie", util.ParamArray}, Position: ParamPositionCookie,
		Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	exceptParams := newSkeleton()
	exceptParams.Cookie = map[string]interface{}{"testCookie": []interface{}{util.NullString}}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := newSkeleton()
	exceptDoc.Cookie = map[string]interface{}{"testCookie": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}}
	assert.Equal(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildByPosition_ParamPositionFormData(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{
		Name:     []string{"testFormData", util.ParamArray},
		Position: ParamPositionFormData, Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	exceptParams := newSkeleton()
	exceptParams.FormData = map[string]interface{}{"testFormData": []interface{}{util.NullString}}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := newSkeleton()
	exceptDoc.FormData = map[string]interface{}{
		"testFormData": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}}
	assert.Equal(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildByPosition_ParamPositionBody(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{
		Name: []string{"testFormBody", util.ParamArray, "test"}, Position: ParamPositionBody, Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	exceptParams := newSkeleton()
	exceptParams.Body = map[string]interface{}{"testFormBody": []interface{}{map[string]interface{}{"test": util.NullString}}}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := newSkeleton()
	exceptDoc.Body = map[string]interface{}{"testFormBody": []interface{}{map[string]interface{}{
		"test": common.InnerParam{Required: true, ParamType: "string"}}}}
	assert.Equal(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildByPosition_Default(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{
		Name: []string{"test", util.ParamArray, "test"}, Position: "test", Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	assert.Equal(t, newSkeleton(), sf.params)
	assert.Equal(t, newSkeleton(), sf.docs)
}

func TestSkeletonFile_BuildHeader(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{Name: []string{"testHeaderArray", util.ParamArray}, Position: ParamPositionHeader, Required: true, ParamType: string(ArrayStringType)}
	sf.buildHeader(p)
	exceptParams := &Skeleton{Header: map[string]interface{}{"testHeaderArray": []interface{}{util.NullString}},
		Path: map[string]interface{}{}, Query: map[string]interface{}{}, FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := &Skeleton{Header: map[string]interface{}{"testHeaderArray": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}},
		Path: map[string]interface{}{}, Query: map[string]interface{}{}, FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{Name: []string{"testHeader"}, Position: ParamPositionHeader, Required: true, ParamType: string(StringType)}
	sf.buildHeader(p)
	exceptParams.Header = map[string]interface{}{"testHeaderArray": []interface{}{util.NullString}, "testHeader": util.NullString}
	assert.EqualValues(t, exceptParams, sf.params)
	exceptDoc.Header = map[string]interface{}{"testHeaderArray": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}, "testHeader": common.InnerParam{Required: true, ParamType: "string"}}
	assert.EqualValues(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildPath(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{Name: []string{"testPathArray", util.ParamArray}, Position: ParamPositionPath, Required: true, ParamType: string(ArrayStringType)}
	sf.buildPath(p)
	exceptParams := &Skeleton{Header: map[string]interface{}{},
		Path:  map[string]interface{}{"testPathArray": []interface{}{util.NullString}},
		Query: map[string]interface{}{}, FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := &Skeleton{Header: map[string]interface{}{},
		Path:  map[string]interface{}{"testPathArray": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}},
		Query: map[string]interface{}{}, FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{Name: []string{"testPath"}, Position: ParamPositionPath, Required: true, ParamType: string(StringType)}
	sf.buildPath(p)
	exceptParams.Path = map[string]interface{}{"testPathArray": []interface{}{util.NullString}, "testPath": util.NullString}
	assert.EqualValues(t, exceptParams, sf.params)
	exceptDoc.Path = map[string]interface{}{"testPathArray": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}, "testPath": common.InnerParam{Required: true, ParamType: "string"}}
	assert.EqualValues(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildQuery(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{Name: []string{"testQueryArray", util.ParamArray}, Position: ParamPositionQuery, Required: true, ParamType: string(ArrayStringType)}
	sf.buildQuery(p)
	exceptParams := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{},
		Query:    map[string]interface{}{"testQueryArray": []interface{}{util.NullString}},
		FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{},
		Query:    map[string]interface{}{"testQueryArray": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}},
		FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{Name: []string{"testQuery"}, Position: ParamPositionQuery, Required: true, ParamType: string(StringType)}
	sf.buildQuery(p)
	exceptParams.Query = map[string]interface{}{"testQueryArray": []interface{}{util.NullString}, "testQuery": util.NullString}
	assert.EqualValues(t, exceptParams, sf.params)
	exceptDoc.Query = map[string]interface{}{"testQueryArray": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}, "testQuery": common.InnerParam{Required: true, ParamType: "string"}}
	assert.EqualValues(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildFormData(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{Name: []string{"testFormDataArray", util.ParamArray}, Position: ParamPositionFormData, Required: true, ParamType: string(ArrayStringType)}
	sf.buildFormData(p)
	exceptParams := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{}, Query: map[string]interface{}{},
		FormData: map[string]interface{}{"testFormDataArray": []interface{}{util.NullString}},
		Cookie:   map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{}, Query: map[string]interface{}{},
		FormData: map[string]interface{}{"testFormDataArray": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}},
		Cookie:   map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{Name: []string{"testFormData"}, Position: ParamPositionFormData, Required: true, ParamType: string(StringType)}
	sf.buildFormData(p)
	exceptParams.FormData = map[string]interface{}{"testFormDataArray": []interface{}{util.NullString}, "testFormData": util.NullString}
	assert.EqualValues(t, exceptParams, sf.params)
	exceptDoc.FormData = map[string]interface{}{"testFormDataArray": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}, "testFormData": common.InnerParam{Required: true, ParamType: "string"}}
	assert.EqualValues(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildCookie(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{Name: []string{"testCookieArray", util.ParamArray}, Position: ParamPositionCookie, Required: true, ParamType: string(ArrayStringType)}
	sf.buildCookie(p)
	exceptParams := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{},
		Query: map[string]interface{}{}, FormData: map[string]interface{}{},
		Cookie: map[string]interface{}{"testCookieArray": []interface{}{util.NullString}}, Body: nil}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{},
		Query: map[string]interface{}{}, FormData: map[string]interface{}{},
		Cookie: map[string]interface{}{"testCookieArray": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}}, Body: nil}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{Name: []string{"testCookie"}, Position: ParamPositionCookie, Required: true, ParamType: string(StringType)}
	sf.buildCookie(p)
	exceptParams.Cookie = map[string]interface{}{"testCookieArray": []interface{}{util.NullString}, "testCookie": util.NullString}
	assert.EqualValues(t, exceptParams, sf.params)
	exceptDoc.Cookie = map[string]interface{}{"testCookieArray": []interface{}{common.InnerParam{Required: true, ParamType: "string"}}, "testCookie": common.InnerParam{Required: true, ParamType: "string"}}
	assert.EqualValues(t, exceptDoc, sf.docs)
}

func TestSkeletonFile_BuildBody_PlaceHolderName(t *testing.T) {
	s := newSkeletonFile()
	p := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray, "cc"}, IsPlaceholder: true, ParamType: string(ObjectType)}
	err := s.buildBody(p)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, map[string]interface{}{}, s.params.Body)
	assert.Equal(t, assignDoc(p), s.docs.Body)

	p.ParamType = string(StringType)
	err = s.buildBody(p)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.NullString, s.params.Body)
	assert.Equal(t, assignDoc(p), s.docs.Body)
}

func TestSkeletonFile_BuildBody(t *testing.T) {
	s := newSkeletonFile()
	p := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray, "cc"}, ParamType: string(StringType)}
	err := s.buildBody(p)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	exceptParams := map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{util.NullString: []interface{}{map[string]interface{}{"cc": util.NullString}}}}}
	assert.Equal(t, exceptParams, s.params.Body)
	exceptDocs := map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{util.NullString: []interface{}{map[string]interface{}{"cc": assignDoc(p)}}}}}
	assert.Equal(t, exceptDocs, s.docs.Body)

	p = common.InnerParam{Name: []string{"rr", util.ParamArray, "test", "aa", "bb"}, ParamType: string(StringType)}
	err = s.buildBody(p)
	assert.Nil(t, err)
	exceptParams = map[string]interface{}{"rr": []interface{}{map[string]interface{}{
		util.NullString: []interface{}{map[string]interface{}{"cc": util.NullString}},
		"test":          map[string]interface{}{"aa": map[string]interface{}{"bb": util.NullString}}}}}
	assert.Equal(t, exceptParams, s.params.Body)
	exceptDocs = map[string]interface{}{"rr": []interface{}{map[string]interface{}{
		util.NullString: []interface{}{map[string]interface{}{"cc": assignDoc(p)}},
		"test":          map[string]interface{}{"aa": map[string]interface{}{"bb": assignDoc(p)}}}}}
	assert.Equal(t, exceptDocs, s.docs.Body)

	p = common.InnerParam{Name: []string{"rr", "vv", util.ParamObject, util.ParamArray, "cc"}, ParamType: string(StringType)}
	err = s.buildBody(p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.GetParamName(), "vv"))))

	s = newSkeletonFile()
	err = s.buildBody(p)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	exceptParams = map[string]interface{}{
		"rr": map[string]interface{}{
			"vv": map[string]interface{}{util.NullString: []interface{}{map[string]interface{}{"cc": util.NullString}}}}}
	assert.Equal(t, exceptParams, s.params.Body)
	exceptDocs = map[string]interface{}{
		"rr": map[string]interface{}{
			"vv": map[string]interface{}{util.NullString: []interface{}{map[string]interface{}{"cc": assignDoc(p)}}}}}
	assert.Equal(t, exceptDocs, s.docs.Body)

	p = common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray, "cc"}, ParamType: string(StringType)}
	err = s.buildBody(p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.GetParamName(), util.ParamArray))))
}

func TestIsHiddenParams(t *testing.T) {
	p := common.InnerParam{Name: []string{"rr", util.ParamArray}, Position: ParamPositionQuery, ParamType: string(StringType)}
	assert.False(t, IsHiddenParams(p, meetingServer))
	p = common.InnerParam{Name: []string{HeaderAuthorization}, Position: ParamPositionHeader, ParamType: string(StringType)}
	assert.False(t, IsHiddenParams(p, meetingServer))
	assert.True(t, IsHiddenParams(p, "test"))
}

func TestSkeletonFile_SaveFile(t *testing.T) {
	sf := newSkeletonFile()
	sf.params.Body = map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{
			util.NullString: []interface{}{map[string]interface{}{"cc": ""}}}}}
	sf.docs.Body = map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{
			util.NullString: []interface{}{map[string]interface{}{"cc": common.InnerParam{Required: true, ParamType: "string", Pattern: "testPattern"}}}}}}
	cmd := NewCommand()
	cmd.Service = "testSaveService"
	cmd.Operation = "testSaveOperation"
	fileName, err := util.GetDownloadPath(util.NullString,
		fmt.Sprintf("%s_%s_%s", cmd.Service, strings.ReplaceAll(cmd.Operation, util.RefSeparator, util.Underscore), util.GetLangFormHeaderLang()), common.JsonSuffix)
	assert.Nil(t, err)
	if util.IsPathExist(fileName) {
		util.RemovePath(fileName)
	}
	assert.Nil(t, sf.saveFile(cmd.Service, cmd.Operation))
	assert.True(t, util.IsPathExist(fileName))
	util.RemovePath(fileName)
}

func TestJsonMarshalWithIndent(t *testing.T) {
	value := map[string]interface{}{
		"body": map[string]interface{}{
			"datastore": map[string]interface{}{
				"type": map[string]interface{}{
					"Required": true, "ParamType": "string", "Usage": "数据库引擎,不区分大小写:\n- MySQL\n- PostgreSQL\n- SQLServer\n- MariaDB",
					"EnumValue": []interface{}{"MySQL", "PostgreSQL", "SQLServer", "MariaDB"}},
				"description": map[string]interface{}{
					"Required": false, "ParamType": "string",
					"Usage": "参数模板描述。最长256个字符,不支持>!<\"&'=特殊字符。默认为空。"},
				"name": map[string]interface{}{
					"Required": true, "ParamType": "string",
					"Usage": "参数模板名称。最长64个字符,只允许大写字母、小写字母、数字、和“-_.”特殊字符。"}}}}
	indent, err := jsonMarshalWithIndent(value)
	assert.Nil(t, err)
	except := `{
	"body": {
		"datastore": {
			"description": {
				"ParamType": "string",
				"Required": false,
				"Usage": "参数模板描述。最长256个字符,不支持>!<\"&'=特殊字符。默认为空。"
			},
			"name": {
				"ParamType": "string",
				"Required": true,
				"Usage": "参数模板名称。最长64个字符,只允许大写字母、小写字母、数字、和“-_.”特殊字符。"
			},
			"type": {
				"EnumValue": [
					"MySQL",
					"PostgreSQL",
					"SQLServer",
					"MariaDB"
				],
				"ParamType": "string",
				"Required": true,
				"Usage": "数据库引擎,不区分大小写:\n- MySQL\n- PostgreSQL\n- SQLServer\n- MariaDB"
			}
		}
	}
}
`
	assert.Equal(t, except, string(indent))
}
