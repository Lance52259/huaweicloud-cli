// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
)

const (
	tooBigSingleSize = int64(5 << 20) // 5MB
	tooBigTotalSize  = int64(1 << 30) // 1GB
	tooManyFiles     = int(1 << 10)   // 1024个
)

type remoteRepoAction int

const (
	checkVersion remoteRepoAction = iota
	downloadTool
	checkUpdateSha
	downloadOfflinePackage
	checkOfflinePackageSha
	checkOriginFileSha
)

var (
	codelabsListCodeSamples     string // 查询模板列表
	codelabsTemplateDetailUrl   string // 单个模板页面链接
	devStarDomain               string
	OriginRepoUrl               string
	CliToolUrl                  string
	DepositoryUrl               string
	codelabsDownloadTemplateUrl = devStarDomain + "/DevStarServer/v2/templates/{template_id}/zip/download" // 下载模板
)

var (
	autoCompleteOperationHelpMap = map[string]func(io.Writer){
		config.On:  autoCompleteOnHelp,
		config.Off: autoCompleteOffHelp,
	}

	metaOperationHelpMap = map[string]func(io.Writer){
		config.ClearOperation:    metaClearHelp,
		config.DownloadOperation: metaDownloadHelp,
	}

	templateOperationHelpMap = map[string]func(io.Writer){
		config.ListOperation:     templateListHelp,
		config.DownloadOperation: templateDownloadHelp,
	}

	templateOperations = map[string]func(paramMap meta.InputParams) error{
		config.ListOperation:     templateList,
		config.DownloadOperation: templateDownload,
	}

	remoteRepoErrorPrefix = map[remoteRepoAction]string{
		checkVersion:           util.MSG_UPDATE_GET_NEW_VERSION_ERROR,
		downloadTool:           util.MSG_UPDATE_DOWNLOAD_HCLOUD_ERROR,
		checkUpdateSha:         util.MSG_UPDATE_GET_SHA_VALUE_ERROR,
		downloadOfflinePackage: util.MSG_OFFLINE_META_PACKAGE_DOWNLOAD_ERROR,
		checkOfflinePackageSha: util.MSG_OFFLINE_META_PACKAGE_GET_SHA_VALUE_ERROR,
		checkOriginFileSha:     util.MSG_ORIGIN_META_FILE_GET_SHA_VALUE_ERROR,
	}

	cacheErrorPrefix = map[meta.CacheType]string{
		meta.ServiceCacheType:   util.MSG_SERVICE_GET_FAILED_ERROR,
		meta.OperationCacheType: util.MSG_APIS_GET_FAILED_ERROR,
		meta.ParamCacheType:     util.MSG_API_DETAILS_GET_FAILED_ERROR,
		meta.EndpointCacheType:  util.MSG_ENDPOINT_GET_FAILED_ERROR,
		meta.VersionCacheType:   util.MSG_VERSION_LIST_GET_FAILED_ERROR,
	}
)

var (
	apiNeedClearFileList = []string{meta.ApiListFile, meta.ApiListCnFile, meta.ApiListEnFile, meta.EndpointFile,
		meta.EndpointsCnFile, meta.EndpointsEnFile}
	serviceNeedClearFileList = []string{meta.ServiceListFile, meta.ServiceListCnFile, meta.ServiceListEnFile}
)
