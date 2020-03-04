package meta

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGetUpgradeVersions(t *testing.T) {
	allVersion := []string {"v1.2.3", "v1.2.4", "v2.0.0", "v2.0.1"}
	currentVersion := "1.2.4"

	upgradeVersions := GetUpgradeVersions(currentVersion, allVersion)
	assert.Equal(t, []string{"v2.0.0", "v2.0.1"}, upgradeVersions)

	currentVersion = "2.0.1"
	upgradeVersions = GetUpgradeVersions(currentVersion, allVersion)
	assert.Equal(t, []string(nil), upgradeVersions)
}