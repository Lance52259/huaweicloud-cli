package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"testing"
)

func TestBuildBody_SkeletonDoc(t *testing.T) {
	// 新建SkeletonBodyDoc
	s := newSkeletonFile()
	p := common.InnerParam{ParamName: "rr.[N].{*}.[N].cc", Name: []string{"rr", "[N]", "{*}", "[N]", "cc"}, ParamType: string(StringType)}
	var err error
	s.docs.Body, err = buildBody(s.docs.Body, p, 0, skeletonDocBody)
	assert.Nil(t, err)
	except := map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{
			util.NullString: []interface{}{map[string]interface{}{"cc": assignDoc(p)}}}}}
	assert.Equal(t, except, s.docs.Body)

	// 追加SkeletonBodyDoc
	p = common.InnerParam{ParamName: "rr.[N].ee.pp.{*}", Name: []string{"rr", "[N]", "ee", "pp", "{*}"}, ParamType: string(StringType)}
	s.docs.Body, err = buildBody(s.docs.Body, p, 0, skeletonDocBody)
	assert.Nil(t, err)
	except = map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{
			util.NullString: []interface{}{map[string]interface{}{"cc": assignDoc(p)}},
			"ee":            map[string]interface{}{"pp": map[string]interface{}{util.NullString: assignDoc(p)}},
		}}}
	assert.Equal(t, except, s.docs.Body)

	// 追加SkeletonBodyDoc时错误:map层级追加的不是map
	p = common.InnerParam{ParamName: "rr.uu.ee.pp.{*}", Name: []string{"rr", "uu", "ee", "pp", "{*}"}, ParamType: string(StringType)}
	s.docs.Body, err = buildBody(s.docs.Body, p, 0, skeletonDocBody)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.ParamName, "uu"))))
	assert.Equal(t, except, s.docs.Body)

	// 追加SkeletonBodyDoc时错误:array层级追加的不是array
	p = common.InnerParam{ParamName: "rr.[N].[N].pp.{*}", Name: []string{"rr", "[N]", "[N]", "pp", "{*}"}, ParamType: string(StringType)}
	s.docs.Body, err = buildBody(s.docs.Body, p, 0, skeletonDocBody)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.ParamName, "[N]"))))
	assert.Equal(t, except, s.docs.Body)
}

func TestAssignDefault(t *testing.T) {
	innerParam := common.InnerParam{ParamName: "test", Default: "testValue", ParamType: string(StringType), Position: "body"}
	assert.Equal(t, innerParam.Default, AssignDefault(innerParam))
	innerParam.Default = util.NullString
	assert.Equal(t, util.NullString, AssignDefault(innerParam))
	innerParam.ParamType = string(ObjectType)
	assert.Equal(t, map[string]interface{}{}, AssignDefault(innerParam))
	innerParam.ParamType = string(BooleanType)
	assert.Equal(t, false, AssignDefault(innerParam))
	innerParam.ParamType = string(IntegerType)
	assert.Equal(t, 0, AssignDefault(innerParam))
	innerParam.ParamType = string(FloatType)
	assert.Equal(t, float64(0), AssignDefault(innerParam))
	innerParam.ParamType = "array<array<array<float>>>"
	assert.Equal(t, float64(0), AssignDefault(innerParam))
	innerParam.ParamType = util.NullString
	assert.Equal(t, util.NullString, AssignDefault(innerParam))
}
