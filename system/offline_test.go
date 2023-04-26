// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDoDownload(t *testing.T) {
	err := DoDownload()
	assert.Nil(t, err)
}

func TestGetDownloadParam(t *testing.T) {
	systemType, fileType, contentType := GetDownloadParam()
	if runtime.GOOS == "windows" {
		assert.Equal(t, "windows", systemType)
		assert.Equal(t, "zip", fileType)
		assert.Equal(t, "application/zip", contentType)
	} else if runtime.GOOS == "darwin" {
		assert.Equal(t, "mac", systemType)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	} else {
		assert.Equal(t, "linux", systemType)
		assert.Equal(t, "tar.gz", fileType)
		assert.Equal(t, "application/gzip", contentType)
	}
}

func TestCheckOfflinePackageShaValue(t *testing.T) {
	err := checkOfflinePackageShaValue([]byte("test"), "test")
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_GET_SHA_VALUE_ERROR, "Get \"https://test\": http: no Host in request URL")))
	}
	_, fileType, contentType := GetDownloadParam()
	downloadUrl := OriginRepoUrl + "latest/" + meta.OfflineMetaRepo + util.Separator + fileType
	checkUrl := downloadUrl + ".sha256"
	err = checkOfflinePackageShaValue([]byte("test"), checkUrl)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_CHECK_INTEGRITY_VALUE_ERROR)))
	body, err := SendRequestToRemoteRepo(downloadUrl, contentType)
	if err != nil {
		return
	}
	err = checkOfflinePackageShaValue(body, checkUrl)
	assert.Nil(t, err)
}

func TestSendRequestToRemoteRepo(t *testing.T) {
	repo, err := SendRequestToRemoteRepo("test", "application/gzip")
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.OpenApiError, "Get \"https://test\": http: no Host in request URL"))
	}
	assert.Nil(t, repo)
}

func TestUnGzip(t *testing.T) {
	offlineModeForTest()
	tempPath, err := getZipOrTarGzForMetadataTest("tar.gz")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	srcFile, err := os.Open(tempPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer func() {
		if err := srcFile.Close(); err != nil {
			return
		}
		RemoveTempCompressedPackage(tempPath)
	}()

	gr, err := gzip.NewReader(srcFile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer func() {
		if err := gr.Close(); err != nil {
			return
		}
	}()
	mtZip := metadataZip{dstPath: meta.RootPath}
	mtZip.setGReader(gr)
	err = mtZip.unGzip()
	assert.Nil(t, err)
	_, err = os.Stat(meta.GetServicesMetaPath(true))
	assert.Nil(t, err)
	onlineModeForTest()
}

func getZipOrTarGzForMetadataTest(fileType string) (string, error) {
	fileName := meta.OfflineMetaRepo + util.Separator + fileType
	downloadUrl := OriginRepoUrl + model.LatestVersion + fileName
	var contentType string
	if fileType == "zip" {
		contentType = "application/zip"
	} else if fileType == "tar.gz" {
		contentType = "application/gzip"
	}
	body, err := SendRequestToRemoteRepo(downloadUrl, contentType)
	if err != nil {
		return util.NullString, err
	}
	return WritePackageToTempPath(body, fileName, false)
}

func TestDecompressFile(t *testing.T) {
	for _, fileType := range []string{"zip", "tar.gz"} {
		tempPath, err := getZipOrTarGzForMetadataTest(fileType)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = unZipMetadataPkg(fileType, tempPath)
		assert.Nil(t, err)
		err = unZipMetadataPkg("test", tempPath)
		util.EqualError(t, err, util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_EXTENSION_ERROR))
		RemoveTempCompressedPackage(tempPath)
	}
}

func TestUnZip(t *testing.T) {
	offlineModeForTest()
	tempPath, err := getZipOrTarGzForMetadataTest("zip")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	reader, err := zip.OpenReader(tempPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer func() {
		if err = reader.Close(); err != nil {
			return
		}
		RemoveTempCompressedPackage(tempPath)
	}()

	mtZip := metadataZip{dstPath: meta.RootPath}
	mtZip.setZReader(reader)
	err = mtZip.unZip()
	assert.Nil(t, err)
	_, err = os.Stat(meta.GetServicesMetaPath(true))
	assert.Nil(t, err)
	onlineModeForTest()
}

func TestCopyGzipFile(t *testing.T) {
	dstPath := filepath.Join(meta.RootPath, "TestWriteFileToLocal.txt")
	srcPath := filepath.Join(meta.RootPath, "TestWriteFileToLocal.json")
	content := []byte("test")
	err := os.WriteFile(srcPath, content, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	srcFile, err := os.Open(srcPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer func() {
		err = srcFile.Close()
		assert.Nil(t, err)
		if err != nil {
			return
		}
		util.RemovePath(dstPath, srcPath)
	}()
	err = copyGzipFile(srcFile, dstPath, int64(len(content)), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	dstFileInfo, err := os.Stat(dstPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, int64(len(content)), dstFileInfo.Size())
}

func TestCalShaValue(t *testing.T) {
	result, err := CalShaValue([]byte("1234"))
	assert.Nil(t, err)
	assert.Len(t, result, 64)
}

func TestSpinnerDuringBusy(t *testing.T) {
	wg := &sync.WaitGroup{}
	wg.Add(1)
	sig := make(chan struct{})
	defer close(sig)
	go spinnerDuringBusy(sig, wg, util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_DECOMPRESS_TIP))
	time.Sleep(3 * time.Second)
	sig <- struct{}{}
	wg.Wait()
	assert.True(t, true)
}

func TestMakeTempPath(t *testing.T) {
	tempPath := makeTempPath()
	assert.NotNil(t, tempPath)
	removeTempPath(tempPath)
}

func TestGetOriginFileAndCheckSha(t *testing.T) {
	operationsUrl := fmt.Sprintf("%slatest/%s/template/%s/%s", OriginRepoUrl, meta.OfflineMetaRepo, util.EscapeQueryParam(strings.ToLower(model.IamServer)), meta.ApiListOriginCnFile)
	operations, err := GetOriginFileAndCheckSha(operationsUrl)
	assert.Nil(t, err)
	assert.True(t, len(operations) > 0)
	operationsUrl = fmt.Sprintf("%slatest/%s/template/%s/%s", OriginRepoUrl, meta.OfflineMetaRepo, util.EscapeQueryParam(strings.ToLower(model.IamServer)), "apis_v00_origin_cn.json")
	operations, err = GetOriginFileAndCheckSha(operationsUrl)
	assert.NotNil(t, err)
	assert.Nil(t, operations)
}

func TestCheckOriginFileShaValue(t *testing.T) {
	err := checkOriginFileShaValue([]byte("123"), "test")
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_ORIGIN_META_FILE_GET_SHA_VALUE_ERROR, "Get \"https://test\": http: no Host in request URL")))
	}
	endpointsUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", OriginRepoUrl, util.EscapeQueryParam(model.IamServer), meta.EndpointsOriginCnFile)
	err = checkOriginFileShaValue([]byte("123"), endpointsUrl+model.ShaSuffix)
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessage(util.MSG_ORIGIN_META_FILE_CHECK_INTEGRITY_VALUE_ERROR)))
	}
	request, err := http.NewRequest(util.GetMethod, endpointsUrl, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	request.Header.Add(util.XLanguage, util.RequestHeaderCn)
	responseBodyBytes, err := SendRequestAndParseForMetaData(request)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = checkOriginFileShaValue(responseBodyBytes, endpointsUrl+model.ShaSuffix)
	assert.Nil(t, err)
}

func onlineModeForTest() {
	meta.SetMetadataPath(util.FalseStr)
}

func offlineModeForTest() {
	meta.SetMetadataPath(util.TrueStr)
}

func TestGetOriginOfflineFile(t *testing.T) {
	offlineModeForTest()
	util.RemovePath(meta.GetMetadataPath())
	servicesMetaPath := meta.GetServicesMetaPath(true)
	offlineFile, err := GetOriginOfflineFile(servicesMetaPath, true)
	assert.NotNil(t, err)
	assert.Nil(t, offlineFile)
	offlineFile, err = GetOriginOfflineFile(servicesMetaPath, false)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, offlineFile)
	offlineFile, err = GetOriginOfflineFile(servicesMetaPath, true)
	assert.Nil(t, err)
	assert.NotNil(t, offlineFile)
	onlineModeForTest()
}

func TestHandleOsStatErrForGetOfflineFile(t *testing.T) {
	_, err := handleStatOfflineFileErr("test", true, os.ErrPermission)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, "test", util.GetMessage(util.MSG_FILE_PERMISSION_ERROR))))
	_, err = handleStatOfflineFileErr("test", false, os.ErrNotExist)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, "test", util.GetMessageWithOneParam(util.MSG_OFFLINE_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName))))
	_, err = handleStatOfflineFileErr("test", true, errors.New("test error"))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, "test", "test error")))
	_, err = handleStatOfflineFileErr("test", false, errors.New("test error"))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, "test", "test error")))
}

func TestCheckZipSizeAndPath(t *testing.T) {
	mtZip := metadataZip{dstPath: meta.RootPath, totalSize: tooBigTotalSize}
	testZipPath := filepath.Join(mtZip.dstPath, "test")
	err := mtZip.checkZipSizeAndPath(uint64(tooBigSingleSize), testZipPath)
	assert.Nil(t, err)
	err = mtZip.checkZipSizeAndPath(uint64(tooBigTotalSize), testZipPath)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_METADATA_COMPRESSED_PKG_TOO_BIG_ERROR, util.CliShortName)))
	err = mtZip.checkZipSizeAndPath(uint64(tooBigSingleSize), "test")
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessage(util.MSG_COMPRESSING_FILE_PATH_INVALID_ERROR)))
	mtZip.totalSize = tooBigTotalSize + tooBigSingleSize
	err = mtZip.checkZipSizeAndPath(uint64(tooBigSingleSize), testZipPath)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_METADATA_COMPRESSED_PKG_TOO_BIG_ERROR, util.CliShortName)))
}

func TestCheckGzipSizeAndPath(t *testing.T) {
	mtZip := metadataZip{dstPath: meta.RootPath, totalSize: tooBigTotalSize}
	testZipPath := filepath.Join(mtZip.dstPath, "test")
	err := mtZip.checkGzipSizeAndPath(tooBigSingleSize, testZipPath)
	assert.Nil(t, err)
	err = mtZip.checkGzipSizeAndPath(tooBigTotalSize, testZipPath)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_METADATA_COMPRESSED_PKG_TOO_BIG_ERROR, util.CliShortName)))
	err = mtZip.checkGzipSizeAndPath(tooBigSingleSize, "test")
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessage(util.MSG_COMPRESSING_FILE_PATH_INVALID_ERROR)))
	mtZip.totalSize = tooBigTotalSize + tooBigSingleSize
	err = mtZip.checkGzipSizeAndPath(tooBigSingleSize, testZipPath)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_METADATA_COMPRESSED_PKG_TOO_BIG_ERROR, util.CliShortName)))
}

func TestSendRequestAndParseForMetaData(t *testing.T) {
	request, err := http.NewRequest("GET", "testUrl", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)

	request, err = http.NewRequest("GET", OriginRepoUrl, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	_, err = SendRequestAndParseForMetaData(request)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "API response body")

	servicesUrl := fmt.Sprintf("%slatest/%s/%s", OriginRepoUrl, meta.OfflineMetaRepo, meta.ServiceListOriginCnFile)
	request, err = http.NewRequest("GET", servicesUrl, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	_, err = SendRequestAndParseForMetaData(request)
	assert.Nil(t, err)

	request, err = http.NewRequest("GET", strings.ReplaceAll(servicesUrl, model.TagHttps, "test"), bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	_, err = SendRequestAndParseForMetaData(request)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, "test")))
}
