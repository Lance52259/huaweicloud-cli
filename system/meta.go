// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

// 系统meta命令
func OperatorMeta(ctx *model.Context) {
	if ctx == nil || ctx.Command == nil {
		return
	}
	// 保留原有的meta --clear命令
	if ctx.Command.Operation == util.NullString {
		if len(ctx.InputParams) == 0 || ctx.Command.IsHelp || !isMetaCmdValid(ctx.InputParams) {
			metaCmdHelp(ctx.Write)
			return
		}
		ClearMeta()
		return
	}
	if !checkMultiCmdInput(ctx.Command, config.MetaCmd) {
		metaCmdHelp(ctx.Write)
		return
	}
	ctx.Command.Operation = strings.ToLower(ctx.Command.Operation)
	if ctx.Command.IsHelp {
		metaOperationHelp(ctx.Command.Operation, ctx.Write)
		return
	}
	util.SetCliLoggerFormat(ctx.Command.Service, ctx.Command.Operation)
	if err := getParamMapAndCheck(ctx); err != nil {
		util.Errorln(err)
		util.Infoln(fmt.Sprintf("\n%s", util.GetMessageWithThreeParam(util.MSG_SYSTEM_HELP_TIP, util.CliShortName, ctx.Command.Service, ctx.Command.Operation)))
		return
	}
	if ctx.Command.Operation == config.ClearOperation {
		ClearMeta()
		return
	}
	// 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
	if err := model.CheckTimeoutParams(ctx); err != nil {
		util.Errorln(err)
		return
	}
	// 从obs下载离线元数据包

	if !isNeedDownload() {
		return
	}
	if err := DoDownload(); err != nil {
		util.Errorln(err)
		return
	}
	util.Infoln(util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_DOWNLOAD_SUCCESS))
}

func isMetaCmdValid(metaCommand meta.InputParams) bool {
	for paramKey := range metaCommand {
		if !strings.EqualFold(paramKey, model.Clear) {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey)))
			return false
		}
	}
	return true
}

// 若离线元数据包已存在,交互式判断是否需要重新下载
func isNeedDownload() bool {
	if meta.IsAnyFileExistInDir(meta.RootPath, meta.OfflineMetaRepo) {
		return askIfDownloadOfflinePackage()
	}
	return true
}

// 根据需要,询问用户是否重新下载离线元数据包
func askIfDownloadOfflinePackage() bool {
	if util.IsMutual {
		util.IsMutual = false
		return true
	}
	util.InteractWithOutLineWrap(util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_INTERACTIVE_TIP))
	inputStr, err := util.ReadUserConfirm()
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_DOWNLOAD_ERROR, err.Error())))
		return false
	}
	if inputStr {
		return true
	}
	util.Infoln(util.GetMessage(util.MSG_FILE_DOWNLOAD_CANCELED_TIP))
	return false
}

// 删除服务列表及模板元数据目录下的所有缓存数据
func ClearMeta() {
	cleanTemplateResult := removeTemplate()
	cleanSystemCacheResult := removeSystemCache()
	if cleanTemplateResult && cleanSystemCacheResult {
		util.Infoln(util.GetMessage(util.MSG_CACHE_CLEAR_SUCCESS))
	} else {
		util.Infoln(util.GetMessage(util.MSG_CACHE_CLEAR_FINISH_TIP))
	}
}

// 删除模板元数据目录下的所有缓存数据
func removeTemplate() bool {
	cleanResult := true
	templateMetaPath := meta.GetTemplateMetaPath()
	templatePath, err := ioutil.ReadDir(templateMetaPath)
	if err != nil {
		return checkIfRemoveFileSuccessfully(err, meta.GetTemplateMetaPath())
	}
	var tempFilePath string
	for _, serviceDir := range templatePath {
		tempFilePath = filepath.Join(templateMetaPath, serviceDir.Name())
		servicePath, err := ioutil.ReadDir(tempFilePath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			} else if os.IsPermission(err) {
				util.Errorln(util.GetMessageWithTwoParam(util.MSG_CACHE_FILE_CLEAR_ERROR, tempFilePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)))
			} else {
				util.Errorln(util.GetMessageWithTwoParam(util.MSG_CACHE_FILE_CLEAR_ERROR, tempFilePath, err.Error()))
			}
			cleanResult = false
			continue
		}
		apiPath := meta.GetServicePath(serviceDir.Name())
		if !removeServiceTemplate(servicePath, apiPath) && cleanResult {
			cleanResult = false
		}
	}
	removeDirIfEmpty(templateMetaPath)
	return cleanResult
}

// 删除服务列表缓存数据\.${CliShortName}\metaRepo\service[_xx].json
func removeSystemCache() bool {
	metadataPath := meta.GetMetadataPath()
	metaPath, err := ioutil.ReadDir(metadataPath)
	if err != nil {
		return checkIfRemoveFileSuccessfully(err, meta.GetMetadataPath())
	}
	for _, subMeta := range metaPath {
		if !subMeta.IsDir() && util.IsElemInSlice(subMeta.Name(), serviceNeedClearFileList) {
			util.RemovePath(filepath.Join(metadataPath, subMeta.Name()))
		}
	}
	removeDirIfEmpty(metadataPath)
	return true
}

func checkIfRemoveFileSuccessfully(err error, regionFilePath string) bool {
	if os.IsNotExist(err) {
		return true
	} else if os.IsPermission(err) {
		util.Errorln(util.GetMessageWithTwoParam(util.MSG_CACHE_FILE_CLEAR_ERROR, regionFilePath, util.GetMessage(util.MSG_FILE_PERMISSION_ERROR)))
	} else {
		util.Errorln(util.GetMessageWithTwoParam(util.MSG_CACHE_FILE_CLEAR_ERROR, regionFilePath, err.Error()))
	}
	return false
}

// 删除服务列表缓存数据\.${CliShortName}\metaRepo\template\xxx\目录下的 xxx_xx_regionxx_xx.yaml; apis[_xx].json; endpoints_xx.json; region_list文件夹下的文件
func removeServiceTemplate(servicePath []os.FileInfo, apiPath string) bool {
	cleanResult := true
	for _, apiFile := range servicePath {
		if !apiFile.IsDir() {
			if isNeedRemoveServiceFile(apiFile.Name()) {
				util.RemovePath(filepath.Join(apiPath, apiFile.Name()))
			}
		} else if apiFile.Name() == meta.RegionListDir {
			if !removeRegionList(apiPath) && cleanResult {
				cleanResult = false
			}
		}
	}
	removeDirIfEmpty(apiPath)
	return cleanResult
}

// 移除服务目录下的\.${CliShortName}\metaRepo\template\xxx\region_list\目录下的xxx_xx_regionlist[_xx].json
func removeRegionList(apiPath string) bool {
	regionFilePath := filepath.Join(apiPath, meta.RegionListDir)
	regionListPath, err := ioutil.ReadDir(regionFilePath)
	if err != nil {
		return checkIfRemoveFileSuccessfully(err, regionFilePath)
	}
	for _, regionFile := range regionListPath {
		if !regionFile.IsDir() && strings.Contains(regionFile.Name(), meta.RegionListFile) {
			util.RemovePath(filepath.Join(regionFilePath, regionFile.Name()))
		}
	}
	removeDirIfEmpty(regionFilePath)
	return true
}

// 若当前目录为空，则删除目录
func removeDirIfEmpty(path string) {
	apiListPath, err := ioutil.ReadDir(path)
	if err == nil && len(apiListPath) == 0 {
		util.RemovePath(path)
	}
}

// 缓存文件的各服务目录下，判断当前文件是否需要删除：不origin原始文件删除
func isNeedRemoveServiceFile(fileName string) bool {
	return !strings.Contains(fileName, "_origin_") && strings.HasSuffix(fileName, meta.YamlSuffix) ||
		util.IsElemInSlice(fileName, apiNeedClearFileList)
}
