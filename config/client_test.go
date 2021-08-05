package config

import (
    "github.com/stretchr/testify/assert"
    "testing"
    "time"
)

func TestIsConnectError(t *testing.T) {
    statusCode := 401
    assert.False(t, isConnectError(statusCode))

    statusCode = 503
    assert.True(t, isConnectError(statusCode))
}

func TestBuildHttpClient(t *testing.T) {
    result, err := BuildHttpClient(3, 4)
    assert.Nil(t, err)
    assert.Equal(t, time.Duration(3), result.Timeout)
}
