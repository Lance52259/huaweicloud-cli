// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package devstar

import (
    "bufio"
    "bytes"
    "crypto/tls"
    "encoding/json"
    "fmt"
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
    post   = "POST"
    get    = "GET"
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

func listTemplate(keywords string) (*Templates, error) {
    keyword := url.QueryEscape(keywords)
    urlStr := config.DevStarUrl + "/v1/templates?keyword=" + keyword + "&limit=20&offset=0"
    get, err := GetBytes(urlStr)
    if err != nil {
        util.Errorln("Can't decode json message" + err.Error())
        return nil, err
    }
    msgs := new(Templates)
    err = json.Unmarshal(get, msgs)
    if err != nil {
        util.Errorln("Can't decode json message" + err.Error())
        return nil, err
    }
    if len(msgs.Templates) == 0 {
        util.Errorln("Template not found")
        return nil, fmt.Errorf("template not found")
    }
    return msgs, nil
}

func detailTemplate(id string) (*Template, error) {
    urlStr := config.TemplateUrl + "/v1/templates/" + id
    get, err := GetBytes(urlStr)
    if err != nil {
        util.Errorln("Can't decode json message" + err.Error())
        return nil, err
    }
    msgs := new(Template)
    err = json.Unmarshal(get, msgs)
    if err != nil {
        util.Errorln("Can't decode json message" + err.Error())
        return nil, err
    }
    return msgs, nil
}

func runJob(param JobParam) (string, error) {
    urlStr := config.TemplateUrl + "/v2/jobs/template"

    // 超时时间：5秒
    client := initHttpClient()

    jsonStr, err := util.ToEscapeByte(param)
    if err != nil {
        util.Errorln(err)
        return util.NullString, err
    }
    // 提交请求
    request, err := http.NewRequest(post, urlStr, bytes.NewBuffer(jsonStr))
    if err != nil {
        util.Errorln("response error" + err.Error())
        return util.NullString, err
    }

    setHeader(request)

    resp, respErr := client.Do(request)
    if respErr != nil {
        util.Errorln(respErr)
        return util.NullString, err
    }
    defer resp.Body.Close()

    result, err := ioutil.ReadAll(resp.Body)
    if err != nil {
        util.Errorln("response error" + err.Error())
        return util.NullString, err
    }

    j := new(JobResult)
    err = json.Unmarshal(result, j)
    if err != nil {
        util.Errorln("response error" + err.Error())
        return util.NullString, err
    }
    return j.JobId, nil
}

func GetBytes(url string) ([]byte, error) {

    // 超时时间：5秒
    client := initHttpClient()

    // 提交请求
    request, err := http.NewRequest(get, url, nil)

    setHeader(request)

    if err != nil {
        util.Errorln("request error" + err.Error())
        return nil, err
    }

    // 处理返回结果
    response, respErr := client.Do(request)
    if respErr != nil {
        util.Errorln("response error" + err.Error())
        return nil, err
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
            util.Errorln("response error" + err.Error())
            return nil, err
        }
    }

    return result.Bytes(), nil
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

func getJobStatus(jobId string) string {
    urlStr := config.TemplateUrl + "/v2/jobs/" + jobId
    get, err := GetBytes(urlStr)
    if err != nil {
        return failed
    }
    msgs := new(Job)
    err = json.Unmarshal(get, msgs)
    if err != nil {
        util.Errorln("Can't decode json message" + err.Error())
        return failed
    }
    return msgs.JobResult
}

func downloadApp(jobId string) bool {
    urlStr := config.TemplateUrl + "/v1/template-products/zip/download?job_id=" + jobId
    code, err := GetBytes(urlStr)
    if err != nil {
        return false
    }
    dir, err := os.Getwd()
    if err != nil {
        return false
    }
    dstFile, err := os.Create(dir + appzip)
    if err != nil {
        util.Errorln(err)
        return false
    }
    defer dstFile.Close()
    err = dstFile.Chmod(0644)
    if err != nil {
        util.Errorln(err)
        return false
    }
    util.Infoln(success)
    util.Infoln("File has been downloaded to: " + dir + appzip)
    written, err := io.Copy(dstFile, bytes.NewReader(code))
    if written != 0 && err == nil {
        return true
    }
    return false
}

func setHeader(request *http.Request) {
    // 增加header选项
    request.Header.Add("Content-Type", "application/json")
}
