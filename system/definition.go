// Package system
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package system

import (
	"hwcloudcli/common"
	"hwcloudcli/config"
	"io"
)

const (
	randomCliPathLen = 12             // 下载cli的临时目录的名称长度
	tooBigSingleSize = int64(5 << 20) // 解压离线数据包时，支持单个文件不超过5MB
	tooBigTotalSize  = int64(1 << 30) // 解压离线数据包时，支持累计文件大小不超过1GB
	tooManyFiles     = int(1 << 10)   // 解压离线数据包时，支持文件总数不超过1024个
)

var (
	codelabsDomain              string
	codelabsTemplateDetailUrl   string // 单个模板网页链接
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

	templateOperations = map[string]func(paramMap common.InputParams) error{
		config.ListOperation:     templateList,
		config.DownloadOperation: templateDownload,
	}

	logOperationHelpMap = map[string]func(io.Writer){
		config.SetOperation:  logSetHelp,
		config.ShowOperation: logShowHelp,
	}
)

var (
	apiNeedClearFileList = []string{common.ApiListFile, common.ApiListCnFile, common.ApiListEnFile, common.EndpointFile,
		common.EndpointsCnFile, common.EndpointsEnFile}
	serviceNeedClearFileList = []string{common.ServiceListFile, common.ServiceListCnFile, common.ServiceListEnFile}
)
