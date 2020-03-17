package cli

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestGetServiceName(t *testing.T) {
	serviceName := "ECS"
    result := getServiceName(serviceName)
    assert.Equal(t, result, serviceName)

    serviceName = "X X"
    result = getServiceName(serviceName)
    assert.Equal(t, result, "X%20X")
}