package util

import (
    "github.com/stretchr/testify/assert"
    "net/http"
    "testing"
)

func TestGetCanonicalizeHeader(t *testing.T) {

    inputHeaders := make(map[string][]string)
    inputHeaders[HEADER_DATE] = []string{"Sat, 12 Oct 2015 08:12:38 GMT"}
    dstHeader := getCanonicalizeHeader(inputHeaders)
    assert.Equal(t, "\n\nSat, 12 Oct 2015 08:12:38 GMT", dstHeader)

    inputHeaders[HEADER_DATE_OBS] = []string{"Tue, 15 Oct 2015 07:20:09 GMT"}
    inputHeaders[HEADER_STS_TOKEN_OBS] = []string{"YwkaRTbdY8g7q"}
    inputHeaders[HEADER_HOST] = []string{"bucket.obs.cn-north-4.myhuaweicloud.com"}
    inputHeaders["x-obs-meta-name"] = []string{"name1", "name2"}
    // inputHeaders["x-obs-meta-name"] = []string{"name2"}

    dstHeader = getCanonicalizeHeader(inputHeaders)

    assert.Equal(t, "\n\n\nx-obs-date:Tue, 15 Oct 2015 07:20:09 GMT\nx-obs-meta-name:name1,name2\nx-obs-security-token:YwkaRTbdY8g7q", dstHeader)
}

func TestGetCanonicalizeResource(t *testing.T) {

    var url string
    url = "https://bucket.obs.cn-north-1.myhuaweicloud.com/object.txt"
    request, err := http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    dstUrl := getCanonicalizeResource(request.URL)
    assert.Equal(t, "/bucket/object.txt", dstUrl)

    url = "https://bucket.obs.cn-north-1.myhuaweicloud.com"
    request, err = http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    dstUrl = getCanonicalizeResource(request.URL)
    assert.Equal(t, "/bucket/", dstUrl)

    url = "https://obs.cn-north-1.myhuaweicloud.com"
    request, err = http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    dstUrl = getCanonicalizeResource(request.URL)
    assert.Equal(t, "/", dstUrl)

    url = "https://bucket.obs.cn-north-1.myhuaweicloud.com/object.txt?acl"
    request, err = http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    dstUrl = getCanonicalizeResource(request.URL)
    assert.Equal(t, "/bucket/object.txt?acl", dstUrl)

    url = "https://bucket.obs.cn-north-1.myhuaweicloud.com/object.txt?key1=value1&key2=value2"
    request, err = http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    dstUrl = getCanonicalizeResource(request.URL)
    assert.Equal(t, "/bucket/object.txt?key1=value1&key2=value2", dstUrl)

    url = "https://obs.ccc.com/object.txt"
    request, err = http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    dstUrl = getCanonicalizeResource(request.URL)
    assert.Equal(t, "/obs.ccc.com/object.txt", dstUrl)
}

func TestGetCredentialOBSAKSK(t *testing.T) {

    url := "https://cli-test2.obs.cn-north-1.myhuaweicloud.com/"
    request, err := http.NewRequest("GET", url, nil)
    assert.Nil(t, err)

    err = GetCredentialOBSAKSK(request, "accessKey", "secretKey", "")
    assert.Nil(t, err)

    err = GetCredentialOBSAKSK(request, "accessKey", "", "")
    assert.NotNil(t, err)
}