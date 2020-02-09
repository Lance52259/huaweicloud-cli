package cli

import (
	"../config"
	"../util"
	"archive/zip"
	"fmt"
	"io/ioutil"
	"runtime"
	"strings"
)

func getUpdateParam() (systemStr string, typeStr string, contentType string) {
	if util.IsWindows() {
		systemStr = "windows"
		typeStr = "zip"
		contentType = "application/zip"
	} else if util.IsMacOS() {
		systemStr = "mac"
		typeStr = "tgz"
		contentType = "application/gzip"
	} else {
		systemStr = "linux"
		typeStr = "tgz"
		contentType = "application/gzip"
	}
	return
}

func update(newVersion string) {
	/* 这里使用的是奥丁上的cli桶，发布时这里需要修改为现网申请的桶 */
	bucketName := "cli"
	region := "br-iaas-odin1"
	systemStr, typeStr, contentType := getUpdateParam()
	fileName := "huaweicloud-cli-" + systemStr + "-" + "latest" + "-" + runtime.GOARCH + config.Separator + typeStr
	url := "https://" + bucketName + config.Separator + "obs" + config.Separator + region + config.Separator + "myhuaweicloud.com/" + fileName

	response, err := restInvokeApi(url, "GET", contentType)
	if nil != err {
		fmt.Println(err.Error())
		return
	}

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		panic("read response err")
	}

	defer func() {
		if nil != response {
			_ = response.Body.Close()
		}
	}()

	ioutil.WriteFile(fileName, body, 0644)
	reader, err := zip.OpenReader(fileName)
	if nil != err {
		fmt.Println("update failed.", err.Error())
		return
	}

	defer reader.Close()
	fmt.Printf("download %s successfully, new version is %s", fileName, newVersion)
	fmt.Println()
	fmt.Println("please unzip it to complete upgrade")

	return
}

func isNeedUpdate(currentVersion string, remoteVersion string) bool {
	curArr := strings.Split(currentVersion, config.Separator)
	remoteArr := strings.Split(remoteVersion, config.Separator)
	for index := 0; index < len(curArr); index++ {
		if curArr[index] < remoteArr[index] {
			return true
		}
	}
	return false
}

func getRemoteVersion() (version string, err error) {
	/* 这里使用的是奥丁上的cli桶，发布时这里需要修改为现网申请的桶 */
	bucketName := "cli"
	region := "br-iaas-odin1"
	fileName := "version.txt"
	url := "https://" + bucketName + config.Separator + "obs" + config.Separator + region + config.Separator + "myhuaweicloud.com/" + fileName
	method := "GET"
	contentType := "application/text"
	response, err := restInvokeApi(url, method, contentType)
	if nil != err {
		fmt.Println(err.Error())
		return
	}

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		panic("read response err")
	}

	defer func() {
		if nil != response {
			_ = response.Body.Close()
		}
	}()

	if !isSuccess(response.StatusCode) {
                util.LogError(string(body))
		fmt.Println(response.StatusCode)
		return
	}

	resultArr := strings.Split(string(body), "\n")
	//取最后一个version，最后一个version默认是最新的
	tmpVersion := resultArr[len(resultArr) - 1]
	//v3.0.2，去掉v，返回3.0.2
	version = strings.Split(tmpVersion, "v")[1]
	return
}

func checkUpdate() {
	remoteMaxVersion, err := getRemoteVersion()
	if nil != err {
		fmt.Println(err.Error())
		return
	}

	currentVersion := config.GetVersion()
	if isNeedUpdate(currentVersion, remoteMaxVersion) {
		var inputStr string
		fmt.Printf("your current version is %s\nyou will upgrade to version %s\nDo you want to continue (Y/N)\n", currentVersion, remoteMaxVersion)
		fmt.Scanln(&inputStr)
		if "Y" == inputStr {
			update(remoteMaxVersion)
		}
	} else {
		fmt.Println("this is the latest version, no need update")
	}
	return
}