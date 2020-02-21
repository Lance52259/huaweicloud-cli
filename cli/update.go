package cli

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"github.com/inconshreveable/go-update"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"os"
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

func getNewCliFileFromZip (reader *zip.ReadCloser, file string, fileMode os.FileMode) error {
	for _, rf := range reader.File {
		r, err := rf.Open()
		if nil != err {
			return err
		}

		var opt update.Options
		opt.TargetPath = file
		opt.TargetMode = fileMode

		err = update.Apply(r, opt)
		e := r.Close()
		if nil != err || nil != e {
			return err
		}
	}

	return nil
}

func getFileMode(file string) os.FileMode {
	fileInfo, err := os.Stat(file)
	if nil != err {
		return os.FileMode(0755)
	}

	return fileInfo.Mode()
}

func decompressZipFile(fileName string, file string) error {
	fileMode := getFileMode(file)
	reader, err := zip.OpenReader(fileName)
	if nil != err {
		return err
	}

	defer func() {
		err := reader.Close()
		if nil != err {
			fmt.Println(err)
		}
	}()

	err = getNewCliFileFromZip(reader, file, fileMode)
	if nil != err {
		return err
	}

	return nil
}

func getNewCliFileFromGzip(gr *gzip.Reader, fileMode os.FileMode, file string) error {
	var opt update.Options
	opt.TargetPath = file
	opt.TargetMode = fileMode

	tr := tar.NewReader(gr)
	for {
		_, err := tr.Next()
		if nil != err && io.EOF == err {
			break
		} else if nil != err {
			return err
		}

		err = update.Apply(tr, opt)
		if nil != err {
			return err
		}
	}

	return nil
}

func decompressGzipFile(fileName string, file string) error {
	fileMode := getFileMode(file)

	srcFile, err := os.Open(fileName)
	if nil != err {
		return err
	}
	defer func() {
		if err := srcFile.Close(); nil != err {
			fmt.Println(err)
		}
	}()

	gr, err := gzip.NewReader(srcFile)
	if nil != err {
		return err
	}
	defer func() {
		if err := gr.Close(); nil != err {
			fmt.Println(err)
		}
	}()

	err = getNewCliFileFromGzip(gr, fileMode, file)
	if nil != err {
		return err
	}

	return nil
}

func upgrade(newVersion string, cliName string) {
	/* 这里使用的是奥丁上的cli桶，发布时这里需要修改为现网申请的桶 */
	bucketName := "cli"
	region := "br-iaas-odin1"
	systemStr, typeStr, contentType := getUpdateParam()
	fileName := "huaweicloud-cli-" + systemStr + "-" + "latest" + "-" + runtime.GOARCH + config.Separator + typeStr
	url := "https://" + bucketName + config.Separator + "obs" + config.Separator + region + config.Separator + "myhuaweicloud.com/" + fileName

	body, err := sendUpdateRequest(url, contentType)
	if nil != err {
		fmt.Println(err.Error())
		return
	}

	err = ioutil.WriteFile(fileName, body, 0644)
	if nil == err {
		if "zip" == typeStr {
			err = decompressZipFile(fileName, cliName)
		} else if "tgz" == typeStr {
			err = decompressGzipFile(fileName, cliName)
		} else {
			err = fmt.Errorf("unsupport format")
		}
	}

	/* 删除压缩包 */
	_ = os.Remove(fileName)
	if nil != err {
		fmt.Println("upgrade cli failed", err.Error())
		return
	} else {
		fmt.Println("upgrade cli successfully, new version is", newVersion)
		return
	}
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

func sendUpdateRequest(url string, contentType string) ([]byte, error) {
	response, err := restInvokeApi(url, "GET", contentType)
	if nil != err {
		fmt.Println(err.Error())
		return nil, err
	}

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		panic("read response err")
		return nil, err
	}

	defer func() {
		if nil != response {
			_ = response.Body.Close()
		}
	}()

	if !isSuccess(response.StatusCode) {
		util.LogError(string(body))
		fmt.Println(response.StatusCode)
		return nil, fmt.Errorf("send update request failed")
	}

    return body, nil
}

func getRemoteVersion() (version string, err error) {
	/* 这里使用的是奥丁上的cli桶，发布时这里需要修改为现网申请的桶 */
	bucketName := "cli"
	region := "br-iaas-odin1"
	fileName := "version.txt"
	url := "https://" + bucketName + config.Separator + "obs" + config.Separator + region + config.Separator + "myhuaweicloud.com/" + fileName
	contentType := "application/text"

	body, err := sendUpdateRequest(url, contentType)
	if nil != err {
		return "", err
	}

	resultArr := strings.Split(string(body), "\n")
	//取最后一个version，最后一个version默认是最新的
	tmpVersion := resultArr[len(resultArr) - 1]
	//v3.0.2，去掉v，返回3.0.2
	version = strings.Split(tmpVersion, "v")[1]
	return
}

func checkUpdate(singleCmd []string) {
	operation := singleCmd[1]
	description := "Update cli to the latest version."

	if util.IsHelp(singleCmd) {
		SingleCmdHelpWithoutParam(operation, description)
		return
	}

	if len(singleCmd) != 2 {
		fmt.Println("input error")
		SingleCmdHelpWithoutParam(operation, description)
		return
	}

	remoteMaxVersion, err := getRemoteVersion()
	if nil != err {
		fmt.Println(err)
		return
	}

	currentVersion := config.GetVersion()
	if !isNeedUpdate(currentVersion, remoteMaxVersion) {
		fmt.Println("this is the latest version, no need update")
		return
	}

	var inputStr string
	fmt.Printf("your current version is %s\nyou will upgrade to version %s\nDo you want to continue (Y/N)\n", currentVersion, remoteMaxVersion)
	_, err = fmt.Scanln(&inputStr)
	if nil != err {
		fmt.Println(err)
		return
	}

	if "Y" == inputStr {
		upgrade(remoteMaxVersion, util.GetCliName(singleCmd[0]))
	}

}