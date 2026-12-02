// Package internal
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package internal

import "io/fs"

// Result mirrors the JS CLI return shape { exitCode, stdout, stderr }.
type Result struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

// Options carries the parsed global flags.
type Options struct {
	Format  string
	Out     string
	Variant string
}

// Context provides runtime dependencies.
type Context struct {
	CWD    string
	DataFS fs.FS
}
