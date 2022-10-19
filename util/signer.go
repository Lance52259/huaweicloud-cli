// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

var obsNecessaryHeader = []string{headerContentMd5, HeaderContentType, headerDateLower}

// 获取格式化日期：例：2020-09-29 08:05:12.8620853 +0000 --> Tue, 29 Sep 2020 08:05:12 GMT
func FormatUtcToRfc1123(t time.Time) string {
	ret := t.UTC().Format(time.RFC1123)
	return ret[:strings.LastIndex(ret, "UTC")] + "GMT"
}

func hmacSha1(k, v []byte) []byte {
	mac := hmac.New(sha1.New, k)
	_, err := mac.Write(v)
	if err != nil {
		Errorln(err)
	}
	return mac.Sum(nil)
}

func getBucketName(url *url.URL) (bucketName string) {
	// 参数校验
	if len(url.Host) == 0 {
		return
	}
	hostSlice := strings.Split(url.Host, Separator)
	if hostSlice[0] != obsHostPrefix {
		bucketName = hostSlice[0]
	}
	return
}

func getCanonicalizeResource(URL *url.URL) (canonicalizeUrl string) {
	if IsSelfDefHost(URL.Host) {
		canonicalizeUrl = RefSeparator + URL.Host + RefSeparator
	} else {
		bucketName := getBucketName(URL)
		if len(bucketName) == 0 {
			canonicalizeUrl = RefSeparator
		} else {
			canonicalizeUrl = RefSeparator + bucketName + RefSeparator
		}
	}
	// path中不存在桶或对象信息时直接返回
	if len(URL.Path) <= 1 {
		return
	}
	object := URL.Path[1:]
	canonicalizeUrl += object
	// 没有query参数需要组装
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
	for signMember, value := range header {
		_signMember := strings.ToLower(strings.TrimSpace(signMember))
		if _signMember == headerContentMd5 || _signMember == HeaderContentType ||
			_signMember == headerDateLower || strings.HasPrefix(_signMember, headerPrefixObs) {
			signMembers = append(signMembers, _signMember)
			tempHeader[_signMember] = value
		}
	}
	for _, necessaryHeader := range obsNecessaryHeader {
		if _, ok := tempHeader[necessaryHeader]; !ok {
			tempHeader[necessaryHeader] = []string{NullString}
			signMembers = append(signMembers, necessaryHeader)
		}
	}
	if _, ok := tempHeader[headerDateLower]; ok {
		if _, ok := tempHeader[headerDateObs]; ok {
			tempHeader[headerDateLower] = []string{NullString}
		}
	}
	sort.Strings(signMembers)
	return tempHeader, signMembers
}

func getObsHeader(tempHeader map[string][]string, signMember string) (value string) {
	if !strings.HasPrefix(signMember, headerPrefixObs) {
		// Date+两个Content-xx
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

// 生成规范化头部信息
func getCanonicalizeHeader(header map[string][]string) string {
	tempHeader, signMembers := getSignHeader(header)
	canonicalizeHeader := make([]string, 0, len(signMembers))
	for _, signMember := range signMembers {
		value := getObsHeader(tempHeader, signMember)
		canonicalizeHeader = append(canonicalizeHeader, value)
	}
	return strings.Join(canonicalizeHeader, NewlineSeparator)
}

func getStringToSign(method, canonicalizeHeader, canonicalizeUrl string) string {
	return strings.Join([]string{method, NewlineSeparator, canonicalizeHeader, NewlineSeparator, canonicalizeUrl}, NullString)
}

func doSignature(data []byte, method, canonicalizeHeader, canonicalizeUrl string) string {
	stringToSign := getStringToSign(method, canonicalizeHeader, canonicalizeUrl)
	return Base64Encode(hmacSha1(data, []byte(stringToSign)))
}

// 生成OBS_AKSK模式下凭证
func GetCredOBSAkSk(request *http.Request, ak, sk, st []byte, debugRequestHost string) error {
	if len(ak) == 0 || len(sk) == 0 {
		return UseTagError(GetMessage(MSG_OBS_SERVICE_CREDENTIAL_ERROR))
	}
	request.Header.Add(headerDate, FormatUtcToRfc1123(time.Now().UTC()))
	// 如果之前之前buildHeader()中根据入参的Host值添加了Host的header,则在此处重新根据request.Host添加
	if DryRunMode && debugRequestHost != NullString {
		// dryrun时取专门用于打印时的host信息，其中的部分用户入参可能是被加密的，故匿名处理
		request.Header.Set(HeaderHost, debugRequestHost)
	} else {
		request.Header.Set(HeaderHost, request.Host)
	}
	if len(st) > 0 {
		// 添加临时token：临时token必须和临时AKSK同时使用
		request.Header.Add(HeaderStsTokenObs, string(st))
	}
	canonicalizeHeader := getCanonicalizeHeader(request.Header)
	canonicalizeResource := getCanonicalizeResource(request.URL)
	s := doSignature(sk, request.Method, canonicalizeHeader, canonicalizeResource)
	certHeader := fmt.Sprintf("%s %s:%s", obsAuthPrefix, string(ak), s)
	request.Header.Add(HeaderAuth, certHeader)
	return nil
}

// 进行base64编码
func Base64Encode(input []byte) string {
	return base64.StdEncoding.EncodeToString(input)
}

// 进行base64解码
func Base64Decode(input string) ([]byte, error) {
	output, err := base64.StdEncoding.DecodeString(input)
	if err != nil {
		return []byte(NullString), fmt.Errorf(GetMessageWithOneParam(MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, CliShortName))
	}
	return output, nil
}
