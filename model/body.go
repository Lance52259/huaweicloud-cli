package model

import (
	"hwcloudcli/common"
	"hwcloudcli/util"
	"math"
)

type BodyType int

const (
	requestBody       BodyType = iota // request的body体
	skeletonParamBody                 // skeleton的param的body体
	skeletonDocBody                   // skeleton的doc的body体
)

func buildBody(body interface{}, p common.InnerParam, i int, assign BodyType) (interface{}, error) {
	if i == len(p.Name) {
		return assignBody(p, assign), nil
	}
	name := p.Name[i]
	if name == util.ParamArray {
		if body == nil {
			child, err := buildBody(nil, p, i+1, assign)
			return []interface{}{child}, err
		}
		parentArr, ok := body.([]interface{})
		if !ok || len(parentArr) <= 0 {
			return body, util.UseTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.ParamName, name)))
		}
		child, err := buildBody(parentArr[0], p, i+1, assign)
		parentArr[0] = child
		return parentArr, err
	} else {
		if name == util.ParamObject {
			name = util.NullString
		}
		if body == nil {
			child, err := buildBody(nil, p, i+1, assign)
			return map[string]interface{}{name: child}, err
		}
		parentMap, ok := body.(map[string]interface{})
		if !ok {
			return body, util.UseTagError(util.GetMessageWithOneParam(util.MSG_JSON_SKELETON_GENERATE_ERROR, util.GetMessageWithTwoParam(util.MSG_JSON_SKELETON_PARAM_LEVEL_ERROR, p.ParamName, p.Name[i])))
		}
		objMap, ok := parentMap[name]
		if ok {
			child, err := buildBody(objMap, p, i+1, assign)
			parentMap[name] = child
			return parentMap, err
		} else {
			child, err := buildBody(nil, p, i+1, assign)
			parentMap[name] = child
			return parentMap, err
		}
	}
}

func assignBody(p common.InnerParam, bt BodyType) interface{} {
	switch bt {
	case skeletonParamBody:
		return AssignDefault(p)
	case skeletonDocBody:
		return assignDoc(p)
	case requestBody:
		return assignValue(p)
	}
	return assignValue(p)
}

// AssignDefault 给参数赋值其默认值:优先给参数赋值yaml中定义的默认值,或根据其数据类型赋值
func AssignDefault(p common.InnerParam) interface{} {
	if DefaultValueValid(p.Default) {
		return p.Default
	}
	paramType := p.ParamType
	if IsArrayParamType(p.ParamType) {
		paramType = GetArrayParamType(p.ParamType)
	}
	switch paramType {
	case string(StringType), string(FileType):
		return util.NullString
	case string(IntegerType), string(NumberType):
		return 0
	case string(FloatType):
		return 0.0
	case string(BooleanType):
		return false
	case string(ObjectType):
		return make(map[string]interface{})
	}
	return util.NullString
}

func DefaultValueValid(defaultValue interface{}) bool {
	return defaultValue != nil && defaultValue != util.NullString && defaultValue != `""` && defaultValue != `"'`
}

// 给skeleton的doc的body参数赋值
func assignDoc(p common.InnerParam) interface{} {
	return common.InnerParam{
		Required:  p.Required,
		ParamType: getRowParamType(p),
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

// 获取参数的原始类型:array类型参数只取其参数的具体类型
func getRowParamType(p common.InnerParam) string {
	if IsArrayParamType(p.ParamType) {
		return GetArrayParamType(p.ParamType)
	}
	return p.ParamType
}

func getBodyDocMin(min float64) float64 {
	if min == math.MinInt64 {
		return 0
	} else {
		return min
	}
}

func getBodyDocMax(max float64) float64 {
	if max == math.MaxInt64 {
		return 0
	} else {
		return max
	}
}

func assignValue(p common.InnerParam) interface{} {
	// TODO
	return nil
}
