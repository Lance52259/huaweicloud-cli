// Package hcopen
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package hcopen

import (
	"embed"
	"io/fs"
)

//go:embed data
var embeddedData embed.FS

// DataRoot returns the embedded data filesystem rooted at the "data" subdirectory,
// so that paths like "roadmap/index.json" resolve directly.
func DataRoot() fs.FS {
	sub, err := fs.Sub(embeddedData, "data")
	if err != nil {
		panic("hcopen: embedded data directory missing: " + err.Error())
	}
	return sub
}
