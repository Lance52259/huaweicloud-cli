package cli

import (
	"github.com/stretchr/testify/assert"
	"os"
	"runtime"
	"testing"
)

func TestGetUpdateParam(t *testing.T) {
	systemType, fileType, contentType := getUpdateParam()

	if "windows" == runtime.GOOS {
		assert.Equal(t, "windows", systemType)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	} else if "darwin" == runtime.GOOS {
		assert.Equal(t,"mac", systemType)
		assert.Equal(t,"tgz", fileType)
		assert.Equal(t,"application/gzip", contentType)
	} else {
		assert.Equal(t,"linux", systemType)
		assert.Equal(t,"tgz", fileType)
		assert.Equal(t,"application/gzip", contentType)
	}
}

func TestIsNeedUpdate(t *testing.T) {

	currentCliVer := "1.0.1"
	latestCliVer := "2.0.0"
	isUpdate := isNeedUpdate(currentCliVer, latestCliVer)
	assert.Equal(t, true, isUpdate)

	currentCliVer = "1.0.1"
	latestCliVer = "2.0.1"
	isUpdate = isNeedUpdate(currentCliVer, latestCliVer)
	assert.Equal(t, true, isUpdate)

	currentCliVer = "1.0.1"
	latestCliVer = "1.0.1"
	isUpdate = isNeedUpdate(currentCliVer, latestCliVer)
	assert.Equal(t,false, isUpdate)

	currentCliVer = "1.0.1"
	latestCliVer = "1.0.1"
	isUpdate = isNeedUpdate(currentCliVer, latestCliVer)
	assert.Equal(t,false, isUpdate)
}

func TestCheckUpgradeParam(t *testing.T) {
	cmd := []string {"hcloud", "update", "--help"}
	err := checkUpgradeParam(cmd)
    assert.Equal(t,  "this is help", err.Error())

	cmd = []string {"hcloud", "update", "--count=1"}
	err = checkUpgradeParam(cmd)
	assert.Equal(t, "param error", err.Error())
}

func TestCalShaValue(t *testing.T) {
	str := "1234"
	result, err := calShaValue([]byte(str))
	assert.Nil(t, err)
	expectValue := "03ac674216f3e15c761ee1a5e255f067953623c8b388b4459e13f978d7c846f4"
	assert.Equal(t, expectValue, result)
}

func TestGetFileMode(t *testing.T) {
	result := getFileMode("hcloud.exe")
	assert.Equal(t, os.FileMode(0x1ed), result)
}
