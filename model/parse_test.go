// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"encoding/xml"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"testing"
)

func TestMarshalXML(t *testing.T) {
	var nullBodyMap = ApiRequestBodyMap{}
	err := nullBodyMap.MarshalXML(nil, xml.StartElement{})
	assert.Nil(t, err)

	nullBodyItem := ApiRequestBodyItem{}
	err = nullBodyItem.MarshalXML(nil, xml.StartElement{})
	assert.Nil(t, err)

	testMap := map[string]interface{}{
		"app_name": "app",
		"autumns": []interface{}{
			"2.2", "3.9",
		},
		"calm": []interface{}{
			util.FalseStr, util.TrueStr, util.TrueStr,
		},
		"checkpoint_type": "LAST_READ",
		"indifferent_style": []interface{}{
			"1", "2",
		}, "spring_type": []interface{}{
			"spring01", "spring02",
		},
	}
	body, err := xml.MarshalIndent(ApiRequestBodyMap(testMap), util.NullString, util.Tabs)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, body, 499)
	assert.Contains(t, string(body), `	<autumns>
		<autumns>2.2</autumns>
		<autumns>3.9</autumns>
	</autumns>`)

	newTestMap := map[string]interface{}{ParamPositionBody: testMap}
	body, err = xml.MarshalIndent(ApiRequestBodyMap(newTestMap), util.NullString, util.Tabs)
	assert.Nil(t, err)
	if err == nil {
		assert.Len(t, body, 535)
		assert.Contains(t, string(body), "<body>")
		assert.Contains(t, string(body), "</body>")
	}
}

func TestMarshalIndentComplex(t *testing.T) {
	testMap := map[string]interface{}{
		"app_name": "app",
		"wintertime": []interface{}{
			"2.2", "3.9",
		},
		"zest_style": []interface{}{
			util.FalseStr, util.TrueStr, util.FalseStr,
		},
		"checkpoint_type": "LAST_READ",
		"indifferent_style": []interface{}{
			"11", "12",
		}, "springtime": []interface{}{
			"test1", "test2",
		},
		"complexItem": []interface{}{
			[]interface{}{
				"我是001", "我是002",
			},
		},
		"complexMap": map[string]interface{}{
			"app_num": map[string]interface{}{
				"size":  2,
				"total": 9,
			},
		},
	}
	body, err := xml.MarshalIndent(ApiRequestBodyMap(testMap), util.NullString, util.Tabs)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, body, 792)
	assert.Contains(t, string(body), "<complexMap>")
	assert.Contains(t, string(body), "<app_num>")
}

func TestMarshalIndentArray(t *testing.T) {
	testItem := []interface{}{
		[]interface{}{
			[]interface{}{
				"ss", "bb", "rr",
			},
		},
	}
	body, err := xml.MarshalIndent(ApiRequestBodyItem(testItem), util.NullString, util.Tabs)
	assert.Nil(t, err)
	if err == nil {
		except := `<ApiRequestBodyItem>
	<ApiRequestBodyItem>
		<ApiRequestBodyItem>
			<ApiRequestBodyItem>ss</ApiRequestBodyItem>
			<ApiRequestBodyItem>bb</ApiRequestBodyItem>
			<ApiRequestBodyItem>rr</ApiRequestBodyItem>
		</ApiRequestBodyItem>
	</ApiRequestBodyItem>
</ApiRequestBodyItem>`
		assert.Equal(t, except, string(body))
	}

}

func TestSetApiCustomProfile(t *testing.T) {
	ctx, err := prepareAkSkProfilesForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}

	testParams := common.InputParams{config.ProfileParam: &common.InputParam{Value: "testTime01", HasParsed: true}}
	err = ctx.Command.SetApiCustomProfile(testParams, "test")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testTime01", ctx.Command.Conf.CustomProfile.ProfileName)

	testParams = common.InputParams{config.ProfileOldParam: &common.InputParam{Value: "testTime02", HasParsed: true}}
	ctx.Command.Conf.CustomProfile = nil
	err = ctx.Command.SetApiCustomProfile(testParams, "test")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testTime02", ctx.Command.Conf.CustomProfile.ProfileName)
}

func TestIsSpecialServiceApi(t *testing.T) {
	isSpecialServerApi, isCustomizeBodyApi := IsSpecialServiceApi("RDS", "CreateInstance/v3")
	assert.True(t, isSpecialServerApi)
	assert.False(t, isCustomizeBodyApi)

	isSpecialServerApi, isCustomizeBodyApi = IsSpecialServiceApi("Meeting", "ShowMeetingFileList/v1")
	assert.True(t, isSpecialServerApi)
	assert.True(t, isCustomizeBodyApi)

	isSpecialServerApi, isCustomizeBodyApi = IsSpecialServiceApi("meeting", "showmeetingfilelist")
	assert.True(t, isSpecialServerApi)
	assert.True(t, isCustomizeBodyApi)

	isSpecialServerApi, isCustomizeBodyApi = IsSpecialServiceApi("Meeting", "ShowMeeting")
	assert.False(t, isSpecialServerApi)
	assert.False(t, isCustomizeBodyApi)

	isSpecialServerApi, isCustomizeBodyApi = IsSpecialServiceApi("Meeting", "ShowMeetingFileList/v3")
	assert.False(t, isSpecialServerApi)
	assert.False(t, isCustomizeBodyApi)
}

func TestParseCustomParamValue(t *testing.T) {
	ctx, err := prepareAkSkProfilesForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams = common.InputParams{config.ProfileParam: &common.InputParam{Value: "testTime01", HasParsed: true}}
	paramValue := &common.InputParam{Value: "aa"}
	err = ctx.ParseCustomParamValue(paramValue, "test")
	assert.Nil(t, err)
	assert.Equal(t, "aa", paramValue.Value)

	paramValue = &common.InputParam{Value: "custom.aa", IsCustom: true}
	err = ctx.ParseCustomParamValue(paramValue, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR,
		"testTime01", "test", util.CliShortName, "testTime01")))
	assert.Equal(t, "testTime01", ctx.Command.Conf.CustomProfile.ProfileName)
}

func TestIsInCustomizeBody(t *testing.T) {
	testValue := &common.InputParam{Value: "testValue"}
	err := IsInCustomizeBody(testValue, "testKey", false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, "EOF"))

	err = IsInCustomizeBody(testValue, "testKey", true)
	util.EqualError(t, err, fmt.Sprint(util.UseError, "EOF"))
}

func TestHandleParamType(t *testing.T) {
	testValue := &common.InputParam{Value: "testValue"}
	err := handleParamType(testValue, "a", config.RegionOldParam)
	assert.Nil(t, err)
	assert.True(t, testValue.ParamPosition == common.SystemPosParam)
	err = handleParamType(testValue, "B", config.RegionOldParam)
	assert.Nil(t, err)
	assert.True(t, testValue.ParamPosition == common.ApiPosParam)
	err = handleParamType(testValue, "c", config.RegionOldParam)
	assert.Nil(t, err)
	assert.True(t, testValue.ParamPosition == common.SysAndApiPosParam)
	testValue.ParamPosition = util.NullString
	err = handleParamType(testValue, "d", config.RegionOldParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))
	assert.Equal(t, util.NullString, testValue.ParamPosition)
}
