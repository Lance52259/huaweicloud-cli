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
	assert.Equal(t, FC_HELP, fCache.fcType)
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

	helpInfo := fCache.data.(ItemList)
	assert.Equal(t, "aom", helpInfo.Items[0])
	assert.Equal(t, true, fCache.isExpired())

	err = fCache.updateTime()
	assert.Nil(t, err)

	err = fCache.load()
	assert.Nil(t, err)

	newHelpInfo := fCache.data.(ItemList)
	assert.Equal(t, "aom", newHelpInfo.Items[0])
	assert.Equal(t, false, fCache.isExpired())

	_ = os.Remove(filePath)
}

func TestGetServicesOrOperationsFromLocal(t *testing.T) {
	fileName := "ecs/apis.json"

	result, isExpired, err := GetServicesOrOperationsFromLocal(fileName)
	assert.NotNil(t, err)
	assert.Nil(t, result)
	assert.False(t, isExpired)
}