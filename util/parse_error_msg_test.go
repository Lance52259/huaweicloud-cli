// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package util

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGetErrInfo(t *testing.T) {
	originStr := "test"
	errCode, errMsg := GetErrInfo(originStr)
	assert.Equal(t, NullString, errCode)
	assert.Equal(t, NullString, errMsg)

	originStr = `{"error_msg": "Invalid instance ID format.","error_code": "DCS.4061", "error_ext_msg": null}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "DCS.4061", errCode)
	assert.Equal(t, "Invalid instance ID format.", errMsg)

	originStr = `{"errorCode": "DIS.4332","message": "app not found. "}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "DIS.4332", errCode)
	assert.Equal(t, "app not found. ", errMsg)

	originStr = `{"request_id": "3324ce1d8e8f22e182f3908d0e8cb32b","code": "SMN.0005","message": "Parameter: TopicUrn is invalid."}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "SMN.0005", errCode)
	assert.Equal(t, "Parameter: TopicUrn is invalid.", errMsg)

	originStr = `{"errorcode": ["1109"]}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "1109", errCode)
	assert.Equal(t, NullString, errMsg)

	originStr = `{"code": 400,"element": "Bad Request","message": "The system received a request which cannot be recognized",
             "details": {"details": "The request is invalid.","code": "ces.0011"}}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "ces.0011", errCode)
	assert.Equal(t, "The system received a request which cannot be recognized", errMsg)

	originStr = `{"result": null,"error": {"code": "DEV-31-50010","reason": "权限不足，请核对后再试。","url": null},"status": "error"}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "DEV-31-50010", errCode)
	assert.Equal(t, NullString, errMsg)

	originStr = `{"error": {"error_code": "CDN.0105","error_msg": "The acceleration domain name does not exist."}}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "CDN.0105", errCode)
	assert.Equal(t, "The acceleration domain name does not exist.", errMsg)

	originStr = `{"error": {"error_code": 1000,"error_msg": "The acceleration domain name does not exist."}}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Contains(t, "1000", errCode)
	assert.Equal(t, "The acceleration domain name does not exist.", errMsg)
}

func TestGetErrCodeAndMsgFromRespBody_MultiCodesAndMsgs(t *testing.T) {
	responseBody := `{"kind": "Status","apiVersion": "v1","metadata": {},"status": "Failure","code": 400,
 "errorCode": "CCE.02400001","errorMessage": "Invalid request.","message": "Wrong cluster id","reason": "BadRequest"}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "CCE.02400001", code)
	assert.Equal(t, NullString, msg)

	responseBody = `{"errCode": "CDM.0001",
 "externalMessage": "The resource does not exist or is illegal, Please contact technical support for assistance!",
"error_code": "CDM.0001","error_msg": "The resource does not exist or is illegal, Please contact technical support for assistance!"}`
	bodyMap, err = buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg = getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "CDM.0001", code)
	assert.Equal(t, "The resource does not exist or is illegal, Please contact technical support for assistance!", msg)
}

func TestGetErrCodeAndMsgFromRespBody_LongMsg(t *testing.T) {
	responseBody := `{"error": {"code": "AS.3045","message": "[{\"id\":\"rr\",\"errorCode\":\"AS.3020\",\"detail\":\"The AS policy does not exist.\"}]"}}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "AS.3045", code)
	assert.Equal(t, "[{\"id\":\"rr\",\"errorCode\":\"AS.3020\",\"detail\":\"The AS policy does not exist.\"}]", msg)
}

func TestGetErrCodeAndMsgFromRespBody_ChineseMsg(t *testing.T) {
	responseBody := `{"error": {"code": "CH.010202","message": "添加失败"},"status": "failed"}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "CH.010202", code)
	assert.Equal(t, "添加失败", msg)
}

func TestGetErrCodeAndMsgFromRespBody_NoCode(t *testing.T) {
	responseBody := `{"NeutronError": {"message": "Rules on create_group by xxx disallowed by policy","type": "PolicyNotAuthorized","detail": ""}}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, NullString, code)
	assert.Equal(t, "Rules on create_group by xxx disallowed by policy", msg)
}

func TestGetErrCodeAndMsgFromRespBody_Slice(t *testing.T) {
	responseBody := `{"errors": [{"errorCode": "SVCSTG.SWR.4010000","errorMessage": "test Error","detail": ""}]}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "SVCSTG.SWR.4010000", code)
	assert.Equal(t, "test Error", msg)

	responseBody = `[{"errors": [{"errorCode": "SVCSTG.SWR.4010000","errorMessage": "Test Error","detail": ""}]}]`
	var dateMap interface{}
	err = ConvertStrToMap(responseBody, &dateMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	bodyArray, ok := dateMap.([]interface{})
	if !ok {
		return
	}
	code, msg = getErrCodeAndMsgFromRespBody(bodyArray)
	assert.Equal(t, "SVCSTG.SWR.4010000", code)
	assert.Equal(t, "Test Error", msg)
}

func TestGetErrCodeAndMsgFromRespBody_CodeNotStandard(t *testing.T) {
	responseBody := `{"error": {"code": 404,"message": "X-Subject-Test is invalid in the request","title": "Not Found"}}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "404", code)
	assert.Equal(t, "X-Subject-Test is invalid in the request", msg)
}
