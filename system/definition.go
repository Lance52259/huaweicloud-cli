// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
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
	codelabsDomain              string
	codelabsTemplateDetailUrl   string // 单个模板页面链接
	OriginRepoUrl               string
	CliToolUrl                  string
	DepositoryUrl               string
	codelabsListCodeSamples     = codelabsDomain + "/v1/code-samples?product_short=HCloud%20CLI,KooCLI" // 查询模板列表
	codelabsDownloadTemplateUrl = codelabsDomain + "/v1/templates/{template_id}/zip/download"           // 下载模板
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
)

var (
	apiNeedClearFileList = []string{meta.ApiListFile, meta.ApiListCnFile, meta.ApiListEnFile, meta.EndpointFile,
		meta.EndpointsCnFile, meta.EndpointsEnFile}
	serviceNeedClearFileList = []string{meta.ServiceListFile, meta.ServiceListCnFile, meta.ServiceListEnFile}
)
