// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package util

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	OpenApiError ErrTag = "[OPENAPI_ERROR]"
	CliError     ErrTag = "[CLI_ERROR]"
	UseError     ErrTag = "[USE_ERROR]"
	NetWorkError ErrTag = "[NETWORK_ERROR]"
	MetaError    ErrTag = "[META_ERROR]"
)

// OpenApiTagError 错误信息添加OpenApiError分类标识
func OpenApiTagError(err interface{}) error {
	return AddErrorTag(err, OpenApiError)
}

// CliTagError 错误信息添加CliError分类标识
func CliTagError(err interface{}) error {
	return AddErrorTag(err, CliError)
}

// UseTagError 错误信息添加UseError分类标识
func UseTagError(err interface{}) error {
	return AddErrorTag(err, UseError)
}

// NetWorkTagError 错误信息添加NetWorkError分类标识
func NetWorkTagError(err interface{}) error {
	return AddErrorTag(err, NetWorkError)
}

// MetaTagError 错误信息添加MetaError分类标识
func MetaTagError(err interface{}) error {
	return AddErrorTag(err, MetaError)
}

// AddErrorTag 错误信息添加分类标识
func AddErrorTag(err interface{}, tag ErrTag) error {
	if cliError, ok := err.(CliErrorType); ok {
		if cliError.errTag == NullString {
			cliError.errTag = tag
			return cliError
		}
		return cliError
	} else {
		return CliErrorType{errTag: tag, errMessage: fmt.Sprint(err)}
	}
}

// ResetErrorMessage 更新错误信息,保留tag标签
func ResetErrorMessage(err interface{}, errMessage string) error {
	if cliError, ok := err.(CliErrorType); ok {
		cliError.errMessage = errMessage
		return cliError
	} else {
		return CliErrorType{errMessage: errMessage}
	}
}

func (c CliErrorType) Error() string {
	return c.errMessage
}

func (c CliErrorType) GetErrorMessage() string {
	return fmt.Sprint(c.errTag, c.errMessage)
}

func EqualError(t *testing.T, err error, errString string, msgAndArgs ...interface{}) {
	if cliError, ok := err.(CliErrorType); ok {
		assert.EqualError(t, errors.New(cliError.GetErrorMessage()), errString, msgAndArgs)
	} else {
		assert.EqualError(t, err, errString, msgAndArgs)
	}
}
