// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package devstar

import (
    "bufio"
    "bytes"
    "crypto/tls"
    "encoding/json"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "net/http"
    "net/url"
    "os"
    "time"
)

const (
   POST = "POST"
   GET  = "GET"
   appzip = "\\app.zip"
)

func initHttpClient() *http.Client {
	client := &http.Client{Timeout: 30 * time.Second}
	// 设置证书验证
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client.Transport = tr

	return client
}

func listTemplate(key string) *Templates {
    keyword := url.QueryEscape(key)
    urlStr := config.DevStarUrl + "/v1/templates?keyword=" + keyword + "&limit=20&offset=0"
    get := GetBytes(urlStr)
    msgs := new(Templates)
    err := json.Unmarshal(get, msgs)
    if err != nil {
        util.Errorln("Can't decode json message", err)
		os.Exit(-1)
    }
    if len(msgs.Templates) == 0 {
        util.Errorln("Template Not found")
        os.Exit(-1)
    }
    return msgs
}

func detailTemplate(id string) *Template {
    urlStr := config.TemplateUrl + "/v1/templates/" + id
    get := GetBytes(urlStr)
    msgs := new(Template)
    err := json.Unmarshal(get, msgs)
    if err != nil {
        util.Errorln("Can't decode json message", err)
		os.Exit(-1)
    }
    return msgs
}

func runJob(param JobParam) string {
	urlStr := config.TemplateUrl + "/v2/jobs/template"

	// 超时时间：5秒
	client := initHttpClient()

	jsonStr, err := json.Marshal(param)
	if err != nil {
		util.Errorln(err)
		os.Exit(-1)
	}
	// 提交请求
	reqest, err := http.NewRequest(POST, urlStr, bytes.NewBuffer(jsonStr))
	if err != nil {
		util.Errorln("response error", err)
		os.Exit(-1)
	}

	setHeader(reqest)

	resp, resperr := client.Do(reqest)
	if resperr != nil {
		util.Errorln(resperr)
	}
	defer resp.Body.Close()

	result, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		util.Errorln("response error", err)
		os.Exit(-1)
	}


	j := new(JobResult)
	err = json.Unmarshal(result, j)
	if err != nil {
		util.Errorln("response error", err)
		os.Exit(-1)
	}
	return j.JobId
}

func GetBytes(url string) []byte {

	// 超时时间：5秒
	client := initHttpClient()

	// 提交请求
	request, err := http.NewRequest(GET, url, nil)

	setHeader(request)

	if err != nil {
		util.Errorln("request error", err)
		os.Exit(-1)
	}

	// 处理返回结果
	response, resperr := client.Do(request)
	if resperr != nil {
		util.Errorln("response error", err)
		os.Exit(-1)
	}
	defer response.Body.Close()
	var buffer [512]byte
	result := bytes.NewBuffer(nil)
	for {
		n, err := response.Body.Read(buffer[0:])
		result.Write(buffer[0:n])
		if err != nil && err == io.EOF {
			break
		} else if err != nil {
			util.Errorln("response error", err)
			os.Exit(-1)
		}
	}

	return result.Bytes()
}

func getInputByScanner() string {
	var str string
	// 使用os.Stdin开启输入流
	in := bufio.NewScanner(os.Stdin)
	if in.Scan() {
		str = in.Text()
	} else {
		str = "Find input error"
	}
	return str
}

func getJobStatus(job_id string) string {
    urlStr := config.TemplateUrl + "/v2/jobs/" + job_id
    get := GetBytes(urlStr)
    msgs := new(Job)
    err := json.Unmarshal(get, msgs)
    if err != nil {
        util.Errorln("Can't decode json message", err)
		os.Exit(-1)
    }
    return msgs.JobResult
}

func downloadApp(job_id string) bool {
    urlStr := config.TemplateUrl + "/v1/template-products/zip/download?job_id=" + job_id
    code := GetBytes(urlStr)
    dir, err := os.Getwd()
    if err != nil {
        return false
    }
    dstFile, err := os.Create(dir + appzip)
    if err != nil {
        util.Errorln(err.Error())
        return false
    }
    defer dstFile.Close()
    util.Infoln("success")
    util.Infoln("File has been downloaded to: " + dir + appzip)
    written, err := io.Copy(dstFile, bytes.NewReader(code))
    if written != 0 && err == nil {
        return true
    }
    return false
}


func setHeader(reqest *http.Request) {
	// 增加header选项
	reqest.Header.Add("Content-Type", "application/json")
}
