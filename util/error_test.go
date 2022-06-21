// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package util

import (
    "errors"
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestAddOpenApiErrorTag(t *testing.T) {
    err := errors.New("new error")
    result := OpenApiTagError(err)
    assert.Equal(t, OpenApiError, result.(CliErrorType).errTag)
    assert.Equal(t, "new error", err.Error())

    err = CliErrorType{errTag: UseError, errMessage: "new error"}
    result = OpenApiTagError(err)
    assert.Equal(t, UseError, result.(CliErrorType).errTag)
    assert.Equal(t, "new error", err.Error())
}

func TestAddCliErrorTag(t *testing.T) {
    err := errors.New("new error")
    result := CliTagError(err)
    assert.Equal(t, CliError, result.(CliErrorType).errTag)
    assert.Equal(t, "new error", err.Error())

    err = CliErrorType{errTag: UseError, errMessage: "new error"}
    result = CliTagError(err)
    assert.Equal(t, UseError, result.(CliErrorType).errTag)
    assert.Equal(t, "new error", err.Error())
}

func TestAddUseErrorTag(t *testing.T) {
    err := errors.New("new error")
    result := UseTagError(err)
    assert.Equal(t, UseError, result.(CliErrorType).errTag)
    assert.Equal(t, "new error", err.Error())

    err = CliErrorType{errTag: CliError, errMessage: "new error"}
    result = UseTagError(err)
    assert.Equal(t, CliError, result.(CliErrorType).errTag)
    assert.Equal(t, "new error", err.Error())
}

func TestAddApiExplorerErrorTag(t *testing.T) {
    err := errors.New("new error")
    result := ApiExplorerTagError(err)
    assert.Equal(t, ApiExplorerError, result.(CliErrorType).errTag)
    assert.Equal(t, "new error", err.Error())

    err = CliErrorType{errTag: UseError, errMessage: "new error"}
    result = ApiExplorerTagError(err)
    assert.Equal(t, UseError, result.(CliErrorType).errTag)
    assert.Equal(t, "new error", err.Error())
}

func TestAddNetWorkErrorTag(t *testing.T) {
    err := errors.New("new error")
    result := NetWorkTagError(err)
    assert.Equal(t, NetWorkError, result.(CliErrorType).errTag)
    assert.Equal(t, "new error", err.Error())

    err = CliErrorType{errTag: UseError, errMessage: "new error"}
    result = NetWorkTagError(err)
    assert.Equal(t, UseError, result.(CliErrorType).errTag)
    assert.Equal(t, "new error", err.Error())
}

func TestAddErrorTag(t *testing.T) {
    err := errors.New("new error")
    result := AddErrorTag(err, CliError)
    assert.Equal(t, "[CLI_ERROR]new error", result.(CliErrorType).GetErrorMessage())

    result = AddErrorTag("new error", CliError)
    assert.Equal(t, "[CLI_ERROR]new error", result.(CliErrorType).GetErrorMessage())

    err = CliErrorType{errMessage: "new error"}
    result = AddErrorTag(err, CliError)
    assert.Equal(t, "[CLI_ERROR]new error", result.(CliErrorType).GetErrorMessage())

    err = CliErrorType{errTag: UseError, errMessage: "new error"}
    result = AddErrorTag(err, CliError)
    assert.Equal(t, "[USE_ERROR]new error", result.(CliErrorType).GetErrorMessage())
}

func TestResetErrorMessage(t *testing.T) {
    err := errors.New("old error")
    result := ResetErrorMessage(err, "new error")
    assert.Equal(t, "new error", result.Error())

    result = ResetErrorMessage("old error", "new error")
    assert.Equal(t, "new error", result.Error())

    err = CliErrorType{errTag: UseError, errMessage: "old error"}
    result = ResetErrorMessage(err, "new error")
    assert.Equal(t, "new error", result.Error())
    assert.Equal(t, UseError, result.(CliErrorType).errTag)
}

func TestCliErrorTypeError(t *testing.T) {
    err := errors.New("new error")
    assert.Equal(t, "new error", err.Error())

    err = CliErrorType{errMessage: "new error"}
    assert.Equal(t, "new error", err.Error())

    err = CliErrorType{errMessage: "new error", errTag: UseError}
    assert.Equal(t, "new error", err.Error())
}

func TestGetErrorMessage(t *testing.T) {
    err := CliErrorType{errMessage: "new error"}
    assert.Equal(t, "new error", err.GetErrorMessage())

    err = CliErrorType{errMessage: "new error", errTag: UseError}
    assert.Equal(t, "[USE_ERROR]new error", err.GetErrorMessage())
}
