package meta

import (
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