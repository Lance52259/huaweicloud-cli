// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package util

import (
    "errors"
    "fmt"
    "github.com/stretchr/testify/assert"
    "testing"
)

type CliErrorType struct {
    errMessage string
    errTag     ErrTag
}

// 控制台日志打印标识
type ErrTag string

const (
    OpenApiError     ErrTag = "[OPENAPI_ERROR]"
    CliError         ErrTag = "[CLI_ERROR]"
    UseError         ErrTag = "[USE_ERROR]"
    ApiExplorerError ErrTag = "[APIE_ERROR]"
    NetWorkError     ErrTag = "[NETWORK_ERROR]"
)

// 错误信息添加OpenApiError分类标识
func OpenApiTagError(err interface{}) error {
    return AddErrorTag(err, OpenApiError)
}

// 错误信息添加CliError分类标识
func CliTagError(err interface{}) error {
    return AddErrorTag(err, CliError)
}

// 错误信息添加UseError分类标识
func UseTagError(err interface{}) error {
    return AddErrorTag(err, UseError)
}

// 错误信息添加ApiExplorerError分类标识
func ApiExplorerTagError(err interface{}) error {
    return AddErrorTag(err, ApiExplorerError)
}

// 错误信息添加NetWorkError分类标识
func NetWorkTagError(err interface{}) error {
    return AddErrorTag(err, NetWorkError)
}

// 错误信息添加分类标识
func AddErrorTag(err interface{}, tag ErrTag) error {
    cliError, ok := err.(CliErrorType)
    if ok {
        if cliError.errTag == NullString {
            cliError.errTag = tag
            return cliError
        }
        return cliError
    } else {
        return CliErrorType{errTag: tag, errMessage: fmt.Sprint(err)}
    }
}

// 更新错误信息,保留tag标签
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
