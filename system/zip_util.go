// Package system
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package system

import (
	"archive/zip"
	"compress/gzip"
)

// 定义zip/tar.gz解压时的方法
type zipData interface {
	setGReader(gr *gzip.Reader)
	setZReader(zr *zip.ReadCloser)
	unZip() error
	unGzip() error
}

type zipReader struct {
	// zip解压后的reader
	zReader *zip.ReadCloser
	// tar.gz解压后的reader
	gReader *gzip.Reader
}
