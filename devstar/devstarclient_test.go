// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package devstar

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "net/http"
    "testing"
)

func TestInitHttpClient(t *testing.T) {
    client := initHttpClient()
    assert.NotNil(t, client)
}

func TestSetHeader(t *testing.T) {
    request, err := http.NewRequest("POST", "url", new(bytes.Buffer))
    assert.Nil(t, err)
    if err == nil {
        setHeader(request)
        assert.NotNil(t, request)
    }
}
