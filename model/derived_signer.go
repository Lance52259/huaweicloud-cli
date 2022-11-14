// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	sign "gitlab.huawei.com/go/apigw/v2/core"
	"golang.org/x/crypto/hkdf"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"net/http"
	"sort"
	"strings"
	"time"
)

type derivedAKSKAuth struct {
	ak                     []byte
	sk                     []byte
	st                     []byte
	derivedAuthServiceName string
	regionId               string
}

// 衍生AKSK方式
func signDerivedAKSK(request *http.Request, derivedAKSKAuth derivedAKSKAuth) error {
	if len(derivedAKSKAuth.ak) == 0 || len(derivedAKSKAuth.sk) == 0 {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.AkSk), config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli))
	}
	if len(derivedAKSKAuth.st) > 0 {
		// 添加临时token：临时token必须和临时AKSK同时使用
		request.Header.Add(util.SecurityTokenHeader, string(derivedAKSKAuth.st))
	}

	// step1: 获取基准时间并添加header
	t := setBasicDateForHeader(request)

	// step2: 生成衍生AK/SK的Cred信息
	signedHeaderKeys := signedHeaders(request.Header)
	canonicalRequest, err := canonicalRequest(request, signedHeaderKeys)
	if err != nil {
		return err
	}

	info := t.UTC().Format(util.DerivedDateFormat) + util.RefSeparator + derivedAKSKAuth.regionId + util.RefSeparator + derivedAKSKAuth.derivedAuthServiceName
	stringToSign, err := stringToSignDerived(canonicalRequest, info, t)
	if err != nil {
		return err
	}

	derivedSk, err := getDerivationKey(derivedAKSKAuth.ak, derivedAKSKAuth.sk, info)
	if err != nil {
		return err
	}
	cert, err := signDerived(stringToSign, []byte(derivedSk))
	if err != nil {
		return err
	}

	request.Header[util.HeaderAuth] = []string{fmt.Sprintf("%s Credential=%s/%s, SignedHeaders=%s, Signature=%s", util.DerivationAlgorithm, derivedAKSKAuth.ak, info, joinSignedHeaders(signedHeaderKeys), cert)}
	return nil
}

// 获取header中除"content-type"外的键值列表
func signedHeaders(headers http.Header) []string {
	var signedHeaders []string
	for header := range headers {
		if strings.HasPrefix(strings.ToLower(header), util.HeaderContentType) {
			continue
		}
		signedHeaders = append(signedHeaders, header)
	}
	sort.Strings(signedHeaders)
	return signedHeaders
}

// 对header值的内容以分号分隔
func joinSignedHeaders(signedHeaders []string) string {
	return strings.ToLower(strings.Join(signedHeaders, util.Semicolon))
}

// 获取request method/url/query/header/body的规范化信息
func canonicalRequest(r *http.Request, signedHeaders []string) (string, error) {
	var canonicalBodyStr string
	var err error

	if contentValue := r.Header.Get(util.HeaderContentSha256); contentValue != util.NullString {
		canonicalBodyStr = contentValue
	} else {
		canonicalBodyStr, err = canonicalBody(r)
		if err != nil {
			return util.NullString, err
		}
	}

	return fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s",
		r.Method,
		canonicalURL(r.URL.Path),
		r.URL.RawQuery,
		canonicalHeaders(r, signedHeaders),
		joinSignedHeaders(signedHeaders), canonicalBodyStr), nil
}

// 获取规范化request header字符串信息
func canonicalHeaders(r *http.Request, signerHeaders []string) string {
	var headerList []string
	for _, signerHeader := range signerHeaders {
		if strings.EqualFold(signerHeader, util.HeaderHost) {
			r.Header[signerHeader] = []string{r.URL.Host}
		}
		value := r.Header[signerHeader]
		sort.Strings(value)
		for _, v := range value {
			headerList = append(headerList, strings.ToLower(signerHeader)+util.Colon+strings.TrimSpace(v))
		}
	}
	return fmt.Sprintf("%s\n", strings.Join(headerList, util.NewlineSeparator))
}

// Body体hash转换编码
func canonicalBody(request *http.Request) (string, error) {
	bodyBytes, err := ioutil.ReadAll(request.Body)
	if err != nil {
		return util.NullString, err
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
func stringToSignDerived(canonicalRequest string, info string, t time.Time) (string, error) {
	hash := sha256.New()
	if _, err := hash.Write([]byte(canonicalRequest)); err != nil {
		return util.NullString, err
	}
	return fmt.Sprintf("%s\n%s\n%s\n%x",
		util.DerivationAlgorithm, t.UTC().Format(util.DerivedBasicDateFormat), info, hash.Sum(nil)), nil
}

func setBasicDateForHeader(request *http.Request) time.Time {
	// 若已设置时间，直接返回即可
	if date, ok := request.Header[sign.HeaderXDate]; ok && len(date) > 0 {
		t, err := time.Parse(util.BasicDateFormat, date[0])
		if err == nil {
			return t
		}
	}
	t := time.Now()
	request.Header[sign.HeaderXDate] = []string{t.UTC().Format(util.BasicDateFormat)}
	return t
}

// 获取标准化URI信息
func canonicalURL(path string) string {
	var uri []string
	for _, v := range strings.Split(path, util.RefSeparator) {
		uri = append(uri, escape(v))
	}

	urlPath := strings.Join(uri, util.RefSeparator)
	if len(urlPath) == 0 || urlPath[len(urlPath)-1] != '/' {
		urlPath = urlPath + util.RefSeparator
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
func signDerived(stringToSign string, signingKey []byte) (string, error) {
	hm, err := hmacsha256(signingKey, stringToSign)
	return fmt.Sprintf("%x", hm), err
}

func hmacsha256(signingKey []byte, data string) ([]byte, error) {
	h := hmac.New(sha256.New, signingKey)
	if _, err := h.Write([]byte(data)); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

func getDerivationKey(ak []byte, sk []byte, info string) (string, error) {
	derivationKeyReader := hkdf.New(sha256.New, sk, ak, []byte(info))
	derivationKey := make([]byte, 32)
	_, err := io.ReadFull(derivationKeyReader, derivationKey)
	return hex.EncodeToString(derivationKey), err
}
