// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2025-2025. All rights reserved.
package model

import (
	"crypto/sha256"
	"fmt"
	"hwcloudcli/util"
	"net/http"
	"sort"
	"strings"
	"time"
)

type Signer struct {
	accessKey string
	secretKey string
}

// Sign 设置请求头Authorization
func (s *Signer) Sign(r *http.Request) error {
	var t time.Time
	var err error
	var date string
	if date = r.Header.Get(HeaderXDate); date != "" {
		t, err = time.Parse(util.DerivedBasicDateFormat, date)
	}
	if err != nil || date == "" {
		t = time.Now()
		r.Header.Set(HeaderXDate, t.UTC().Format(util.DerivedBasicDateFormat))
	}
	headers := getRequestHeaders(r)
	canonicalStr, err := canonicalReq(r, headers)
	if err != nil {
		return err
	}
	signString, err := stringToSign(canonicalStr, t)
	if err != nil {
		return err
	}
	hm, err := hmacsha256([]byte(s.secretKey), signString)
	if err != nil {
		return err
	}
	authValue := fmt.Sprintf("SDK-HMAC-SHA256 Access=%s, SignedHeaders=%s, Signature=%s",
		s.accessKey, strings.Join(headers, ";"), fmt.Sprintf("%x", hm))
	r.Header.Set(HeaderAuthorization, authValue)
	return nil
}

func stringToSign(canonicalRequest string, t time.Time) (string, error) {
	hash := sha256.New()
	if _, err := hash.Write([]byte(canonicalRequest)); err != nil {
		return util.NullString, err
	}
	return fmt.Sprintf("%s\n%s\n%x",
		"SDK-HMAC-SHA256", t.UTC().Format(util.DerivedBasicDateFormat), hash.Sum(nil)), nil
}

func getRequestHeaders(r *http.Request) []string {
	var headers []string
	for key := range r.Header {
		headers = append(headers, strings.ToLower(key))
	}
	sort.Strings(headers)
	return headers
}

func canonicalReq(r *http.Request, signedHeaders []string) (string, error) {
	var encodeBody string
	var err error
	if hex := r.Header.Get(HeaderContentSha256); hex != "" {
		encodeBody = hex
	} else {
		encodeBody, err = canonicalBody(r)
		if err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s", r.Method, canonicalURL(r.URL.Path), canonicalQueryString(r),
		canonicalLowerHeaders(r, signedHeaders), strings.Join(signedHeaders, ";"), encodeBody), err
}

func canonicalLowerHeaders(r *http.Request, signerHeaders []string) string {
	var lowerHeaderList []string
	header := make(map[string][]string)
	for k, v := range r.Header {
		header[strings.ToLower(k)] = v
	}
	for _, signerHeader := range signerHeaders {
		value := header[signerHeader]
		if strings.EqualFold(signerHeader, util.HeaderHost) {
			value = []string{r.URL.Host}
		}
		sort.Strings(value)
		for _, v := range value {
			lowerHeaderList = append(lowerHeaderList, strings.ToLower(signerHeader)+util.Colon+strings.TrimSpace(v))
		}
	}
	return fmt.Sprintf("%s\n", strings.Join(lowerHeaderList, util.NewlineSeparator))
}

func canonicalQueryString(r *http.Request) string {
	var queryKeyList []string
	query := r.URL.Query()
	for key := range query {
		queryKeyList = append(queryKeyList, key)
	}
	sort.Strings(queryKeyList)
	var keyAndValueList []string
	for _, key := range queryKeyList {
		k := escape(key)
		sort.Strings(query[key])
		for _, value := range query[key] {
			keyAndValue := fmt.Sprintf("%s=%s", k, escape(value))
			keyAndValueList = append(keyAndValueList, keyAndValue)
		}
	}
	queryStr := strings.Join(keyAndValueList, "&")
	r.URL.RawQuery = queryStr
	return queryStr
}

func shouldEscape(c byte) bool {
	if 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '_' || c == '-' || c == '~' || c == '.' {
		return false
	}
	return true
}

// 对字符进行转义
func escape(str string) string {
	hexCount := 0
	for i := 0; i < len(str); i++ {
		b := str[i]
		if shouldEscape(b) {
			hexCount++
		}
	}

	if hexCount == 0 {
		return str
	}

	result := make([]byte, len(str)+2*hexCount)
	j := 0
	for i := 0; i < len(str); i++ {
		switch c := str[i]; {
		case shouldEscape(c):
			result[j] = '%'
			result[j+1] = "0123456789ABCDEF"[c>>4]
			result[j+2] = "0123456789ABCDEF"[c&15]
			j += 3
		default:
			result[j] = str[i]
			j++
		}
	}
	return string(result)
}
