package cli

import (
	"../config"
	"../util"
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"runtime"
	"strings"
)

const (
	OLD = "old."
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

func updateRollBack(oldFile string, file string) {
	_ = os.Rename(oldFile, file)
}

func getNewCliFileFromZip (reader *zip.ReadCloser, oldFile string, file string, fileMode os.FileMode) error {
	for _, rf := range reader.File {
		r, err := rf.Open()
		if nil != err {
			updateRollBack(oldFile, file)
			return err
		}
		defer r.Close()

		w, err := os.Create(file)
		if nil != err {
			updateRollBack(oldFile, file)
			return err
		}
		defer w.Close()

		_, err = io.Copy(w, r)
		if nil != err {
			updateRollBack(oldFile, file)
			return err
		}

		w.Chmod(fileMode)
		w.Close()
		r.Close()

		err = os.Remove(oldFile)
		if nil != err {
			//window下删除不掉，后面尝试隐藏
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
	defer reader.Close()

	oldFile := OLD + file
	err = os.Rename(file, oldFile)
	if nil != err {
		return err
	}

	err = getNewCliFileFromZip(reader, oldFile, file, fileMode)
	if nil != err {
		return err
	}

	reader.Close()
	return nil
}

func getNewCliFileFromGzip(gr *gzip.Reader, fileMode os.FileMode) error {
	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if nil != err {
			if io.EOF == err {
				break
			} else {
				return err
			}
		}

		f, err := os.Create(hdr.Name)
		if nil != err {
			return err
		}
		defer f.Close()

		_, err = io.Copy(f, tr)
		if nil != err {
			return err
		}
		f.Chmod(fileMode)
		f.Close()
	}

	return nil
}

func decompressGzipFile(fileName string, file string) error {
	fileMode := getFileMode(file)
	oldFile := OLD + file
	err := os.Rename(file, oldFile)
	if nil != err {
		return err
	}

	srcFile, err := os.Open(fileName)
	if nil != err {
		return err
	}
	defer srcFile.Close()

	gr, err := gzip.NewReader(srcFile)
	if nil != err {
		return err
	}
	defer gr.Close()

	err = getNewCliFileFromGzip(gr, fileMode)
	if nil != err {
		return err
	}

	gr.Close()
	srcFile.Close()
	_ = os.Remove(oldFile)

	return nil
}

func update(newVersion string, cliName string) {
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

	err = ioutil.WriteFile(fileName, body, 0644)
	if "zip" == typeStr {
		err = decompressZipFile(fileName, cliName)
	} else if "tgz" == typeStr {
		err = decompressGzipFile(fileName, cliName)
	} else {
		err = fmt.Errorf("unsupport format")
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

func checkUpdate(cmd string) {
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
			update(remoteMaxVersion, util.GetCliName(cmd))
		}
	} else {
		fmt.Println("this is the latest version, no need update")
	}
	return
}

func RemoveOldFile(cmd []string) {
	var sep string

	dir, err := os.Getwd()
	if nil !=  err {
		util.LogError(err.Error())
		return
	}

	cliName := util.GetCliName(cmd[0])
	if util.IsWindows() {
		sep = "\\"
	} else {
		sep = "/"
	}

	fileName := dir + sep + OLD + cliName
	_ = os.Remove(fileName)
}