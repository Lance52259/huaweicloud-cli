// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"io"
)

var (
	codelabsListCodeSamples     string
	codelabsTemplateDetailUrl   string
	codelabsDownloadTemplateUrl = config.DevStarDomain + "/DevStarServer/v2/templates/{template_id}/zip/download"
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

	templateOperations = map[string]func(paramMap meta.UserParams) error{
		config.ListOperation:     templateList,
		config.DownloadOperation: templateDownload,
	}
)

var (
	apiNeedClearFileList     = []string{meta.ApiListFile, meta.ApiListCnFile, meta.ApiListEnFile, meta.EndpointFile, meta.EndpointsCnFile, meta.EndpointsEnFile}
	serviceNeedClearFileList = []string{meta.ServiceListFile, meta.ServiceListCnFile, meta.ServiceListEnFile}
)
