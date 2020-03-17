package meta

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSetDefaultPath(t *testing.T) {

	SetDefaultPath()
	GetCustomMetaPath()
	GetTemplateMetaPath()
}

func TestClearMeta(t *testing.T) {

	SetDefaultPath()
	ClearMeta()
}

func TestGetAllService(t *testing.T) {
    services := GetAllService()
    assert.Nil(t, services)
}

func TestGetServiceOperations(t *testing.T) {
    service := "ECS"
    result := GetServiceOperations(service)
    assert.Nil(t, result)
}