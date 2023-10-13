// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package common

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"testing"
)

func TestSetDefaultPath(t *testing.T) {
	err := SetCliNameAndDefaultPath()
	assert.Nil(t, err)
	assert.Contains(t, GetLogPath(), filepath.Join(util.Separator+util.CliShortName, "log"))
}

func TestSetDefaultNonRootPath(t *testing.T) {
	err := SetCliNameAndDefaultPath()
	assert.Nil(t, err)
	for _, value := range []string{util.TrueStr, util.FalseStr} {
		SetMetadataPath(value)
		assert.Contains(t, GetLogPath(), filepath.Join(util.Separator+util.CliShortName, logPathName))
		if value == util.FalseStr {
			assert.Contains(t, GetTemplateMetaPath(), filepath.Join(util.Separator+util.CliShortName, OnlineMetaRepo, TemplateMeta))
		} else {
			assert.Contains(t, GetTemplateMetaPath(), filepath.Join(util.Separator+util.CliShortName, OfflineMetaRepo, TemplateMeta))
		}
	}
}

func TestIsAnyFileExistInDir(t *testing.T) {
	currentPath := filepath.Join(RootPath, "test")
	util.RemovePath(currentPath)
	exist := IsAnyFileExistInDir(RootPath, "test")
	assert.False(t, exist)
	err := util.MakeDirIfNotExist(currentPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	exist = IsAnyFileExistInDir(RootPath, "test")
	assert.False(t, exist)
	testPath := filepath.Join(currentPath, "testPath")
	err = util.MakeDirIfNotExist(testPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	exist = IsAnyFileExistInDir(RootPath, "test")
	assert.False(t, exist)
	filePath := filepath.Join(testPath, "test.txt")
	err = os.WriteFile(filePath, []byte("test.txt"), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	exist = IsAnyFileExistInDir(RootPath, "test")
	assert.True(t, exist)
	util.RemovePath(currentPath)
}

func TestGetServicesMetaPath(t *testing.T) {
	servicesPath := GetServicesMetaPath(false)
	assert.Contains(t, servicesPath, ServiceListCnFile)
	servicesPath = GetServicesMetaPath(true)
	assert.Contains(t, servicesPath, ServiceListOriginCnFile)
	util.RequestHeaderLang = util.RequestHeaderEn
	servicesPath = GetServicesMetaPath(false)
	assert.Contains(t, servicesPath, ServiceListEnFile)
	servicesPath = GetServicesMetaPath(true)
	assert.Contains(t, servicesPath, ServiceListOriginEnFile)
	util.RequestHeaderLang = util.RequestHeaderCn
}

func TestGetEndpointsMetaPath(t *testing.T) {
	endpointsPath := GetEndpointsMetaPath("HWCloudCLITest", false)
	assert.Contains(t, endpointsPath, EndpointsCnFile)
	endpointsPath = GetEndpointsMetaPath("HWCloudCLITest", true)
	assert.Contains(t, endpointsPath, EndpointsOriginCnFile)
	util.RequestHeaderLang = util.RequestHeaderEn
	endpointsPath = GetEndpointsMetaPath("HWCloudCLITest", false)
	assert.Contains(t, endpointsPath, EndpointsEnFile)
	endpointsPath = GetEndpointsMetaPath("HWCloudCLITest", true)
	assert.Contains(t, endpointsPath, EndpointsOriginEnFile)
	util.RequestHeaderLang = util.RequestHeaderCn
}

func TestGetOperationsMetaPath(t *testing.T) {
	operationsPath := GetOperationsMetaPath("HWCloudCLITest", false)
	assert.Contains(t, operationsPath, ApiListCnFile)
	operationsPath = GetOperationsMetaPath("HWCloudCLITest", true)
	assert.Contains(t, operationsPath, ApiListOriginCnFile)
	util.RequestHeaderLang = util.RequestHeaderEn
	operationsPath = GetOperationsMetaPath("HWCloudCLITest", false)
	assert.Contains(t, operationsPath, ApiListEnFile)
	operationsPath = GetOperationsMetaPath("HWCloudCLITest", true)
	assert.Contains(t, operationsPath, ApiListOriginEnFile)
	util.RequestHeaderLang = util.RequestHeaderCn
}
