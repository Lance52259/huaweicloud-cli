// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"archive/tar"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/util"
)

func TestValidateExtractPath(t *testing.T) {
	tempDir := t.TempDir()
	targetPath := filepath.Join(tempDir, "subdir", "file.txt")
	assert.True(t, validateExtractPath(tempDir, targetPath))

	targetPath = filepath.Join(tempDir, "file.txt")
	assert.True(t, validateExtractPath(tempDir, targetPath))

	assert.True(t, validateExtractPath(tempDir, tempDir))

	assert.False(t, validateExtractPath(tempDir, filepath.Join(tempDir, "..", "file.txt")))
	assert.False(t, validateExtractPath(tempDir, filepath.Join(tempDir, "..", "..", "etc", "passwd")))

	secretPath := filepath.Join(tempDir, "..secretfile")
	assert.True(t, validateExtractPath(tempDir, secretPath))

	if !util.IsWindows() {
		assert.False(t, validateExtractPath("/tmp", "/var/file.txt"))
	}
}

func TestRejectSymlinkEntry(t *testing.T) {
	err := rejectSymlinkEntry("test.txt", 0600)
	assert.Nil(t, err)

	err = rejectSymlinkEntry("testdir", os.ModeDir|0700)
	assert.Nil(t, err)

	err = rejectSymlinkEntry("link.txt", os.ModeSymlink|0600)
	assert.NotNil(t, err)
	if cliErr, ok := err.(util.CliErrorType); ok {
		assert.Contains(t, cliErr.GetErrorMessage(), util.CliError)
	}
}

func TestRejectTarSymlinkEntry(t *testing.T) {
	header := &tar.Header{Typeflag: tar.TypeReg}
	err := rejectTarSymlinkEntry(header)
	assert.Nil(t, err)

	header = &tar.Header{Typeflag: tar.TypeDir}
	err = rejectTarSymlinkEntry(header)
	assert.Nil(t, err)

	header = &tar.Header{Typeflag: tar.TypeSymlink}
	err = rejectTarSymlinkEntry(header)
	assert.NotNil(t, err)
	if cliErr, ok := err.(util.CliErrorType); ok {
		assert.Contains(t, cliErr.GetErrorMessage(), util.CliError)
	}

	header = &tar.Header{Typeflag: tar.TypeLink}
	err = rejectTarSymlinkEntry(header)
	assert.NotNil(t, err)
	if cliErr, ok := err.(util.CliErrorType); ok {
		assert.Contains(t, cliErr.GetErrorMessage(), util.CliError)
	}
}

func TestGetCliMode(t *testing.T) {
	result := getCliMode("non_existent_file_for_test")
	assert.Equal(t, os.FileMode(0700), result)

	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "test_cli")
	err := os.WriteFile(tempFile, []byte("test"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	result = getCliMode(tempFile)
	assert.NotEqual(t, os.FileMode(0700), result)
}
