// Package internal
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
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
