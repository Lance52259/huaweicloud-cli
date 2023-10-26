// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package resource

import (
	"fmt"
	"github.com/c-bata/go-prompt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"testing"
)

var (
	operation = OperationList{
		UpdateTime: 158,
		IsMultiple: true,
		ApiList: map[string]OperationDefinition{
			"createamberservers": {
				Name:     "CreateAmberServers",
				Versions: []string{"v3", "v2", "v1"},
				Suggests: map[string]string{"v1": "v1 desc", "v2": "v2 desc", "v3": "v3 desc"},
			},
		},
	}
	endpointsTemp = EndpointList{
		Service:    "test",
		UpdateTime: 158,
		GroupList: []EndpointDefinition{{Region: "test1", GroupId: "testGroupId", Endpoints: []string{"test1.endpoint.xx"}},
			{Region: "test2", GroupId: "testGroupId", Endpoints: []string{"test2.endpoint.xx"}}},
	}
)

func TestNewFileCache(t *testing.T) {
	fcData := &ServiceList{}
	fCache := NewFileCache(ServiceCacheType, common.ServiceListFile, fcData, false)
	assert.Equal(t, ServiceCacheType, fCache.FcType)
	assert.Equal(t, common.ServiceListFile, fCache.filename)
	assert.Equal(t, fcData, fCache.Data)
	assert.False(t, fCache.LoadFlag)
}

func TestFileCacheLoad(t *testing.T) {
	service := ServiceList{
		Description: "huawei cloud cli support open service",
		UpdateTime:  158,
		Items: []ServiceDefinition{
			{Service: prompt.Suggest{Text: "HWCloudCliTest"}, Category: "Test", IsGlobal: false},
			{Service: prompt.Suggest{Text: "VPC"}, Category: "网络", IsGlobal: false},
			{Service: prompt.Suggest{Text: "IAM"}, Category: "管理与部署", IsGlobal: true},
		},
	}

	serviceBytes, err := util.ToDefaultStyleByte(service)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	filePath := "service.json"
	fCache := NewFileCache(ServiceCacheType, filePath, &ServiceList{}, false)
	err = fCache.Load()
	util.EqualError(t, err, fmt.Sprint(util.GetMessageWithTwoParam(util.MSG_READ_METADATA_FILE_ERROR, fCache.filename, util.GetMessage(util.MSG_FILE_NOT_EXIST_ERROR))))

	err = os.WriteFile(filePath, serviceBytes, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	err = fCache.Load()
	assert.Nil(t, err)

	serviceInfo, ok := fCache.Data.(*ServiceList)
	assert.True(t, ok)
	if !ok {
		util.RemovePath(filePath)
		return
	}
	assert.Equal(t, "HWCloudCliTest", serviceInfo.Items[0].Service.Text)
	assert.False(t, serviceInfo.Items[0].IsGlobal)
	assert.Equal(t, "Test", serviceInfo.Items[0].Category)
	assert.True(t, serviceInfo.Items[2].IsGlobal)
	assert.True(t, fCache.IsExpired())
	fCache.Write()

	err = fCache.Load()
	assert.Nil(t, err)

	newServiceInfo, ok := fCache.Data.(*ServiceList)
	assert.True(t, ok)
	if ok {
		assert.Equal(t, "HWCloudCliTest", newServiceInfo.Items[0].Service.Text)
		assert.False(t, newServiceInfo.Items[0].IsGlobal)
		assert.Equal(t, "Test", newServiceInfo.Items[0].Category)
		assert.True(t, newServiceInfo.Items[2].IsGlobal)
		assert.False(t, fCache.IsExpired())
	}
	util.RemovePath(filePath)
}

func TestFileCacheUpdateTime(t *testing.T) {
	operation := OperationList{
		UpdateTime: 158,
		ApiList: map[string]OperationDefinition{
			"createamberservers": {
				Name:     "CreateAmberServers",
				Versions: []string{"v3", "v2", "v1"},
				Suggests: map[string]string{"v1": "v1 desc", "v2": "v2 desc", "v3": "v3 desc"},
			}}}

	operationBytes, err := util.ToDefaultStyleByte(operation)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	filePath := "operation.json"
	err = os.WriteFile(filePath, operationBytes, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	fcData := &OperationList{}
	fCache := NewFileCache(OperationCacheType, filePath, fcData, false)
	err = fCache.Load()
	assert.Nil(t, err)

	operationInfo, ok := fCache.Data.(*OperationList)
	assert.True(t, ok)
	if !ok {
		util.RemovePath(filePath)
		return
	}
	assert.Equal(t, []string{"v3", "v2", "v1"}, operationInfo.ApiList["createamberservers"].Versions)
	assert.True(t, fCache.IsExpired())
	fCache.Write()

	err = fCache.Load()
	assert.Nil(t, err)

	newOperationInfo, ok := fCache.Data.(*OperationList)
	assert.True(t, ok)
	if ok {
		assert.Equal(t, []string{"v3", "v2", "v1"}, newOperationInfo.ApiList["createamberservers"].Versions)
		assert.False(t, fCache.IsExpired())
	}
	util.RemovePath(filePath)
}

func TestFileCacheIsExpired(t *testing.T) {
	endpointsTemp := EndpointList{
		Service:    "test",
		UpdateTime: 158,
		GroupList: []EndpointDefinition{{Region: "test1", GroupId: "groupId1", Endpoints: []string{"test1.endpoint.xx"}},
			{Region: "test2", GroupId: "groupId2", Endpoints: []string{"test2.endpoint.xx"}}},
	}

	endpointsBytes, err := util.ToDefaultStyleByte(endpointsTemp)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	filePath := "endpoints_cn.json"
	err = os.WriteFile(filePath, endpointsBytes, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	fCache := NewFileCache(EndpointCacheType, filePath, &EndpointList{}, false)
	err = fCache.Load()
	assert.Nil(t, err)

	endpointInfo, ok := fCache.Data.(*EndpointList)
	assert.True(t, ok)
	if !ok {
		util.RemovePath(filePath)
		return
	}
	assert.Equal(t, endpointsTemp.GroupList, endpointInfo.GroupList)
	assert.True(t, fCache.IsExpired())
	fCache.Write()

	err = fCache.Load()
	assert.Nil(t, err)

	endpointInfo, ok = fCache.Data.(*EndpointList)
	assert.True(t, ok)
	if ok {
		assert.Equal(t, endpointsTemp.GroupList, endpointInfo.GroupList)
		assert.False(t, fCache.IsExpired())
	}
	util.RemovePath(filePath)
}

func TestFileCacheSetCacheData(t *testing.T) {
	apiDef := ApiDefinition{
		Description: "param detail",
		UpdateTime:  158,
	}

	apiDefBytes, err := util.ToDefaultStyleByte(apiDef)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	filePath := "apiDef.json"
	err = os.WriteFile(filePath, apiDefBytes, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	fCache := NewFileCache(ParamCacheType, filePath, &apiDef, true)
	assert.True(t, fCache.LoadFlag)
	assert.Equal(t, &apiDef, fCache.Data)

	err = fCache.Load()
	assert.Nil(t, err)

	apiDefInfo, ok := fCache.Data.(*ApiDefinition)
	assert.True(t, ok)
	if !ok {
		util.RemovePath(filePath)
		return
	}
	assert.Equal(t, "param detail", apiDefInfo.Description)
	// api详情文件永不过期
	assert.False(t, fCache.IsExpired())
	fCache.Write()

	fCache = NewFileCache(ParamCacheType, filePath, &ApiDefinition{}, false)
	err = fCache.Load()
	assert.Nil(t, err)
	newApiDefInfo, ok := fCache.Data.(*ApiDefinition)
	assert.True(t, ok)
	if ok {
		assert.Equal(t, "param detail", newApiDefInfo.Description)
		assert.False(t, fCache.IsExpired())
	}
	util.RemovePath(filePath)
}

func TestParse_OperationList(t *testing.T) {
	list := OperationList{UpdateTime: 11}
	operationBytes, err := util.ToDefaultStyleByte(operation)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	updateTime, err := list.Parse(operationBytes)
	assert.Nil(t, err)
	assert.Equal(t, list.UpdateTime, updateTime)

	operationErr := `{"UpdateTime":158,"apiList":{"createamberservers":{"Name":"CreateAmberServers","Versions":["v3","v2","v1"]}}}`
	_, err = list.Parse([]byte(operationErr))
	util.EqualError(t, err, "API metadata format is invalid")

	operationErr = `{"UpdateTime":158}`
	list = OperationList{UpdateTime: 11}
	_, err = list.Parse([]byte(operationErr))
	util.EqualError(t, err, "no APIs available in the metadata file")
}

func TestParse_EndpointList(t *testing.T) {
	list := EndpointList{UpdateTime: 11}
	endpointsBytes, err := util.ToDefaultStyleByte(endpointsTemp)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	updateTime, err := list.Parse(endpointsBytes)
	assert.Nil(t, err)
	assert.Equal(t, list.UpdateTime, updateTime)

	endpointErr := `{"UpdateTime":158}`
	list = EndpointList{UpdateTime: 11}
	_, err = list.Parse([]byte(endpointErr))
	util.EqualError(t, err, "no endpoint available in the metadata file")
}

func TestRefreshLocalCache(t *testing.T) {
	err := common.SetCliNameAndDefaultPath()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	endpoints := &EndpointList{Service: "test", GroupList: []EndpointDefinition{{Region: "aa", GroupId: "xx", Endpoints: []string{"test"}}}}
	operations := &OperationList{ApiList: map[string]OperationDefinition{"aa": {Name: "AA", Versions: []string{"v2"}}}}
	dates := []CliData{operations, endpoints}
	var fileName string
	tempLang := util.RequestHeaderLang
	util.RequestHeaderLang = util.RequestHeaderCn
	for index, cacheType := range []CacheType{OperationCacheType, EndpointCacheType} {
		RefreshLocalCache("test", cacheType, dates[index])
		if index == 0 {
			apiListName := common.ApiListCnFile
			fileName = common.GetFullFileName("test", apiListName)
		} else {
			endpointsName := common.EndpointsCnFile
			fileName = common.GetFullFileName("test", endpointsName)
		}
		_, err = os.Stat(fileName)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		util.RemovePath(fileName)
	}
	util.RemovePath(filepath.Dir(fileName))
	RefreshLocalCache("test", ParamCacheType, endpoints)
	yamlNameSuffix := util.LangCn
	if util.RequestHeaderLang == util.RequestHeaderEn {
		yamlNameSuffix = util.LangEn
	}
	fileName = common.GetFullFileName("test", fmt.Sprintf("%s_origin_%s.yaml", "operation", yamlNameSuffix))
	_, err = os.Stat(fileName)
	assert.NotNil(t, err)
	if err != nil {
		assert.True(t, os.IsNotExist(err))
	}
	util.RequestHeaderLang = tempLang
}

func TestRefreshServiceLocalCache(t *testing.T) {
	fileName := common.GetServicesMetaPath(false)
	services := []ServiceDefinition{{Service: prompt.Suggest{Text: "test", Description: "test"}, Category: "test", IsGlobal: false}}
	RefreshServiceLocalCache(fileName, services)
	_, err := os.Stat(fileName)
	assert.Nil(t, err)
	util.RemovePath(fileName)
}

func TestApiDefinition_IsNewVersionMetadata(t *testing.T) {
	ad := &ApiDefinition{}
	assert.False(t, ad.isNewEnough())
	ad.CLIVersion = "4.3.6"
	assert.False(t, ad.isNewEnough())
	ad.CLIVersion = "4.3.12"
	assert.False(t, ad.isNewEnough())
	ad.CLIVersion = "4.4"
	assert.True(t, ad.isNewEnough())
	ad.CLIVersion = "4.3.13"
	assert.True(t, ad.isNewEnough())
	ad.CLIVersion = "10.1.1"
	assert.True(t, ad.isNewEnough())
}
