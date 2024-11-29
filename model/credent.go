// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"io/ioutil"
	"net/http"
	"sort"
	"strings"
	"time"
)

const (
	BasicDateFormat     = "20060102T150405Z"
	HeaderXDate         = "X-Sdk-Date"
	Algorithm           = "SDK-HMAC-SHA256"
	HeaderContentSha256 = "X-Sdk-Content-Sha256"
	HeaderHost          = "host"
)

func GetCred(req *http.Request, currentProfile *config.Profile, certMode common.AuthMode) error {
	switch certMode {
	case common.XAuthToken:
		token, err := currentProfile.GetToken()
		if err != nil {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthTokenParam, err.Error()))
		}
		if len(token) == 0 {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.XAuthToken), config.XAuthTokenParam))
		}
		req.Header.Add(config.XAuthTokenOldParam, string(token))
		util.ClearByteMemory(token)
		return nil
	case common.DerivedAkSk:
		ak, sk, st, err := currentProfile.GetAKSKSecToken()
		if err != nil {
			return err
		}
		// 目前仅iotda服务使用此种Auth模式
		err = signDerivedAKSK(req, derivedAKSKAuth{ak: ak, sk: sk, st: st, derivedAuthServiceName: "iotdm", regionId: currentProfile.Region})
		util.ClearByteMemory(ak, sk, st)
		return err
	case common.Sso:
		ak, sk, st, err := currentProfile.GetStsToken()
		if err != nil {
			return err
		}
		err = credAKSK(req, ak, sk, st)
		util.ClearByteMemory(ak, sk, st)
		return err
	case common.AkSk:
		fallthrough
	default:
		ak, sk, st, err := currentProfile.GetAKSKSecToken()
		if err != nil {
			return err
		}
		err = credAKSK(req, ak, sk, st)
		util.ClearByteMemory(ak, sk, st)
		return err
	}
}

// 生成AKSK模式下凭证
func credAKSK(req *http.Request, ak, sk, st []byte) error {
	if len(ak) == 0 || len(sk) == 0 {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.AkSk), config.AccessKeyParam+util.Comma+config.SecretKeyParam))
	}
	if len(st) > 0 {
		// 添加临时token：临时token必须和临时AKSK同时使用
		req.Header.Add(util.HeaderSecurityToken, string(st))
	}
	xDateHeader := req.Header.Get(HeaderXDate)
	certHeader := req.Header.Get(HeaderAuthorization)
	if xDateHeader == util.NullString && certHeader == util.NullString {
		signer := Signer{Key: string(ak), Secret: string(sk)}
		if signer.Sign(req) != nil {
			return util.CliTagError(util.GetMessage(util.MSG_INVALID_AKSK_ERROR))
		}
		return nil
	}
	if xDateHeader != util.NullString {
		req.Header.Set(HeaderXDate, xDateHeader)
	}
	if certHeader != util.NullString {
		req.Header.Set(HeaderAuthorization, certHeader)
	}
	return nil
}

type Signer struct {
	Key    string
	Secret string
}

// Sign 设置请求头Authorization
func (s *Signer) Sign(r *http.Request) error {
	var t time.Time
	var err error
	var dt string
	if dt = r.Header.Get(HeaderXDate); dt != "" {
		t, err = time.Parse(BasicDateFormat, dt)
	}
	if err != nil || dt == "" {
		t = time.Now()
		r.Header.Set(HeaderXDate, t.UTC().Format(BasicDateFormat))
	}
	signedHeader := SignedHeaders(r)
	canonicalReq, err := canonicalReq(r, signedHeader)
	if err != nil {
		return err
	}
	stringToSign, err := stringToSign(canonicalReq, t)
	if err != nil {
		return err
	}
	signature, err := signStringToSign(stringToSign, []byte(s.Secret))
	if err != nil {
		return err
	}
	authValue := fmt.Sprintf("%s Access=%s, SignedHeaders=%s, Signature=%s", Algorithm, s.Key, strings.Join(signedHeader, ";"), signature)
	r.Header.Set(HeaderAuthorization, authValue)
	return nil
}

// SignedHeaders 注册请求头
func SignedHeaders(r *http.Request) []string {
	var a []string
	for key := range r.Header {
		a = append(a, strings.ToLower(key))
	}
	sort.Strings(a)
	return a
}

func canonicalReq(r *http.Request, signedHeaders []string) (string, error) {
	var hexencode string
	var err error
	if hex := r.Header.Get(HeaderContentSha256); hex != "" {
		hexencode = hex
	} else {
		data, err := requestPayload(r)
		if err != nil {
			return "", err
		}
		hexencode, err = hexEncodeSHA256Hash(data)
		if err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s", r.Method, canonicalURI(r), canonicalQueryString(r), CanonicalHeaders(r, signedHeaders), strings.Join(signedHeaders, ";"), hexencode), err
}

func requestPayload(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return []byte(""), nil
	}
	b, err := ioutil.ReadAll(r.Body)
	if err != nil {
		return []byte(""), err
	}
	r.Body = ioutil.NopCloser(bytes.NewBuffer(b))
	return b, err
}

func canonicalURI(r *http.Request) string {
	pattens := strings.Split(r.URL.Path, "/")
	var uri []string
	for _, v := range pattens {
		uri = append(uri, escape(v))
	}
	urlpath := strings.Join(uri, "/")
	if len(urlpath) == 0 || urlpath[len(urlpath)-1] != '/' {
		urlpath = urlpath + "/"
	}
	return urlpath
}

func canonicalQueryString(r *http.Request) string {
	var keys []string
	query := r.URL.Query()
	for key := range query {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var a []string
	for _, key := range keys {
		k := escape(key)
		sort.Strings(query[key])
		for _, v := range query[key] {
			kv := fmt.Sprintf("%s=%s", k, escape(v))
			a = append(a, kv)
		}
	}
	queryStr := strings.Join(a, "&")
	r.URL.RawQuery = queryStr
	return queryStr
}

func shouldEscape(c byte) bool {
	if 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '_' || c == '-' || c == '~' || c == '.' {
		return false
	}
	return true
}

func escape(s string) string {
	hexCount := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if shouldEscape(c) {
			hexCount++
		}
	}

	if hexCount == 0 {
		return s
	}

	t := make([]byte, len(s)+2*hexCount)
	j := 0
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case shouldEscape(c):
			t[j] = '%'
			t[j+1] = "0123456789ABCDEF"[c>>4]
			t[j+2] = "0123456789ABCDEF"[c&15]
			j += 3
		default:
			t[j] = s[i]
			j++
		}
	}
	return string(t)
}

// CanonicalHeaders
func CanonicalHeaders(r *http.Request, signerHeaders []string) string {
	var a []string
	header := make(map[string][]string)
	for k, v := range r.Header {
		header[strings.ToLower(k)] = v
	}
	for _, key := range signerHeaders {
		value := header[key]
		if strings.EqualFold(key, HeaderHost) {
			value = []string{r.Host}
		}
		sort.Strings(value)
		for _, v := range value {
			a = append(a, key+":"+strings.TrimSpace(v))
		}
	}
	return fmt.Sprintf("%s\n", strings.Join(a, "\n"))
}

func stringToSign(canonicalRequest string, t time.Time) (string, error) {
	hash := sha256.New()
	_, err := hash.Write([]byte(canonicalRequest))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s\n%s\n%x",
		Algorithm, t.UTC().Format(BasicDateFormat), hash.Sum(nil)), nil
}

func signStringToSign(stringToSign string, signingKey []byte) (string, error) {
	hm, err := hmacsha256(signingKey, stringToSign)
	return fmt.Sprintf("%x", hm), err
}

func hexEncodeSHA256Hash(body []byte) (string, error) {
	hash := sha256.New()
	if body == nil {
		body = []byte("")
	}
	_, err := hash.Write(body)
	return fmt.Sprintf("%x", hash.Sum(nil)), err
}
