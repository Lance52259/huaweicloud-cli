package meta

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestIsSuccess(t *testing.T) {
    statusCode := 401
    assert.False(t, IsSuccess(statusCode))

    statusCode = 201
    assert.True(t, IsSuccess(statusCode))
}

func TestGetServiceName(t *testing.T) {
	serviceName := "ECS"
    result := getServiceName(serviceName)
    assert.Equal(t, result, serviceName)

    serviceName = "X X"
    result = getServiceName(serviceName)
    assert.Equal(t, result, "X%20X")
}