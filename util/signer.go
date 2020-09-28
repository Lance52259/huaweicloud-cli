/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
package util

import (
    "crypto/hmac"
    "crypto/sha1"
    "encoding/base64"
    "fmt"
    "github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/signer"
    "net/http"
    "net/url"
    "sort"
    "strings"
    "time"
)

const (
    obsAuthPrefix       = "OBS"
    headerDate          = "Date"
    headerDateLower     = "date"
    headerDateObs       = "x-obs-date"
    headerContentType   = "content-type"
    headerHost          = "Host"
    headerContentMd5    = "content-md5"
    headerAuth          = "Authorization"
    headerPrefixObs     = "x-obs-"
    headerPrefixMetaObs = "x-obs-meta-"
    headerStsTokenObs   = "x-obs-security-token"
)

var obsNecessaryHeader = []string{headerContentMd5, headerContentType, headerDateLower}

// AK/SK mode
func GetCredentialAKSK(request *http.Request, AccessKey string, SecretKey string) error {

    if len(AccessKey) == 0 || len(SecretKey) == 0 {
        return fmt.Errorf(GetMessage(MSG_INVALID_AKSK_ERROR, Language))
    }

    _, err := signer.Sign(request, AccessKey, SecretKey)
    if err != nil {
        return fmt.Errorf(GetMessage(MSG_INVALID_AKSK_ERROR, Language))
    }
    return nil
}

func FormatUtcToRfc1123(t time.Time) string {
    ret := t.UTC().Format(time.RFC1123)
    return ret[:strings.LastIndex(ret, "UTC")] + "GMT"
}

func HmacSha1(key, value []byte) []byte {
    mac := hmac.New(sha1.New, key)
    _, err := mac.Write(value)
    if err != nil {
        Errorln(err)
    }
    return mac.Sum(nil)
}

func getBucketName(host string) (bucketName string) {
    // 参数校验
    if len(host) < 8 {
        return
    }

    // https://XXX
    hostSlice := strings.Split(host[8:], Separator)
    if hostSlice[0] != "obs" {
        bucketName = hostSlice[0]
    }

    return
}

func getCanonicalizeResource(URL *url.URL) (canonicalizeUrl string) {

    if IsSelfDefHost(URL.Host) {
        // self defined host
        canonicalizeUrl = "/" + URL.Host + "/"
    } else {
        bucketName := getBucketName(URL.String())
        if len(bucketName) == 0 {
            canonicalizeUrl = "/"
        } else {
            canonicalizeUrl = "/" + bucketName + "/"
        }
    }

    // no object
    if len(URL.Path) <= 1 {
        return
    }

    object := URL.Path[1:]
    canonicalizeUrl += object

    // no subject
    if len(URL.RawQuery) == 0 {
        return
    }

    canonicalizeUrl += "?" + URL.RawQuery

    return
}

func getSignHeader(header map[string][]string) (map[string][]string, []string) {

    length := len(header)
    tempHeader := make(map[string][]string, length)
    signMembers := make([]string, 0, length)

    // get sign header member
    for signMember, value := range header {
        _signMember := strings.ToLower(strings.TrimSpace(signMember))

        // header members below need to sign
        if _signMember == headerContentMd5 || _signMember == headerContentType ||
            _signMember == headerDateLower || strings.HasPrefix(_signMember, headerPrefixObs) {

            signMembers = append(signMembers, _signMember)
            tempHeader[_signMember] = value
        }
    }

    // set necessary sign member if not exist
    // "content-md5", "content-type", "date"
    for _, necessaryHeader := range obsNecessaryHeader {
        if _, ok := tempHeader[necessaryHeader]; !ok {
            tempHeader[necessaryHeader] = []string{nullString}
            signMembers = append(signMembers, necessaryHeader)
        }
    }

    // if x-obs-date exist, set date empty
    if _, ok := tempHeader[headerDateLower]; ok {
        if _, ok := tempHeader[headerDateObs]; ok {
            tempHeader[headerDateLower] = []string{nullString}
        }
    }

    sort.Strings(signMembers)

    return tempHeader, signMembers
}

func getObsHeader(tempHeader map[string][]string, signMember string) (value string) {

    if !strings.HasPrefix(signMember, headerPrefixObs) {
        // Date、Content-Type、Content-MD5
        value = strings.Join(tempHeader[signMember], ",")
        return
    }

    if strings.HasPrefix(signMember, headerPrefixMetaObs) {
        // x-obj-meta-XXX
        for index, v := range tempHeader[signMember] {
            value += strings.TrimSpace(v)
            if index != len(tempHeader[signMember])-1 {
                value += ","
            }
        }
    } else {
        // x-obj-XXX
        value = strings.Join(tempHeader[signMember], ",")
    }

    value = fmt.Sprintf("%s:%s", signMember, value)

    return value
}

func getCanonicalizeHeader(header map[string][]string) string {

    tempHeader, signMembers := getSignHeader(header)

    // construct CanonicalizeHeader
    CanonicalizeHeader := make([]string, 0, len(signMembers))
    for _, signMember := range signMembers {

        value := getObsHeader(tempHeader, signMember)
        CanonicalizeHeader = append(CanonicalizeHeader, value)
    }

    return strings.Join(CanonicalizeHeader, NewlineSeparator)
}

func getStringToSign(method, canonicalizeHeader, canonicalizeUrl string) string {

    return strings.Join([]string{method, NewlineSeparator, canonicalizeHeader, NewlineSeparator, canonicalizeUrl}, nullString)
}

func doSignature(secretKey, method, canonicalizeHeader, canonicalizeUrl string) string {

    stringToSign := getStringToSign(method, canonicalizeHeader, canonicalizeUrl)
    return Base64Encode(HmacSha1([]byte(secretKey), []byte(stringToSign)))
}

// OBS AK/SK mode
func GetCredentialOBSAKSK(request *http.Request, accessKey, secretKey, stsTToken string) error {

    if len(accessKey) == 0 || len(secretKey) == 0 {
        return fmt.Errorf(GetMessage(MSG_OBS_SERVICE_CREDENTIAL_ERROR, Language))
    }

    Date := FormatUtcToRfc1123(time.Now().UTC())
    request.Header.Add(headerDate, Date)
    request.Header.Add(headerHost, request.Host)
    if len(stsTToken) > 0 {
        // temp ak/sk + securityToken auth
        request.Header.Add(headerStsTokenObs, stsTToken)
    }

    canonicalizeHeader := getCanonicalizeHeader(request.Header)
    CanonicalizeResource := getCanonicalizeResource(request.URL)

    Signature := doSignature(secretKey, request.Method, canonicalizeHeader, CanonicalizeResource)
    authorization := fmt.Sprintf("%s %s:%s", obsAuthPrefix, accessKey, Signature)
    request.Header.Add(headerAuth, authorization)

    return nil
}

func Base64Encode(input []byte) string {
    return base64.StdEncoding.EncodeToString(input)
}

func Base64Decode(input string) []byte {
    output, err := base64.StdEncoding.DecodeString(input)
    if err != nil {
        Errorln(err)
    }

    return output
}
