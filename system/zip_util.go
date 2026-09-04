// Package system
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package system

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"strings"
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

// validateExtractPath 校验解压路径未逃逸出目标目录。
// 通过 filepath.Rel 计算相对路径，若结果为 ".." 或以 "../" 开头则表示路径逃逸。
// 注意：文件名以 ".." 开头（如 "..secretfile"）是合法的，不应被误拦。
func validateExtractPath(dstPath, tgPath string) bool {
	rel, err := filepath.Rel(dstPath, tgPath)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// rejectSymlinkEntry 拒绝压缩包中的符号链接条目。
// 防止 archive 内包含恶意 symlink 条目引导文件写入到非目标位置。
// 参数：
//   - name: 条目名称（用于错误信息）
//   - mode: 条目的文件模式（FileInfo().Mode() 或 tar.Header.FileInfo().Mode()）
//
// 返回：若为 symlink 则返回错误，否则返回 nil
func rejectSymlinkEntry(name string, mode os.FileMode) error {
	if mode&os.ModeSymlink != 0 {
		return util.CliTagError(util.GetMessage(util.MSG_COMPRESSING_FILE_PATH_INVALID_ERROR))
	}
	return nil
}

// rejectTarSymlinkEntry 拒绝 tar 压缩包中的符号链接/硬链接条目。
// tar 格式支持 TypeSymlink 和 TypeLink 类型，需显式拒绝以防止文件系统级攻击。
// 参数：
//   - header: tar 头信息
//
// 返回：若为 symlink/link 则返回错误，否则返回 nil
func rejectTarSymlinkEntry(header *tar.Header) error {
	if header.Typeflag == tar.TypeSymlink || header.Typeflag == tar.TypeLink {
		return util.CliTagError(util.GetMessage(util.MSG_COMPRESSING_FILE_PATH_INVALID_ERROR))
	}
	return nil
}
