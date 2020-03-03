package meta

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestIsLargerVersionNum(t *testing.T) {
	oldVersion := "1.2.4"
	newVersion := "2.1.4"

	isLarger := IsLargerVersionNum(newVersion, oldVersion)
	assert.Equal(t, true, isLarger)

	newVersion = "1.1.4"
	isLarger = IsLargerVersionNum(newVersion, oldVersion)
	assert.Equal(t, false, isLarger)

	newVersion = "1.2.3"
	isLarger = IsLargerVersionNum(newVersion, oldVersion)
	assert.Equal(t,false, isLarger)

	newVersion = "1.2.5"
	isLarger = IsLargerVersionNum(newVersion, oldVersion)
	assert.Equal(t,true, isLarger)

	newVersion = "1.3.4"
	isLarger = IsLargerVersionNum(newVersion, oldVersion)
	assert.Equal(t,true, isLarger)
}

func TestGetUpgradeVersions(t *testing.T) {
	allVersion := []string {"v1.2.3", "v1.2.4", "v2.0.0", "v2.0.1"}
	currentVersion := "1.2.4"

	upgradeVersions := GetUpgradeVersions(currentVersion, allVersion)
	assert.Equal(t, []string{"v2.0.0", "v2.0.1"}, upgradeVersions)

	currentVersion = "2.0.1"
	upgradeVersions = GetUpgradeVersions(currentVersion, allVersion)
	assert.Equal(t, []string(nil), upgradeVersions)
}