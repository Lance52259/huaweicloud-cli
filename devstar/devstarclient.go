package devstar

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"hwcloudcli/config"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"time"
)


func createJob(url string, data interface{}) []byte {

	// 超时时间：5秒
	client := &http.Client{Timeout: 30 * time.Second}
	//jsonStr, _ := json.Marshal(data)
	// 设置证书验证
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client.Transport = tr

	jsonStr, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	//提交请求
	reqest, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonStr))
	if err != nil {
		panic(err)
	}

	setHeader(reqest)

	resp, resperr := client.Do(reqest)
	if resperr != nil {
		panic(resperr)
	}
	defer resp.Body.Close()

	result, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	return result
}

func listTemplate(key string) *Templates {
	keyword := url.QueryEscape(key)
	url := config.DevStarUrl + "/v1/templates?keyword="+ keyword +"&limit=20&offset=0"
	get := GetBytes(url)
	msgs := new (Templates)
	err := json.Unmarshal(get, msgs)
	if err != nil {
		fmt.Println("Can't decode json message", err)
	}
	if len(msgs.Templates) == 0 {
		fmt.Println("Template Not found")
		os.Exit(-1)
	}
	return msgs
}

func detialTemplate(id string) *Template {
	url := config.TemplateUrl + "/v1/templates/" + id
	get := GetBytes(url)
	msgs := new (Template)
	err := json.Unmarshal(get, msgs)
	if err != nil {
		fmt.Println("Can't decode json message", err)
	}
	return msgs
}

func runJob(param JobParam) string {
	url := config.TemplateUrl + "/v2/jobs/template"
	resp := createJob(url, param)
	j := new (JobResult)
	err := json.Unmarshal(resp, j)
	if err != nil {
		fmt.Println("Can't decode json message", err)
	}
	return  j.Job_id
}

func GetBytes(url string) []byte  {

	// 超时时间：5秒
	client := &http.Client{Timeout: 30 * time.Second, }
	// 设置证书验证
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client.Transport = tr

	//提交请求
	reqest, err := http.NewRequest("GET", url, nil)

	setHeader(reqest)

	if err != nil {
		panic(err)
	}

	//处理返回结果
	response, resperr := client.Do(reqest)
	if resperr != nil {
		panic(resperr)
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
			panic(err)
		}
	}

	return result.Bytes()
}



func getInputByScanner() string {
	var str string
	//使用os.Stdin开启输入流
	in := bufio.NewScanner(os.Stdin)
	if in.Scan() {
		str = in.Text()
	} else {
		str = "Find input error"
	}
	return str
}

func getJobStatus(job_id string) string {
	url := config.TemplateUrl + "/v2/jobs/" + job_id
	get := GetBytes(url)
	msgs := new (Job)
	err := json.Unmarshal(get, msgs)
	if err != nil {
		fmt.Println("Can't decode json message", err)
	}
	return msgs.Job_result
}

func downloadApp(job_id string) bool {
	url := config.TemplateUrl +  "/v1/template-products/zip/download?job_id=" + job_id
	code := GetBytes(url)
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	num, err := CopyFile(code, dir)
	if num != 0 && err == nil {
		return true
	}
	return false
}

func CopyFile(byte []byte, dst string) (w int64, err error) {
	dstFile, err := os.Create(dst + "\\app.zip")
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer dstFile.Close()
	fmt.Println("success")
	fmt.Println("File has been downloaded to: " + dst + "\\app.zip")
	return io.Copy(dstFile, bytes.NewReader(byte))
}

func setHeader(reqest *http.Request) {
	//增加header选项
	reqest.Header.Add("Content-Type", "application/json")
}