package util

import (
    "bytes"
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    sign "gitlab.huawei.com/go/apigw/v2/core"
    "golang.org/x/crypto/hkdf"
    "io"
    "io/ioutil"
    "net/http"
    "sort"
    "strings"
    "time"
)

type DerivedAKSKAuth struct {
    AccessKey              []byte
    SecretKey              []byte
    SecurityToken          []byte
    DerivedAuthServiceName string
    RegionId               string
}

// 衍生AKSK认证方式生成认证信息
func SignDerivedAKSK(request *http.Request, derivedAKSKAuth DerivedAKSKAuth) error {
    if len(derivedAKSKAuth.AccessKey) == 0 || len(derivedAKSKAuth.SecretKey) == 0 {
        return UseTagError(GetMessageWithTwoParam(MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, "AKSK", "cli-access-key,cli-secret-key"))
    }
    if len(derivedAKSKAuth.SecurityToken) > 0 {
        // 添加临时token：临时token必须和临时AKSK同时使用
        request.Header.Add(SecurityTokenHeader, string(derivedAKSKAuth.SecurityToken))
    }

    // step1: 获取基准时间并添加header
    t := setBasicDateForHeader(request)

    // step2: 生成衍生AK/SK认证信息
    signedHeaderKeys := SignedHeaders(request.Header)
    canonicalRequest, err := CanonicalRequest(request, signedHeaderKeys)
    if err != nil {
        return err
    }

    info := t.UTC().Format(DerivedDateFormat) + RefSeparator + derivedAKSKAuth.RegionId + RefSeparator + derivedAKSKAuth.DerivedAuthServiceName
    stringToSign, err := StringToSignDerived(canonicalRequest, info, t)
    if err != nil {
        return err
    }

    derivedSk, err := GetDerivationKey(derivedAKSKAuth.AccessKey, derivedAKSKAuth.SecretKey, info)
    if err != nil {
        return err
    }
    signature, err := SignStringToSign(stringToSign, []byte(derivedSk))
    if err != nil {
        return err
    }

    request.Header[HeaderAuth] = []string{fmt.Sprintf("%s Credential=%s/%s, SignedHeaders=%s, Signature=%s", DerivationAlgorithm, derivedAKSKAuth.AccessKey, info, SignedHeaderStr(signedHeaderKeys), signature)}
    return nil
}

// 获取header中除"content-type"外的key值列表
func SignedHeaders(headers http.Header) []string {
    var signedHeaders []string
    for key := range headers {
        if strings.HasPrefix(strings.ToLower(key), HeaderContentType) {
            continue
        }
        signedHeaders = append(signedHeaders, key)
    }
    sort.Strings(signedHeaders)
    return signedHeaders
}

// 获取header中除"content-type"外的key值字符串，以;分隔
func SignedHeaderStr(signedHeaders []string) string {
    var signedHeaderStr string
    for index, key := range signedHeaders {
        if index == len(signedHeaders)-1 {
            signedHeaderStr = signedHeaderStr + strings.ToLower(key)
        } else {
            signedHeaderStr = signedHeaderStr + strings.ToLower(key) + ";"
        }
    }
    return signedHeaderStr
}

// 获取request method/url/query/header/body的规范化信息
func CanonicalRequest(r *http.Request, signedHeaders []string) (string, error) {
    var canonicalBodyStr string
    var err error
    if hex, ok := r.Header[HeaderContentSha256]; ok && len(hex) > 0 {
        canonicalBodyStr = hex[0]
    } else {
        canonicalBodyStr, err = CanonicalBody(r)
        if err != nil {
            return "", err
        }
    }

    return fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s",
        r.Method,
        CanonicalURL(r.URL.Path),
        r.URL.RawQuery,
        CanonicalHeaders(r, signedHeaders),
        SignedHeaderStr(signedHeaders), canonicalBodyStr), nil
}

// 获取规范化request header字符串信息
func CanonicalHeaders(r *http.Request, signerHeaders []string) string {
    var headerList []string
    for _, key := range signerHeaders {
        if strings.EqualFold(key, HeaderHost) {
            r.Header[HeaderHost] = []string{r.URL.Host}
        }
        value := r.Header[key]
        sort.Strings(value)
        for _, v := range value {
            headerList = append(headerList, strings.ToLower(key)+":"+strings.TrimSpace(v))
        }
    }
    return fmt.Sprintf("%s\n", strings.Join(headerList, "\n"))
}

// Body体hash转换编码
func CanonicalBody(request *http.Request) (string, error) {
    bodyBytes, err := ioutil.ReadAll(request.Body)
    if err != nil {
        return NullString, err
    }
    defer request.Body.Close()

    // 把request的body内容重新写入，供后续读取
    request.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))
    hash := sha256.New()
    if bodyBytes == nil {
        bodyBytes = []byte("")
    }

    _, err = hash.Write(bodyBytes)
    return fmt.Sprintf("%x", hash.Sum(nil)), err
}

// request标准信息hash转换编码
func StringToSignDerived(canonicalRequest string, info string, t time.Time) (string, error) {
    hash := sha256.New()
    if _, err := hash.Write([]byte(canonicalRequest)); err != nil {
        return NullString, err
    }
    return fmt.Sprintf("%s\n%s\n%s\n%x",
        DerivationAlgorithm, t.UTC().Format(BasicDateFormat), info, hash.Sum(nil)), nil
}

func setBasicDateForHeader(request *http.Request) time.Time {
    // 若已设置时间，直接返回即可
    if date, ok := request.Header[sign.HeaderXDate]; ok && len(date) > 0 {
        t, err := time.Parse(BasicDateFormat, date[0])
        if err == nil {
            return t
        }
    }
    t := time.Now()
    request.Header[sign.HeaderXDate] = []string{t.UTC().Format(BasicDateFormat)}
    return t
}

// 获取标准化URI信息
func CanonicalURL(path string) string {
    var uri []string
    for _, v := range strings.Split(path, RefSeparator) {
        uri = append(uri, escape(v))
    }

    urlPath := strings.Join(uri, RefSeparator)
    if len(urlPath) == 0 || urlPath[len(urlPath)-1] != '/' {
        urlPath = urlPath + RefSeparator
    }
    return urlPath
}

// 处理url编码
func escape(str string) string {
    hexCount := 0
    for i := range str {
        if !isCommonChar(str[i]) {
            hexCount++
        }
    }

    if hexCount == 0 {
        return str
    }

    newBytes := make([]byte, len(str)+2*hexCount)
    j := 0
    for i := range str {
        if isCommonChar(str[i]) {
            newBytes[j] = str[i]
            j++
        } else {
            newBytes[j] = '%'
            newBytes[j+1] = "0123456789ABCDEF"[str[i]>>4]
            newBytes[j+2] = "0123456789ABCDEF"[str[i]&15]
            j += 3
        }
    }
    return string(newBytes)
}

func isCommonChar(c byte) bool {
    return 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '_' || c == '-' || c == '~' || c == '.'
}

// Create the HWS Signature.
func SignStringToSign(stringToSign string, signingKey []byte) (string, error) {
    hm, err := hmacsha256(signingKey, stringToSign)
    return fmt.Sprintf("%x", hm), err
}

func hmacsha256(key []byte, data string) ([]byte, error) {
    h := hmac.New(sha256.New, key)
    if _, err := h.Write([]byte(data)); err != nil {
        return nil, err
    }
    return h.Sum(nil), nil
}

// Get the derivation key for derived credential.
func GetDerivationKey(accessKey []byte, secretKey []byte, info string) (string, error) {
    derivationKeyReader := hkdf.New(sha256.New, secretKey, accessKey, []byte(info))
    derivationKey := make([]byte, 32)
    _, err := io.ReadFull(derivationKeyReader, derivationKey)
    return hex.EncodeToString(derivationKey), err
}
