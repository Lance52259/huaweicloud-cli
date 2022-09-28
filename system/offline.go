// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// 下载离线元数据包:校验sha256文件,解压到“.${cliShortName}/metaOrigin/”目录下
func DoDownload() error {
	metaOriginPath := filepath.Join(meta.RootPath, meta.OfflineMetaRepo)
	util.CLIDebug("DepositoryUrl is " + model.OriginRepoUrl)
	_, fileType, contentType := GetDownloadParam()
	fileName := meta.OfflineMetaRepo + util.Separator + fileType
	url := model.OriginRepoUrl + model.LatestVersion + fileName
	util.CLIDebug("Downloading offline metadata package…")
	body, err := SendUpdateRequest(url, contentType, downloadOfflinePackage)
	if err != nil {
		return err
	}
	if err = checkOfflinePackageShaValue(body, url+".sha256"); err != nil {
		return err
	}
	tempPath, err := WritePackageToTempPath(body, fileName, false)
	if err != nil {
		return err
	}
	// 解压前,备份原文件
	metaOriginPathBak := filepath.Join(meta.RootPath, "metaOrigin_bak")
	util.RenamePath(metaOriginPath, metaOriginPathBak)
	util.CLIDebug("Decompressing offline metadata package…")
	wg := &sync.WaitGroup{}
	wg.Add(1)
	// 用来通知协程结束
	sig := make(chan struct{})
	defer close(sig)
	go spinnerDuringBusy(sig, wg, util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_DECOMPRESS_TIP))
	err = decompressMetadataPkg(fileType, tempPath)
	// 向通道发送数据，通知spinner停止，并删除等待打印痕迹
	sig <- struct{}{}
	wg.Wait()
	if err != nil {
		// 解压失败,恢复原备份
		util.RemovePath(metaOriginPath)
		util.RenamePath(metaOriginPathBak, metaOriginPath)
		RemoveTempCompressedPackage(tempPath)
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_DOWNLOAD_ERROR, err.Error()))
	}
	// 原metaOrigin目录下有文件时，提示移除原备份；否则不提示
	if meta.IsAnyFileExistInDir(meta.RootPath, "metaOrigin_bak") {
		util.CLIDebug("Removing original metadata package…")
	}
	util.RemovePath(metaOriginPathBak)
	RemoveTempCompressedPackage(tempPath)
	util.CLIDebug("Succeeded to download offline metadata package.")
	util.CliLogInfo(util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_DOWNLOAD_SUCCESS))
	return nil
}

func GetDownloadParam() (systemType, fileType, contentType string) {
	if util.IsWindows() {
		systemType = "windows"
		fileType = "zip"
		contentType = "application/zip"
		return
	}
	systemType = "linux"
	if util.IsMacOS() {
		systemType = "mac"
	}
	fileType = "tar.gz"
	contentType = "application/gzip"
	return
}

func SendUpdateRequest(url string, contentType string, action remoteRepoAction) ([]byte, error) {
	messageStr, ok := updateErrorPrefix[action]
	if !ok {
		messageStr = util.MSG_UPDATE_FAILED_ERROR
	}
	request, err := http.NewRequest(util.GetMethod, url, nil)
	if err != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(messageStr, err.Error()))
	}

	request.URL.Scheme = model.TagHttps
	request.Header.Add(util.HeaderContentType, contentType)
	response, err := model.SendRequest(request, -1)
	if err != nil {
		return nil, util.OpenApiTagError(err)
	}
	body, err := util.GetResponseBody(response, true)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(messageStr, err.Error()))
	}
	return body, nil
}

// 元数据包下载前校验
func checkOfflinePackageShaValue(body []byte, url string) error {
	util.CLIDebug("Checking offline metadata package integrity…")
	shaValue, err := GetShaValue(url, model.TagApplicationJson, checkOfflinePackageSha)
	if err != nil {
		return err
	}
	calValue, err := CalShaValue(body)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_GET_SHA_VALUE_ERROR, err.Error()))
	}
	if calValue != shaValue {
		return util.CliTagError(util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_CHECK_SHA256_VALUE_ERROR))
	}
	return nil
}

func decompressMetadataPkg(fileType, tempPath string) error {
	mtZip := &metadataZip{dstPath: meta.RootPath}
	if fileType == "zip" {
		return decompressZip(mtZip, tempPath)
	} else if fileType == "tar.gz" {
		return decompressTarGz(mtZip, tempPath)
	}
	return fmt.Errorf(util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_EXTENSION_ERROR))
}

func (z *metadataZip) setGReader(gr *gzip.Reader) {
	z.readers.gReader = gr
}

// 保存tar.gz格式的源文件数据
func (z *metadataZip) unGzip() error {
	tr := tar.NewReader(z.readers.gReader)
	var tgPath string
	var rh *tar.Header
	var err error
	// 将目标路径标准化
	z.dstPath = filepath.Clean(z.dstPath)
	for {
		rh, err = tr.Next()
		if err != nil {
			if err == io.EOF {
				break
			} else {
				return err
			}
		}
		tgPath = filepath.Join(z.dstPath, rh.Name)
		if err = z.checkGzipSizeAndPath(rh.Size, tgPath); err != nil {
			return err
		}
		if rh.FileInfo().IsDir() {
			err = util.MakeDirIfNotExist(tgPath)
		} else {
			// 保存在本地
			z.totalSize += rh.Size
			err = copyGzipFile(tr, tgPath, rh.Size, 0600)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (z *metadataZip) setZReader(zr *zip.ReadCloser) {
	z.readers.zReader = zr
}

// 保存zip格式的源文件数据
func (z *metadataZip) unZip() error {
	var tgPath string
	var writtenSize int64
	var err error
	// 将目标路径标准化
	z.dstPath = filepath.Clean(z.dstPath)
	for _, rf := range z.readers.zReader.File {
		tgPath = filepath.Join(z.dstPath, rf.Name)
		if err = z.checkZipSizeAndPath(rf.UncompressedSize64, tgPath); err != nil {
			return err
		}
		if rf.FileInfo().IsDir() {
			err = util.MakeDirIfNotExist(tgPath)
		} else {
			// 保存在本地
			writtenSize, err = copyZipFile(rf, tgPath, 0600)
		}
		if err != nil {
			return err
		}
		z.totalSize += writtenSize
	}
	return nil
}

func (z *metadataZip) checkZipSizeAndPath(currentSize uint64, tgPath string) error {
	// 检查单个文件大小
	if currentSize > uint64(tooBigSingleSize) {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_METADATA_COMPRESSED_PKG_TOO_BIG_ERROR, util.CliShortName))
	}
	return z.checkMetadataSizeAndPath(tgPath)
}

func (z *metadataZip) checkGzipSizeAndPath(currentSize int64, tgPath string) error {
	// 检查单个文件大小
	if currentSize > tooBigSingleSize {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_METADATA_COMPRESSED_PKG_TOO_BIG_ERROR, util.CliShortName))
	}
	return z.checkMetadataSizeAndPath(tgPath)
}

func (z *metadataZip) checkMetadataSizeAndPath(tgPath string) error {
	// 检查累计文件大小
	if z.totalSize > tooBigTotalSize {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_METADATA_COMPRESSED_PKG_TOO_BIG_ERROR, util.CliShortName))
	}
	// 检查输出到目标路径
	if !strings.HasPrefix(tgPath, z.dstPath) {
		return util.CliTagError(util.GetMessage(util.MSG_COMPRESSING_FILE_PATH_INVALID_ERROR))
	}
	return nil
}

// 将源zip文件中的数据写入目标目录的对应文件中
func copyZipFile(rsFile *zip.File, tgPath string, perm os.FileMode) (int64, error) {
	uncompressedSize64 := int64(rsFile.UncompressedSize64)
	rsReader, err := rsFile.Open()
	if err != nil {
		return uncompressedSize64, err
	}
	defer rsReader.Close()
	return copyFile(rsReader, tgPath, uncompressedSize64, perm)
}

// 将源tar.gz文件中的数据写入目标目录的对应文件中
func copyGzipFile(rsReader io.Reader, tgPath string, copySize int64, perm os.FileMode) error {
	_, err := copyFile(rsReader, tgPath, copySize, perm)
	return err
}

// 将源文件中的数据写入目标目录的对应文件中
func copyFile(rsReader io.Reader, tgPath string, copySize int64, perm os.FileMode) (int64, error) {
	targetFile, err := os.OpenFile(tgPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return copySize, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_FILE_WRITE_TO_LOCAL_ERROR, tgPath, util.HandleOsOpenForWriteError(err).Error()))
	}
	defer targetFile.Close()
	// 从压缩流中把内容复制到目的文件中，io.CopyN 拷贝已知大小，防止数据被篡改
	return io.CopyN(targetFile, rsReader, copySize)
}

// 获取对应的sha256文件用于校验包完整性
func GetShaValue(url, contentType string, action remoteRepoAction) (string, error) {
	body, err := SendUpdateRequest(url, contentType, action)
	if err != nil {
		return util.NullString, err
	}

	return strings.Split(string(body), util.OneSpaceStr)[0], nil
}

func CalShaValue(body []byte) (string, error) {
	h := sha256.New()
	_, err := h.Write(body)
	if err != nil {
		return util.NullString, util.CliTagError(err)
	}
	calValue := hex.EncodeToString(h.Sum(nil))

	return calValue, nil
}

// 解压时输出动画,提醒用户持续响应中
func spinnerDuringBusy(done chan struct{}, wg *sync.WaitGroup, massage string) {
	util.WarnWithOutLineWrap(massage)
	defer wg.Done()
	ticker := time.NewTicker(1 * time.Second)
	for i := 1; ; i++ {
		select {
		case <-done:
			util.WarnPrintf("\r%s   \n", massage)
			return
		case <-ticker.C:
			if i%4 == 0 {
				util.WarnPrintf("\b\b\b%3c\b\b\b", ' ')
			} else {
				util.WarnPrintf("%c", '.')
			}
		}
	}
}

// 升级/下载元数据包时，创建临时目录保存response的body
func makeTempPath() string {
	randomString, err := util.GenerateRandomData(12)
	if err != nil {
		randomString = util.CliShortName
	}
	tempDir := filepath.Join(os.TempDir(), randomString)
	if err = util.MakeDirIfNotExist(tempDir); err != nil {
		tempDir = os.TempDir()
	}
	return tempDir
}

// 下载压缩包至临时目录
func WritePackageToTempPath(body []byte, fileName string, updateFlag bool) (string, error) {
	tempDir := makeTempPath()
	tempPath := filepath.Join(tempDir, fileName)
	err := ioutil.WriteFile(tempPath, body, 0600)
	return handleIoUtilWriteFileForTempPath(err, tempPath, tempDir, updateFlag)
}

func handleIoUtilWriteFileForTempPath(err error, tempPath string, tempDir string, updateFlag bool) (string, error) {
	if err != nil {
		removeTempPath(tempDir)
		if os.IsPermission(err) {
			if updateFlag {
				return util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_PERMISSION_ERROR, tempDir))
			}
			return util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_WRITE_PERMISSION_ERROR, tempDir))
		}
		if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
			if updateFlag {
				return util.NullString, util.UseTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_NO_SPACE_ERROR, tempDir))
			}
			return util.NullString, util.UseTagError(util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_WRITE_NO_SPACE_ERROR, tempDir))
		}
		if updateFlag {
			return util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_UPDATE_FAILED_WRITE_ERROR, err.Error()))
		}
		return util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_WRITE_ERROR, err.Error()))
	}
	return tempPath, nil
}

// 删除压缩包及其临时目录
func RemoveTempCompressedPackage(zipTempPath string) {
	util.RemovePath(zipTempPath)
	removeTempPath(filepath.Dir(zipTempPath))
}

// 根据实际情况判断是否删除该临时目录
func removeTempPath(tempPath string) {
	if tempPath != os.TempDir() {
		util.RemovePath(tempPath)
	}
}

// 从OBS获取离线元数据并校验其完整性
func GetOriginFileAndCheckSha(requestUrl string, cacheType meta.CacheType) ([]byte, error) {
	request, err := http.NewRequest(util.GetMethod, requestUrl, bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(responseBodyErrorPrefix[cacheType], err.Error()))
	}
	request.URL.Scheme = model.TagHttps
	request.Header.Add(util.HeaderContentType, model.TagApplicationJson)
	responseBodyBytes, err := SendRequestAndParseForMetaData(request, cacheType)
	if err != nil {
		return nil, util.UseTagError(err)
	}
	if err := checkOriginFileShaValue(responseBodyBytes, requestUrl+model.ShaSuffix, cacheType); err != nil {
		return nil, err
	}
	return responseBodyBytes, nil
}

func isAllowReqHost(reqHost string) bool {
	if util.IsG42Environment() {
		return strings.HasSuffix(reqHost, "g42cloud.com")
	}
	if util.IsECloudEnvironment() {
		return strings.HasSuffix(reqHost, "ecloud.cn")
	}
	return strings.HasSuffix(reqHost, "huaweicloud.com") || strings.HasSuffix(reqHost, "huawei.com")
}

func SendRequestAndParseForMetaData(request *http.Request, cacheType meta.CacheType) ([]byte, error) {
	if !isAllowReqHost(request.URL.Host) {
		return nil, util.CliTagError(util.GetMessageWithOneParam(responseBodyErrorPrefix[cacheType], util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, request.URL.Host)))
	}
	response, err := model.SendRequest(request, -1)
	if err != nil {
		return nil, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(responseBodyErrorPrefix[cacheType], err.Error())))
	}
	bodyByte, err := util.GetResponseBody(response, false)
	if err != nil {
		if len(request.Header[util.HeaderAuth]) == 0 && len(request.Header[config.XAuthToken]) == 0 {
			util.CLIDebug(fmt.Sprintf("API response status code is %v.", response.StatusCode))
		}
		return bodyByte, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(responseBodyErrorPrefix[cacheType], err.Error())))
	}
	return bodyByte, nil
}

// OBS离线元数据文件下载前校验
func checkOriginFileShaValue(body []byte, url string, cacheType meta.CacheType) error {
	util.CLIDebug("Checking origin metadata file integrity…")
	shaValue, err := GetShaValue(url, model.TagApplicationJson, checkOriginFileSha)
	if err != nil {
		return err
	}
	calValue, err := CalShaValue(body)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(responseBodyErrorPrefix[cacheType],
			util.GetMessageWithOneParam(util.MSG_ORIGIN_META_FILE_GET_SHA_VALUE_ERROR, err.Error())))
	}
	if calValue != shaValue {
		return util.CliTagError(util.GetMessageWithOneParam(responseBodyErrorPrefix[cacheType],
			util.GetMessage(util.MSG_ORIGIN_META_FILE_CHECK_SHA256_VALUE_ERROR)))
	}
	return nil
}

// 读取离线元数据origin文件
func GetOriginOfflineFile(filePath string, cacheType meta.CacheType, downloaded bool) ([]byte, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return handleOsStatErrForGetOfflineFile(filePath, cacheType, downloaded, err)
	}
	var result []byte
	if info.Size() > util.MaxMetadataFileSize {
		prefix, ok := responseBodyErrorPrefix[cacheType]
		if !ok {
			return result, util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_FILE_OVERSIZE_ERROR, filePath))
		}
		return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_FILE_OVERSIZE_ERROR, filePath)))
	}
	result, err = ioutil.ReadFile(filePath)
	if err == nil {
		return result, nil
	}
	prefix, ok := responseBodyErrorPrefix[cacheType]
	if os.IsPermission(err) {
		if !ok {
			return result, util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_FILE_PERMISSION_ERROR, filePath))
		}
		return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_FILE_PERMISSION_ERROR, filePath)))
	}
	if !ok {
		return result, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_READ_META_ORIGIN_FILE_ERROR, err.Error(), filePath))
	}
	return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithTwoParam(util.MSG_READ_META_ORIGIN_FILE_ERROR, err.Error(), filePath)))
}

func handleOsStatErrForGetOfflineFile(filePath string, cacheType meta.CacheType, downloaded bool, err error) ([]byte, error) {
	var result []byte
	prefix, ok := responseBodyErrorPrefix[cacheType]
	if os.IsPermission(err) {
		if !ok {
			return result, util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_DIR_PERMISSION_ERROR, filePath))
		}
		return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_DIR_PERMISSION_ERROR, filePath)))
	} else if os.IsNotExist(err) {
		if !ok {
			return result, util.UseTagError(util.GetMessageWithOneParam(util.MSG_META_ORIGIN_FILE_NOT_EXIST_ERROR, util.CliShortName))
		}
		if downloaded || meta.IsAnyFileExistInDir(meta.RootPath, meta.OfflineMetaRepo) {
			return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithOneParam(util.MSG_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName)))
		}
		util.Warnln(util.GetMessageWithOneParam(prefix, util.GetMessage(util.MSG_META_ORIGIN_FILE_NOT_EXIST_TIP)))
		if err := DoDownload(); err != nil {
			return result, err
		}
		return GetOriginOfflineFile(filePath, cacheType, true)
	}
	if !ok {
		return result, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_READ_META_ORIGIN_FILE_ERROR, err.Error(), filePath))
	}
	return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithTwoParam(util.MSG_READ_META_ORIGIN_FILE_ERROR, err.Error(), filePath)))
}
