// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package model

import "strconv"

type ParamNames [][]string

// Len 返回长度值
func (u ParamNames) Len() int {
	return len(u)
}

// Swap 重写交换方法
func (u ParamNames) Swap(i, j int) {
	u[i], u[j] = u[j], u[i]
}

// Less 重写排序方法
func (u ParamNames) Less(i, j int) bool {
	iList := u[i]
	jList := u[j]
	length := getMinValue(len(iList), len(jList))
	for k := 0; k < length; k++ {
		iValue, err := strconv.Atoi(iList[k])
		if err != nil || iValue < 0 {
			if iList[k] == jList[k] {
				continue
			} else {
				return iList[k] < jList[k]
			}
		}
		jValue, err := strconv.Atoi(jList[k])
		if err != nil || jValue < 0 {
			if iList[k] == jList[k] {
				continue
			} else {
				return iList[k] < jList[k]
			}
		}

		if iValue == jValue {
			continue
		} else {
			return iValue < jValue
		}
	}

	return len(iList) < len(jList)
}
