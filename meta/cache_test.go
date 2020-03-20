package meta

import (
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"io/ioutil"
	"os"
	"testing"
)

func TestNewFileCache(t *testing.T) {

	filePath := "service.json"
	fcType := FC_HELP
	fCache := NewFileCache(fcType, filePath)
	assert.Equal(t, FC_HELP, fCache.FcType)
	assert.Equal(t, filePath, fCache.filename)
}

func TestLoadFCache(t *testing.T) {

	service := ItemList{
		Description: "huawei cloud cli support open service",
		UpdateTime:  158,
		Items:       []string{"aom", "ecs", "evs"},
	}

	serviceBytes, err := json.MarshalIndent(service, "", "\t")
	assert.Nil(t, err)

	filePath := "service.json"
	err = ioutil.WriteFile(filePath, serviceBytes, 0600)
	assert.Nil(t, err)

	fcType := FC_HELP
	fCache := NewFileCache(fcType, filePath)

	err = fCache.load()
	assert.Nil(t, err)

	helpInfo := fCache.Data.(*ItemList)
	assert.Equal(t, "aom", helpInfo.Items[0])
	assert.Equal(t, true, fCache.IsExpired())

	err = fCache.UpdateTime()
	assert.Nil(t, err)

	err = fCache.load()
	assert.Nil(t, err)

	newHelpInfo := fCache.Data.(*ItemList)
	assert.Equal(t, "aom", newHelpInfo.Items[0])
	assert.Equal(t, false, fCache.IsExpired())

	_ = os.Remove(filePath)
}

func TestLoadEndpointCache(t *testing.T) {

	iamHost := ServiceInfo{
		Service:        "iam",
		SupportGlobal:  true,
		GlobalEndPoint: "iam.myhuaweicloud.com",
		EndPoint:       endPointInfo{
			Normal:  normalEndpoint{
				Region:   []string{"cn-northeast-1"},
				Endpoint: "myhuaweicloud.com",
			},
			Special: []specialEndpoint{
				{
					Region:   "ap-southeast-1",
					Scheme:   "HTTPS",
					Endpoint: "iam.ap-southeast-1.myhwclouds.com",
				},
			},
		},
		UpdateTime:     0,
	}

	hostBytes, err := json.MarshalIndent(iamHost, "", "\t")
	assert.Nil(t, err)

	filePath := "host.json"
	err = ioutil.WriteFile(filePath, hostBytes, 0600)
	assert.Nil(t, err)

	fcType := FC_HOST
	fCache := NewFileCache(fcType, filePath)

	err = fCache.load()
	assert.Nil(t, err)

	HostInfo := fCache.Data.(*ServiceInfo)
	assert.Equal(t, "iam", HostInfo.Service)
	assert.Equal(t, true, fCache.IsExpired())

	err = fCache.UpdateTime()
	assert.Nil(t, err)
	err = fCache.load()
	assert.Nil(t, err)

	newHostInfo := fCache.Data.(*ServiceInfo)
	assert.Equal(t, "iam", newHostInfo.Service)
	assert.Equal(t, false, fCache.IsExpired())

	_ = os.Remove(filePath)
}

func TestGetEndpointCache(t *testing.T) {

	SetDefaultPath()
	_, err := GetEndpointCache("test")
	assert.NotNil(t, err)
}

func TestGetTemplateCache(t *testing.T) {

	SetDefaultPath()
	_, err := GetTemplateCache("ecs", "CreateServers")
	assert.NotNil(t, err)
}

func TestGetServicesOrOperationsFromLocal(t *testing.T) {
	SetDefaultPath()
	fileName := GetTemplateMetaPath() + "ecs" + string(os.PathSeparator) + "apis.json"

	result, isExpired, err := GetServicesOrOperationsFromLocal(fileName)
	assert.NotNil(t, err)
	assert.Nil(t, result)
	assert.False(t, isExpired)
}
