package config

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGetVersion(t *testing.T) {

	var version = GetVersion()
	assert.NotNil(t, version)

}

func TestGetCopyright(t *testing.T) {

	var copyright = GetCopyright()
	assert.NotNil(t, copyright)

}
func TestShowCliInfo(t *testing.T) {

	ShowCliInfo()
	assert.True(t, true)
}