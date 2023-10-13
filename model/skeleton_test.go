// Package model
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

var apiParam = []common.InnerParam{
	{ParamName: "X-Client", Name: []string{"X-Client"}, Position: ParamPositionHeader, Required: true, ParamType: string(StringType)},
	{ParamName: "project_id", Name: []string{"project_id"}, Position: ParamPositionPath, Required: true, ParamType: string(StringType)},
	{ParamName: "query_id", Name: []string{"query_id"}, Position: ParamPositionQuery, Required: true, ParamType: string(StringType)},
	{ParamName: "formData_id", Name: []string{"formData_id"}, Position: ParamPositionFormData, Required: true, ParamType: string(StringType)},
	{ParamName: "cookie_id", Name: []string{"cookie_id"}, Position: ParamPositionCookie, Required: true, ParamType: string(StringType)},
	{Name: []string{"server", "flavor"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType)},
	{Name: []string{"server", "image"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType)},
	{Name: []string{"server", "name"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType), MinLength: 1, MaxLength: 64},
	{Name: []string{"server", "nics", "[N]", "subnet_id"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType)},
	{Name: []string{"server", "root_volume", "volumetype"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType), EnumValue: []interface{}{"SATA", "SAS", "SSD", "GPSSD", "co-p1", "uh-l1", "ESSD", "GPSSD2", "ESSD2"}},
	{Name: []string{"server", "vpcid"}, Position: ParamPositionBody, Required: true, ParamType: string(StringType), Pattern: "testPattern", MaxLength: math.MaxInt64},
	{Name: []string{"dry_run"}, Position: ParamPositionBody, ParamType: string(BooleanType)},
	{Name: []string{"server", "auto_terminate_time"}, Position: ParamPositionBody, ParamType: string(StringType), MinLength: 8, MaxLength: 26},
	{Name: []string{"server", "data_volumes", "[N]", "cluster_id"}, Position: ParamPositionBody, ParamType: string(StringType), SpecType: "oneOf"},
	{Name: []string{"server", "count"}, Position: ParamPositionBody, ParamType: string(IntegerType), Default: 1, Minimum: 1, Maximum: 500},
	{Name: []string{"server", "data_volumes", "[N]", "cluster_type"}, Position: ParamPositionBody, ParamType: string(StringType), EnumValue: []interface{}{"DSS"}},
	{Name: []string{"server", "data_volumes", "[N]", "extend", "specCode"}, Position: ParamPositionBody, ParamType: string(StringType)},
	{Name: []string{"server", "data_volumes", "[N]", "extend", "type"}, Position: ParamPositionBody, ParamType: string(NumberType)},
	{Name: []string{"server", "description"}, Position: ParamPositionBody, ParamType: string(StringType), MaxLength: 85},
	{Name: []string{"server", "extend", "CB_CSBS_BACKUP"}, Position: ParamPositionBody, ParamType: string(FloatType), Default: 6.6, Minimum: 5.5, Maximum: 8.8},
	{Name: []string{"server", "extend", "chargingMode"}, Position: ParamPositionBody, ParamType: string(StringType), EnumValue: []interface{}{"prePaid", "postPaid"}},
	{Name: []string{"server", "data_volumes", "[N]", "extend", "resourceType"}, Position: ParamPositionBody, ParamType: string(StringType)},
	{Name: []string{"server", "metadata", "{*}"}, Position: ParamPositionBody, ParamType: string(StringType), MaxLength: 255},
	{Name: []string{"server", "nics", "[N]", "allowed_pairs", "[N]", "ii_address"}, Position: ParamPositionBody, ParamType: string(StringType)},
	{Name: []string{"server", "nics", "[N]", "allowed_pairs", "[N]", "mc_address"}, Position: ParamPositionBody, ParamType: string(StringType)},
	{Name: []string{"server", "nics", "[N]", "ii_address"}, Position: ParamPositionBody, ParamType: string(ObjectType)},
	{Name: []string{"server", "nics", "[N]", "iiv6_bandwidth", "id"}, Position: ParamPositionBody, ParamType: string(FileType)},
	{Name: []string{"server", "nics", "[N]", "iiv6_enable"}, Position: ParamPositionBody, ParamType: string(StringType)},
	{Name: []string{"server", "as.scheduler_hints", "dedicated_host_id"}, Position: ParamPositionBody, ParamType: string(StringType)},
	{Name: []string{"server", "as.scheduler_hints", "group"}, Position: ParamPositionBody, ParamType: string(StringType)},
	{Name: []string{"server", "root_volume", "extend", "specCode"}, Position: ParamPositionBody, ParamType: string(StringType)},
	{Name: []string{"server", "s_groups", "[N]", "id"}, Position: ParamPositionBody, ParamType: string(StringType)},
	{Name: []string{"server", "server_tags", "[N]", "key"}, Position: ParamPositionBody, ParamType: string(StringType)},
	{Name: []string{"server", "tags", "[N]"}, Position: ParamPositionBody, ParamType: string(ArrayStringType), MinItems: 2, MaxItems: 4},
}
var apiParamDoc = map[string]interface{}{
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
		"metadata": map[string]interface{}{"": common.InnerParam{ParamType: "string", MaxLength: 255}},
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

func TestGenerateApiSkeleton(t *testing.T) {
	cmd := NewCommand()
	cmd.Service = "testService"
	cmd.Operation = "testOperation"
	fileName, err := util.GetDownloadPath(util.NullString, cmd.Service+util.Underscore+strings.ReplaceAll(cmd.Operation, util.RefSeparator, util.Underscore), common.JsonSuffix)
	assert.Nil(t, err)
	if util.IsPathExist(fileName) {
		util.RemovePath(fileName)
	}
	assert.False(t, util.IsPathExist(fileName))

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
		common.InnerParam{ParamName: HeaderDate, Name: []string{HeaderDate}, Position: ParamPositionHeader, Required: true, ParamType: string(StringType)})
	assert.Nil(t, sf.generateSkeleton(cmd.Params, cmd.Request, cmd.Service))
	except := &Skeleton{
		Header:   map[string]interface{}{"X-Client": common.InnerParam{Required: true, ParamType: "string"}},
		Path:     map[string]interface{}{"project_id": common.InnerParam{Required: true, ParamType: "string"}},
		Query:    map[string]interface{}{"query_id": common.InnerParam{Required: true, ParamType: "string"}},
		FormData: map[string]interface{}{"formData_id": common.InnerParam{Required: true, ParamType: "string"}},
		Cookie:   map[string]interface{}{"cookie_id": common.InnerParam{Required: true, ParamType: "string"}},
		Body:     apiParamDoc}
	assert.Equal(t, except, sf.docs)
}

func TestBuildByPosition(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{ParamName: "testHeader.[N]", Name: []string{"testHeader", util.ParamArray}, Position: ParamPositionHeader, Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	exceptParams := &Skeleton{Header: map[string]interface{}{"testHeader": []interface{}{util.NullString}},
		Path: map[string]interface{}{}, Query: map[string]interface{}{}, FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := &Skeleton{Header: map[string]interface{}{"testHeader": common.InnerParam{Required: true, ParamType: "string"}},
		Path: map[string]interface{}{}, Query: map[string]interface{}{}, FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{ParamName: "testPath.[N]", Name: []string{"testPath", util.ParamArray}, Position: ParamPositionPath, Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	exceptParams.Path = map[string]interface{}{"testPath": []interface{}{util.NullString}}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc.Path = map[string]interface{}{"testPath": common.InnerParam{Required: true, ParamType: "string"}}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{ParamName: "testQuery.[N]", Name: []string{"testQuery", util.ParamArray}, Position: ParamPositionQuery, Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	exceptParams.Query = map[string]interface{}{"testQuery": []interface{}{util.NullString}}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc.Query = map[string]interface{}{"testQuery": common.InnerParam{Required: true, ParamType: "string"}}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{
		ParamName: "testCookie.[N]", Name: []string{"testCookie", util.ParamArray}, Position: ParamPositionCookie, Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	exceptParams.Cookie = map[string]interface{}{"testCookie": []interface{}{util.NullString}}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc.Cookie = map[string]interface{}{"testCookie": common.InnerParam{Required: true, ParamType: "string"}}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{
		ParamName: "testFormData.[N]", Name: []string{"testFormData", util.ParamArray}, Position: ParamPositionFormData, Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	exceptParams.FormData = map[string]interface{}{"testFormData": []interface{}{util.NullString}}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc.FormData = map[string]interface{}{"testFormData": common.InnerParam{Required: true, ParamType: "string"}}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{
		ParamName: "testFormBody.[N].test", Name: []string{"testFormBody", util.ParamArray, "test"}, Position: ParamPositionBody, Required: true, ParamType: string(ArrayStringType)}
	assert.Nil(t, sf.buildByPosition(p))
	// exceptParams.Body = map[string]interface{}{"testFormBody": []interface{}{map[string]interface{}{"test": util.NullString}}}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc.Body = map[string]interface{}{"testFormBody": []interface{}{map[string]interface{}{
		"test": common.InnerParam{Required: true, ParamType: "string"}}}}
	assert.Equal(t, exceptDoc, sf.docs)
}

func TestBuildHeader(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{ParamName: "testHeaderArray.[N]", Name: []string{"testHeaderArray", util.ParamArray}, Position: ParamPositionHeader, Required: true, ParamType: string(ArrayStringType)}
	sf.buildHeader(p)
	exceptParams := &Skeleton{Header: map[string]interface{}{"testHeaderArray": []interface{}{util.NullString}},
		Path: map[string]interface{}{}, Query: map[string]interface{}{}, FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := &Skeleton{Header: map[string]interface{}{"testHeaderArray": common.InnerParam{Required: true, ParamType: "string"}},
		Path: map[string]interface{}{}, Query: map[string]interface{}{}, FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{ParamName: "testHeader", Name: []string{"testHeader"}, Position: ParamPositionHeader, Required: true, ParamType: string(StringType)}
	sf.buildHeader(p)
	exceptParams.Header = map[string]interface{}{"testHeaderArray": []interface{}{util.NullString}, "testHeader": util.NullString}
	assert.EqualValues(t, exceptParams, sf.params)
	exceptDoc.Header = map[string]interface{}{"testHeaderArray": common.InnerParam{Required: true, ParamType: "string"}, "testHeader": common.InnerParam{Required: true, ParamType: "string"}}
	assert.EqualValues(t, exceptDoc, sf.docs)
}

func TestBuildPath(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{ParamName: "testPathArray.[N]", Name: []string{"testPathArray", util.ParamArray}, Position: ParamPositionPath, Required: true, ParamType: string(ArrayStringType)}
	sf.buildPath(p)
	exceptParams := &Skeleton{Header: map[string]interface{}{},
		Path:  map[string]interface{}{"testPathArray": []interface{}{util.NullString}},
		Query: map[string]interface{}{}, FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := &Skeleton{Header: map[string]interface{}{},
		Path:  map[string]interface{}{"testPathArray": common.InnerParam{Required: true, ParamType: "string"}},
		Query: map[string]interface{}{}, FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{ParamName: "testPath", Name: []string{"testPath"}, Position: ParamPositionPath, Required: true, ParamType: string(StringType)}
	sf.buildPath(p)
	exceptParams.Path = map[string]interface{}{"testPathArray": []interface{}{util.NullString}, "testPath": util.NullString}
	assert.EqualValues(t, exceptParams, sf.params)
	exceptDoc.Path = map[string]interface{}{"testPathArray": common.InnerParam{Required: true, ParamType: "string"}, "testPath": common.InnerParam{Required: true, ParamType: "string"}}
	assert.EqualValues(t, exceptDoc, sf.docs)
}

func TestBuildQuery(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{ParamName: "testQueryArray.[N]", Name: []string{"testQueryArray", util.ParamArray}, Position: ParamPositionQuery, Required: true, ParamType: string(ArrayStringType)}
	sf.buildQuery(p)
	exceptParams := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{},
		Query:    map[string]interface{}{"testQueryArray": []interface{}{util.NullString}},
		FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{},
		Query:    map[string]interface{}{"testQueryArray": common.InnerParam{Required: true, ParamType: "string"}},
		FormData: map[string]interface{}{}, Cookie: map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{ParamName: "testQuery", Name: []string{"testQuery"}, Position: ParamPositionQuery, Required: true, ParamType: string(StringType)}
	sf.buildQuery(p)
	exceptParams.Query = map[string]interface{}{"testQueryArray": []interface{}{util.NullString}, "testQuery": util.NullString}
	assert.EqualValues(t, exceptParams, sf.params)
	exceptDoc.Query = map[string]interface{}{"testQueryArray": common.InnerParam{Required: true, ParamType: "string"}, "testQuery": common.InnerParam{Required: true, ParamType: "string"}}
	assert.EqualValues(t, exceptDoc, sf.docs)
}

func TestBuildFormData(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{ParamName: "testFormDataArray.[N]", Name: []string{"testFormDataArray", util.ParamArray}, Position: ParamPositionFormData, Required: true, ParamType: string(ArrayStringType)}
	sf.buildFormData(p)
	exceptParams := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{}, Query: map[string]interface{}{},
		FormData: map[string]interface{}{"testFormDataArray": []interface{}{util.NullString}},
		Cookie:   map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{}, Query: map[string]interface{}{},
		FormData: map[string]interface{}{"testFormDataArray": common.InnerParam{Required: true, ParamType: "string"}},
		Cookie:   map[string]interface{}{}, Body: nil}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{ParamName: "testFormData", Name: []string{"testFormData"}, Position: ParamPositionFormData, Required: true, ParamType: string(StringType)}
	sf.buildFormData(p)
	exceptParams.FormData = map[string]interface{}{"testFormDataArray": []interface{}{util.NullString}, "testFormData": util.NullString}
	assert.EqualValues(t, exceptParams, sf.params)
	exceptDoc.FormData = map[string]interface{}{"testFormDataArray": common.InnerParam{Required: true, ParamType: "string"}, "testFormData": common.InnerParam{Required: true, ParamType: "string"}}
	assert.EqualValues(t, exceptDoc, sf.docs)
}

func TestBuildCookie(t *testing.T) {
	sf := newSkeletonFile()
	p := common.InnerParam{ParamName: "testCookieArray.[N]", Name: []string{"testCookieArray", util.ParamArray}, Position: ParamPositionCookie, Required: true, ParamType: string(ArrayStringType)}
	sf.buildCookie(p)
	exceptParams := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{},
		Query: map[string]interface{}{}, FormData: map[string]interface{}{},
		Cookie: map[string]interface{}{"testCookieArray": []interface{}{util.NullString}}, Body: nil}
	assert.Equal(t, exceptParams, sf.params)
	exceptDoc := &Skeleton{Header: map[string]interface{}{}, Path: map[string]interface{}{},
		Query: map[string]interface{}{}, FormData: map[string]interface{}{},
		Cookie: map[string]interface{}{"testCookieArray": common.InnerParam{Required: true, ParamType: "string"}}, Body: nil}
	assert.Equal(t, exceptDoc, sf.docs)

	p = common.InnerParam{ParamName: "testCookie", Name: []string{"testCookie"}, Position: ParamPositionCookie, Required: true, ParamType: string(StringType)}
	sf.buildCookie(p)
	exceptParams.Cookie = map[string]interface{}{"testCookieArray": []interface{}{util.NullString}, "testCookie": util.NullString}
	assert.EqualValues(t, exceptParams, sf.params)
	exceptDoc.Cookie = map[string]interface{}{"testCookieArray": common.InnerParam{Required: true, ParamType: "string"}, "testCookie": common.InnerParam{Required: true, ParamType: "string"}}
	assert.EqualValues(t, exceptDoc, sf.docs)
}

func TestBuildBody(t *testing.T) {
	s := newSkeletonFile()
	p := common.InnerParam{ParamName: "rr.[N].{*}.[N].cc", Name: []string{"rr", "[N]", "{*}", "[N]", "cc"}, ParamType: string(StringType)}
	err := s.buildBody(p)
	assert.Nil(t, err)
	// exceptParams := map[string]interface{}{
	// 	"rr": []interface{}{map[string]interface{}{
	// 		util.NullString: []interface{}{map[string]interface{}{"cc": ""}}}}}
	// assert.Equal(t, exceptParams, s.params.Body)
	exceptDocs := map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{
			util.NullString: []interface{}{map[string]interface{}{"cc": assignDoc(p)}}}}}
	assert.Equal(t, exceptDocs, s.docs.Body)

	p = common.InnerParam{ParamName: "rr.[N].test.aa.bb", Name: []string{"rr", "[N]", "test", "aa", "bb"}, ParamType: string(StringType)}
	err = s.buildBody(p)
	assert.Nil(t, err)
	// exceptParams = map[string]interface{}{
	// 	"rr": []interface{}{map[string]interface{}{
	// 		util.NullString: []interface{}{map[string]interface{}{"cc": ""}},
	// 		"test":          map[string]interface{}{"aa": map[string]interface{}{"bb": ""}}}}}
	// assert.Equal(t, exceptParams, s.params.Body)
	exceptDocs = map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{
			util.NullString: []interface{}{map[string]interface{}{"cc": assignDoc(p)}},
			"test":          map[string]interface{}{"aa": map[string]interface{}{"bb": assignDoc(p)}}}}}
	assert.Equal(t, exceptDocs, s.docs.Body)

	p = common.InnerParam{ParamName: "rr.vv.{*}.[N].cc", Name: []string{"rr", "vv", "{*}", "[N]", "cc"}, ParamType: string(StringType)}
	err = s.buildBody(p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.ParamName, "vv"))))

	s = newSkeletonFile()
	err = s.buildBody(p)
	assert.Nil(t, err)
	// exceptParams = map[string]interface{}{
	//		"rr": map[string]interface{}{
	//			"vv": map[string]interface{}{util.NullString: []interface{}{map[string]interface{}{"cc": ""}}}}}
	// assert.Equal(t, exceptParams, s.params.Body)
	exceptDocs = map[string]interface{}{
		"rr": map[string]interface{}{
			"vv": map[string]interface{}{util.NullString: []interface{}{map[string]interface{}{"cc": assignDoc(p)}}}}}
	assert.Equal(t, exceptDocs, s.docs.Body)
	p = common.InnerParam{ParamName: "rr.[N].{*}.[N].cc", Name: []string{"rr", "[N]", "{*}", "[N]", "cc"}, ParamType: string(StringType)}
	err = s.buildBody(p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.ParamName, "[N]"))))
}

func TestIsHiddenParams(t *testing.T) {
	p := common.InnerParam{ParamName: "rr.[N]", Name: []string{"rr", "[N]"}, Position: ParamPositionQuery, ParamType: string(StringType)}
	assert.False(t, IsHiddenParams(p, meetingServer))
	p = common.InnerParam{ParamName: HeaderAuthorization, Name: []string{HeaderAuthorization}, Position: ParamPositionHeader, ParamType: string(StringType)}
	assert.False(t, IsHiddenParams(p, meetingServer))
	assert.True(t, IsHiddenParams(p, "test"))
}

func TestGetRequestTemplateBody(t *testing.T) {
	req := CLIRequest{}
	mapBody, err := GetRequestTemplateBody(req)
	assert.Nil(t, err)
	assert.Nil(t, mapBody)

	req.Body = util.NullString
	mapBody, err = GetRequestTemplateBody(req)
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, mapBody)

	req.Body = "test"
	mapBody, err = GetRequestTemplateBody(req)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "invalid character")
	}
	assert.Nil(t, mapBody)

	req.Body = `{"test": "test"}`
	mapBody, err = GetRequestTemplateBody(req)
	assert.Nil(t, err)
	assert.Equal(t, map[string]interface{}{"test": "test"}, mapBody)

	req.Body = map[string]interface{}{"test": "test"}
	mapBody, err = GetRequestTemplateBody(req)
	assert.Nil(t, err)
	assert.Equal(t, map[string]interface{}{"test": "test"}, mapBody)

	req.Body = []interface{}{"test"}
	mapBody, err = GetRequestTemplateBody(req)
	assert.Nil(t, err)
	assert.Equal(t, []interface{}{"test"}, mapBody)
}

func TestSaveFile(t *testing.T) {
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
	fileName, err := util.GetDownloadPath(util.NullString, cmd.Service+util.Underscore+strings.ReplaceAll(cmd.Operation, util.RefSeparator, util.Underscore), common.JsonSuffix)
	assert.Nil(t, err)
	if util.IsPathExist(fileName) {
		util.RemovePath(fileName)
	}
	assert.False(t, util.IsPathExist(fileName))
	assert.Nil(t, sf.saveFile(cmd.Service, cmd.Operation))
	assert.True(t, util.IsPathExist(fileName))
	util.RemovePath(fileName)
}
