// Package common
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package common

import (
	"hwcloudcli/util"
	"strings"
)

func (ip InnerParam) GetParamName() string {
	return strings.Join(ip.Name, util.Separator)
}
