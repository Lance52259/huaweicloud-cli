// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package resource

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"math"
	"testing"
)

const (
	versionKey = "version"
	versionVal = "3.0.1"
	pathKey    = "/v1/{project_id}/git/repos/{namespace}/{project}/hooks"
)

var tempParameter1InV3 = []interface{}{
	map[string]interface{}{
		"description": "授权名称",
		"in":          "header",
		"name":        "X-Repo-Auth",
		"required":    true,
		"schema": map[string]interface{}{
			"type": "string",
		},
	},
	map[string]interface{}{
		"description": "租户的project ID in parameter",
		"in":          "header",
		"name":        model.ApiParamProjectId,
		"required":    true,
		"schema": map[string]interface{}{
			"type": "string",
		},
	},
}

var tempParameter2InV3 = []interface{}{
	map[string]interface{}{
		"description": "仓库项目ID,如果含有“/”,需要将“/”替换为“:”。",
		"in":          "path",
		"name":        "project",
		"required":    true,
		"schema": map[string]interface{}{
			"type": "string",
		},
	},
	map[string]interface{}{
		"description": "组织ID",
		"in":          "path",
		"name":        "namespace",
		"required":    true,
		"schema": map[string]interface{}{
			"type": "string",
		},
	},
}

var tempParameter3InV3 = map[string]interface{}{
	"content": map[string]interface{}{
		"application/json": map[string]interface{}{
			"schema": map[string]interface{}{
				tagRef: refPrefix + "components/schema/HookCreate",
			},
		},
	},
}

var tempParameter4InV3 = map[string]interface{}{
	"schema": map[string]interface{}{
		"HookCreate": map[string]interface{}{
			"properties": map[string]interface{}{
				"secret": map[string]interface{}{
					"description": "无法猜测的随机字符串,用于验证接收到的payloads。",
					"type":        "string",
					"maxLength":   256,
				},
				"url": map[string]interface{}{
					"description": "hook触发时的回调URL。",
					"type":        "string",
					"maxLength":   512,
				},
			},
		},
	},
}

func TestParseAndReturnApiDefinitionV3(t *testing.T) {
	resultMap := map[string]interface{}{
		versionKey:   versionVal,
		"components": tempParameter4InV3,
		tagPaths: map[string]interface{}{
			pathKey: map[string]interface{}{
				util.PostMethod: map[string]interface{}{
					tagParameters:  append(tempParameter1InV3, tempParameter2InV3...),
					tagRequestBody: tempParameter3InV3,
				},
			},
		},
	}
	apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
	assert.Nil(t, err)
	if err == nil {
		assert.NotNil(t, apiDefinition)
		assert.Len(t, apiDefinition.Params, 6)
	}
}

func TestGetParameters(t *testing.T) {
	resultMap := map[string]interface{}{
		tagPaths: map[string]interface{}{
			pathKey: map[string]interface{}{
				util.PostMethod: map[string]interface{}{
					tagParameters:  tempParameter2InV3,
					tagRequestBody: tempParameter3InV3,
				},
				tagParameters: tempParameter1InV3,
			},
		},
		versionKey:   versionVal,
		"components": tempParameter4InV3,
	}
	apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
	assert.Nil(t, err)
	if err == nil {
		assert.NotNil(t, apiDefinition)
		assert.Len(t, apiDefinition.Params, 6)
	}
}

func TestGetParametersNoParameters(t *testing.T) {
	resultMap := map[string]interface{}{
		versionKey: versionVal,
		tagPaths: map[string]interface{}{
			pathKey: map[string]interface{}{
				tagParameters: tempParameter1InV3,
				util.PostMethod: map[string]interface{}{
					tagRequestBody: tempParameter3InV3,
				},
			},
		},
		"components": tempParameter4InV3,
	}
	apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
	assert.Nil(t, err)
	if err == nil {
		assert.NotNil(t, apiDefinition)
		assert.Len(t, apiDefinition.Params, 4)
	}
}

func TestGetParametersNoParaAndBody(t *testing.T) {
	resultMap := map[string]interface{}{
		versionKey: versionVal,
		tagPaths: map[string]interface{}{
			pathKey: map[string]interface{}{
				tagParameters:   tempParameter1InV3,
				util.PostMethod: make(map[string]interface{}),
			},
		},
	}

	apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
	assert.Nil(t, err)
	if err == nil {
		assert.NotNil(t, apiDefinition)
		assert.Len(t, apiDefinition.Params, 2)
	}
}

func TestGetParametersNoBody(t *testing.T) {
	resultMap := map[string]interface{}{
		tagPaths: map[string]interface{}{
			pathKey: map[string]interface{}{
				tagParameters: tempParameter1InV3,
				util.PostMethod: map[string]interface{}{
					tagParameters: tempParameter2InV3,
				},
			},
		},
		versionKey: versionVal,
	}

	apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, apiDefinition)
	assert.Len(t, apiDefinition.Params, 4)
}

func TestGetParametersDuplicate(t *testing.T) {
	paramArr := []interface{}{
		map[string]interface{}{
			"description": "租户的project ID-重复的",
			"in":          "path",
			"name":        model.ApiParamProjectId,
			"required":    true,
			"schema": map[string]interface{}{
				"type": "string",
			},
		},
	}
	resultMap := map[string]interface{}{
		tagPaths: map[string]interface{}{
			pathKey: map[string]interface{}{
				tagParameters: tempParameter1InV3,
				util.PostMethod: map[string]interface{}{
					tagParameters:  paramArr,
					tagRequestBody: tempParameter3InV3,
				},
			},
		},
		"components": tempParameter4InV3,
		versionKey:   versionVal,
	}

	apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, apiDefinition)
	assert.Len(t, apiDefinition.Params, 4)
	// path下的参数与method下的参数同名时(未考虑参数所处位置)，method下的参数优先级高
	assert.Equal(t, "租户的project ID-重复的", apiDefinition.Params[1].Usage)
}

func TestSetTypeAndRangeFromRef_NoSchema(t *testing.T) {
	paramTmp := &common.InnerParam{
		ParamType: "string",
	}
	schemaMap := map[string]interface{}{}
	setTypeAndRangeFromRef(schemaMap, paramTmp)
	assert.Equal(t, "string", paramTmp.ParamType)

	paramTmp.ParamType = util.NullString
	setTypeAndRangeFromRef(schemaMap, paramTmp)
	assert.Empty(t, paramTmp.ParamType)
}

func TestSetTypeAndRangeFromRef_WrongSchema(t *testing.T) {
	paramTmp := &common.InnerParam{}
	schemaMap := map[string]interface{}{tagRef: refPrefix + "components/schemas/UpdateSchemaBody"}
	setTypeAndRangeFromRef(schemaMap, paramTmp)
	assert.Empty(t, paramTmp.ParamType)

	paramTmp.ParamType = "string"
	setTypeAndRangeFromRef(schemaMap, paramTmp)
	assert.Equal(t, "string", paramTmp.ParamType)
}

func TestSetTypeAndRangeFromRef_RightSchema(t *testing.T) {
	paramTmp := &common.InnerParam{}
	schemaMap := map[string]interface{}{
		tagRef:             refPrefix + "components/schemas/UpdateSchemaBody",
		"UpdateSchemaBody": map[string]interface{}{typeStr: "integer", "maximum": float64(200), "minimum": float64(1)},
	}
	setTypeAndRangeFromRef(schemaMap, paramTmp)
	assert.Equal(t, "integer", paramTmp.ParamType)
	assert.Equal(t, float64(1), paramTmp.Minimum)
	assert.Equal(t, float64(200), paramTmp.Maximum)
}

func TestSetTypeAndRangeFromRef_NoLimit(t *testing.T) {
	paramTmp := &common.InnerParam{}
	schemaMap := map[string]interface{}{
		tagRef:             refPrefix + "components/schemas/UpdateSchemaBody",
		"UpdateSchemaBody": map[string]interface{}{typeStr: "integer"},
	}
	setTypeAndRangeFromRef(schemaMap, paramTmp)
	assert.Equal(t, "integer", paramTmp.ParamType)
	assert.Equal(t, float64(math.MinInt64), paramTmp.Minimum)
	assert.Equal(t, float64(math.MaxInt64), paramTmp.Maximum)
}

func TestSetReference_NoParam(t *testing.T) {
	apiParamRefChain = []string{}
	param := make(map[string]interface{})
	setReference(param)
	assert.Len(t, apiParamRefChain, 0)
}

func TestSetReference_TagRef(t *testing.T) {
	param := make(map[string]interface{})
	param[tagRef] = "testRef"
	setReference(param)
	assert.Len(t, apiParamRefChain, 1)
	if len(apiParamRefChain) == 1 {
		assert.Equal(t, "testRef", apiParamRefChain[0])
	}
	apiParamRefChain = []string{}
}

func TestSetReference_TagSchema(t *testing.T) {
	param := make(map[string]interface{})
	param[tagSchema] = "testSchema"
	setReference(param)
	assert.Len(t, apiParamRefChain, 0)

	param[tagSchema] = map[string]interface{}{}
	setReference(param)
	assert.Len(t, apiParamRefChain, 0)

	param[tagSchema] = map[string]interface{}{tagRef: "testRef"}
	setReference(param)
	assert.Len(t, apiParamRefChain, 1)
	if len(apiParamRefChain) == 1 {
		assert.Equal(t, "testRef", apiParamRefChain[0])
	}
	apiParamRefChain = []string{}
}

func TestSetReference_TagItems(t *testing.T) {
	param := make(map[string]interface{})
	param[tagSchema] = map[string]interface{}{tagItems: map[string]interface{}{}}
	setReference(param)
	assert.Len(t, apiParamRefChain, 0)

	param[tagSchema] = map[string]interface{}{tagItems: map[string]interface{}{tagRef: "testRef"}}
	setReference(param)
	assert.Len(t, apiParamRefChain, 1)
	if len(apiParamRefChain) == 1 {
		assert.Equal(t, "testRef", apiParamRefChain[0])
	}
	apiParamRefChain = []string{}
}
