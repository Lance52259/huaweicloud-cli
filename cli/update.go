package cli

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/inconshreveable/go-update"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"os"
	"runtime"
	"sort"
	"strings"
)

const (
	updateServerHost = "https://obs.cn-north-6.myhuaweicloud.com/cn-north-6-hdn-hwcloudcli/cli/"
)

func getUpdateParam() (systemType string, fileType string, contentType string) {
	if util.IsWindows() {
		systemType = "windows"
		fileType = "zip"
		contentType = "application/zip"
	} else if util.IsMacOS() {
		systemType = "mac"
		fileType = "tgz"
		contentType = "application/gzip"
	} else {
		systemType = "linux"
		fileType = "tgz"
		contentType = "application/gzip"
	}
	return
}

func getFileMode(file string) os.FileMode {
	fileInfo, err := os.Stat(file)
	if nil != err {
		return os.FileMode(0755)
	}

	return fileInfo.Mode()
}

func getDestFromCmd(cmd string) string {
	var sep string
	var dest string

	if util.IsWindows() {
		sep = "\\"
	} else {
		sep = "/"
	}

	tmpArr := strings.Split(cmd, sep)

	for index := 0; index < len(tmpArr)-1; index++ {
		dest += tmpArr[index] + sep
	}

	return dest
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

func decompressZipFile(zipFileName string, file string) error {
	fileMode := getFileMode(file)
	reader, err := zip.OpenReader(zipFileName)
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

func decompressGzipFile(fileName string, cmd string) error {
	file := util.GetCliName(cmd)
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

func sendUpdateRequest(url string, contentType string) ([]byte, error) {
	response, err := restInvokeApi(url, "GET", contentType)
	if nil != err {
		fmt.Println(err)
		return nil, err
	}

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	defer func() {
		if nil != response {
			_ = response.Body.Close()
		}
	}()

	if !isSuccess(response.StatusCode) {
		fmt.Println(response.StatusCode)
		return nil, fmt.Errorf("send update request failed")
	}

    return body, nil
}

func getCliRemoteVersions() (version string, err error) {
	contentType := "application/text"

	url := updateServerHost + "version.txt"
	body, err := sendUpdateRequest(url, contentType)
	if nil != err {
		return "", err
	}

	versions := strings.Split(string(body), "\n")
	sort.Strings(versions)

	tmpVersion := versions[len(versions)-1]
	return strings.Split(tmpVersion, "v")[1], nil
}

func getShaValue(url, contentType string) (string, error) {
	body, err := sendUpdateRequest(url, contentType)
	if nil != err {
		return "", err
	}

	return strings.Split(string(body), " ")[0], nil
}

func calShaValue(body []byte) (string, error) {
	h := sha256.New()
	_, err := h.Write(body)
	if nil != err {
		return "", err
	}
	calValue := hex.EncodeToString(h.Sum(nil))

	return calValue, nil
}

func checkShaValue(body []byte, url string) error {
	shaValue, err := getShaValue(url, "application/json")
	if nil != err {
		return err
	}

	calValue, err := calShaValue(body)
	if nil != err {
		return err
	}

	if calValue != shaValue {
		return fmt.Errorf("sha256 verification failed")
	}

    return nil
}

func upgrade(cmd string) (err error) {
	systemType, fileType, contentType := getUpdateParam()
	fileName := "huaweicloud-cli-" + systemType + "-" + runtime.GOARCH + config.Separator + fileType
	url := updateServerHost + "latest/" + fileName

	body, err := sendUpdateRequest(url, contentType)
	if nil != err {
		fmt.Println(err.Error())
		return
	}

	err = checkShaValue(body, url + ".sha256")
	if nil != err {
		return err
	}

	err = ioutil.WriteFile(fileName, body, 0644)
	if nil != err {
		return err
	}

	if "zip" == fileType {
		err = decompressZipFile(fileName, cmd)
	} else if "tgz" == fileType {
		err = decompressGzipFile(fileName, cmd)
	} else {
		err = fmt.Errorf("unsupport format")
	}

	/* 删除压缩包 */
	_ = os.Remove(fileName)
	if nil != err {
		return err
	} else {
		return nil
	}

	return nil
}

func isNeedUpdate(currentCliVer string, latestCliVer string) bool {

	return strings.Compare(latestCliVer, currentCliVer) > 0
}

func checkUpgradeParam(singleCmd []string) error {
	operation := singleCmd[1]
	description := "Update cli to the latest version."

	if util.IsHelp(singleCmd) {
		config.SingleCmdHelpWithoutParam(operation, description)
		return fmt.Errorf("this is help")
	}

	if len(singleCmd) != 2 {
		fmt.Println("input error")
		config.SingleCmdHelpWithoutParam(operation, description)
		return fmt.Errorf("param error")
	}

	return nil
}

func upgradeStatement(currentCliVersion, latestCliVersion string) error {
	var inputStr string
	fmt.Printf("your current cli version is %s, you will upgrade to version %s, Do you want to continue (Y/N)\n",
		currentCliVersion, latestCliVersion)
	_, err := fmt.Scanln(&inputStr)
	if nil != err {
		fmt.Println(err)
		return err
	}

	if "Y" == inputStr {
		return nil
	}

	return fmt.Errorf("user does not agree to upgrade")
}

func checkUpgrade(singleCmd []string) {

	err := checkUpgradeParam(singleCmd)
	if nil != err {
		return
	}

	latestCliVersion, err := getCliRemoteVersions()
	if nil != err {
		fmt.Println(err)
		return
	}

	currentCliVersion := config.GetVersion()
	if !isNeedUpdate(currentCliVersion, latestCliVersion) {
		fmt.Println("this is the latest version, no need update")
		return
	}

	err = upgradeStatement(currentCliVersion, latestCliVersion)
	if nil != err {
		return
	}

	err = upgrade(singleCmd[0])
	if nil != err {
		fmt.Println("upgrade cli failed", err.Error())
		return
	}

	fmt.Printf("upgrade successfully, cli version is %s\n", latestCliVersion)
}