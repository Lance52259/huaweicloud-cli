package cli

import (
	"github.com/stretchr/testify/assert"
	"os"
	"runtime"
	"testing"
)

func Test_getUpdateParam(t *testing.T) {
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

func Test_getDestFromCmd(t *testing.T) {
	cmd := string(os.PathSeparator) + "D" + string(os.PathSeparator) + "hcloud.exe"
    dest := getDestFromCmd(cmd)

    expect := string(os.PathSeparator) + "D" + string(os.PathSeparator)
    assert.Equal(t, expect, dest)
}

func Test_parseAndGetLatestVersion(t *testing.T) {
    versions := []string {"v1.0.0.0", "v1.0.2.0", "v2.0.0.1"}

    latestVersion := parseAndGetLatestVersion(versions)
    assert.Equal(t, latestVersion, "2.0.0.1")
}

func Test_isNeedUpdate(t *testing.T) {
	currentMetaVer := "1.0.1.0"
	latestMetaVer := "2.0.0.0"

	currentCliVer := "1.0.1"
	latestCliVer := "2.0.0"
	isUpdate := isNeedUpdate(currentMetaVer, latestMetaVer, currentCliVer, latestCliVer)
	assert.Equal(t, true, isUpdate)

	currentMetaVer = "1.0.1.0"
	latestMetaVer = "1.0.1.0"

	currentCliVer = "1.0.1"
	latestCliVer = "2.0.1"
	isUpdate = isNeedUpdate(currentMetaVer, latestMetaVer, currentCliVer, latestCliVer)
	assert.Equal(t, true, isUpdate)

	currentMetaVer = "1.0.1.0"
	latestMetaVer = "2.0.1.0"

	currentCliVer = "1.0.1"
	latestCliVer = "1.0.1"
	isUpdate = isNeedUpdate(currentMetaVer, latestMetaVer, currentCliVer, latestCliVer)
	assert.Equal(t,true, isUpdate)

	currentMetaVer = "1.0.1.0"
	latestMetaVer = "1.0.1.0"

	currentCliVer = "1.0.1"
	latestCliVer = "1.0.1"
	isUpdate = isNeedUpdate(currentMetaVer, latestMetaVer, currentCliVer, latestCliVer)
	assert.Equal(t,false, isUpdate)
}

func Test_getUpgradeVersion(t *testing.T) {
	currentVersion := "1.0.0"
	latestVersion := "2.0.1"

	upgradeVersion := getUpgradeVersion(currentVersion, latestVersion)
	assert.Equal(t, "2.0.1", upgradeVersion)

	latestVersion = "1.0.0"
	upgradeVersion = getUpgradeVersion(currentVersion, latestVersion)
	assert.Equal(t,"", upgradeVersion)
}

func Test_checkUpgradeParam(t *testing.T) {
	cmd := []string {"hcloud", "update", "--help"}
	err := checkUpgradeParam(cmd)
    assert.Equal(t,  "this is help", err.Error())

	cmd = []string {"hcloud", "update", "--count=1"}
	err = checkUpgradeParam(cmd)
	assert.Equal(t, "param error", err.Error())
}