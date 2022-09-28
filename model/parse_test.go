// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"encoding/xml"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

func TestMarshalXML(t *testing.T) {
	var nullBodyMap ApiRequestBodyMap
	err := nullBodyMap.MarshalXML(nil, xml.StartElement{})
	assert.Nil(t, err)

	var nullBodyItem ApiRequestBodyItem
	err = nullBodyItem.MarshalXML(nil, xml.StartElement{})
	assert.Nil(t, err)

	testMap := map[string]interface{}{
		"app_name": "app",
		"autumns": []interface{}{
			"2.2", "3.9",
		},
		"calm": []interface{}{
			"false", "true", "true",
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
			"false", "true", "false",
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
	configure, err := prepareAkSkProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	command := InitCommand()
	command.Conf.Configuration = configure
	userParams := meta.UserParams{
		config.ProfileFieldWithCli: &meta.UserParamValue{Value: "testTime01", HasParsed: true},
	}
	err = command.SetApiCustomProfile(userParams, "test")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testTime01", command.Conf.CustomProfile.ProfileName)

	userParams = meta.UserParams{
		config.ProfileField: &meta.UserParamValue{Value: "testTime02", HasParsed: true},
	}
	command.Conf.CustomProfile = nil
	err = command.SetApiCustomProfile(userParams, "test")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testTime02", command.Conf.CustomProfile.ProfileName)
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
	configure, err := prepareAkSkProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &config.Conf{Configuration: configure}
	context := InitializeMiddleContext(conf, nil)
	context.Command.Conf.Configuration = configure
	context.InputParams = meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "testTime01", HasParsed: true}}
	paramValue := &meta.UserParamValue{Value: "aa"}
	err = context.ParseCustomParamValue(paramValue, "test")
	assert.Nil(t, err)
	assert.Equal(t, "aa", paramValue.Value)

	paramValue = &meta.UserParamValue{Value: "custom.aa", IsCustom: true}
	err = context.ParseCustomParamValue(paramValue, "test")
	assert.NotNil(t, err)
	assert.Equal(t, "testTime01", context.Command.Conf.CustomProfile.ProfileName)
}

func TestIsInCustomizeBody(t *testing.T) {
	systemParam, both, err := IsInCustomizeBody("testKey", "testValue", false)
	assert.NotNil(t, err)
	assert.False(t, systemParam, both)
	systemParam, both, err = IsInCustomizeBody("testKey", "testValue", true)
	assert.NotNil(t, err)
	assert.False(t, systemParam, both)
}

func TestHandleParamType(t *testing.T) {
	systemParam, both, err := handleParamType("a", config.Region, "testValue")
	assert.Nil(t, err)
	assert.True(t, systemParam)
	assert.False(t, both)
	util.Environment = util.ECloudEnv
	systemParam, both, err = handleParamType("b", config.Region, "testValue")
	assert.Nil(t, err)
	assert.False(t, systemParam)
	assert.False(t, both)
	util.Environment = util.BetaEnv
	systemParam, both, err = handleParamType("B", config.Region, "testValue")
	assert.Nil(t, err)
	assert.False(t, systemParam, both)
	systemParam, both, err = handleParamType("c", config.Region, "testValue")
	assert.Nil(t, err)
	assert.False(t, systemParam)
	assert.True(t, both)
	systemParam, both, err = handleParamType("d", config.Region, "testValue")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))
	assert.False(t, systemParam, both)
}
