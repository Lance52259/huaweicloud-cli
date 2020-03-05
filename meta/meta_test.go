package meta

import (
	"testing"
)

func TestSetDefaultPath(t *testing.T) {

	SetDefaultPath()
	GetCustomMetaPath()
	GetTemplateMetaPath()
}