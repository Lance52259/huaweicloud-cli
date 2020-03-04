package cli

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"github.com/inconshreveable/go-update"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"os"
	"runtime"
	"sort"
	"strings"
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

func rollback(oldpath, newpath string) {
	err := os.Rename(oldpath, newpath)
	if nil != err {
		return
	}
}

func decompressZipFile(fileName string, cmd string) error {
	file := util.GetCliName(cmd)

	oldFile := "." + file + ".old"
	_ = os.Remove(oldFile)
	err := os.Rename(file, oldFile)
	if nil != err {
		return err
	}

	dest := getDestFromCmd(cmd)

	_, err = meta.Unzip(fileName, dest)
	if nil != err {
		rollback(oldFile, file)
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

func downloadCli() error {
	/* 这里使用的是奥丁上的cli桶，发布时这里需要修改为现网申请的桶 */
	bucketName := "cli"
	region := "br-iaas-odin1"
	systemType, fileType, contentType := getUpdateParam()
	fileName := "huaweicloud-cli-" + systemType + "-" + "latest" + "-" + runtime.GOARCH + config.Separator + fileType
	url := "https://" + bucketName + config.Separator + "obs" + config.Separator + region + config.Separator + "myhuaweicloud.com/" + fileName

	body, err := sendUpdateRequest(url, contentType)
	if nil != err {
		return err
	}

	return ioutil.WriteFile(fileName, body, 0644)

}

func replaceCli(cmd string) (err error) {
	systemType, fileType, _ := getUpdateParam()
	fileName := "huaweicloud-cli-" + systemType + "-" + "latest" + "-" + runtime.GOARCH + config.Separator + fileType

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

func getCliRemoteVersions() (versions []string, err error) {
	/* 这里使用的是奥丁上的cli桶，发布时这里需要修改为现网申请的桶 */
	bucketName := "cli"
	region := "br-iaas-odin1"
	fileName := "version.txt"
	url := "https://" + bucketName + config.Separator + "obs" + config.Separator + region + config.Separator + "myhuaweicloud.com/" + fileName
	contentType := "application/text"

	body, err := sendUpdateRequest(url, contentType)
	if nil != err {
		return nil, err
	}

	versions = strings.Split(string(body), "\n")
	return versions, nil
}

func getRemoteVersions() (metaVersions []string, cliVersions []string, err error) {
	metaVersions, err = meta.GetRemoteVersions()
	if nil != err {
		return
	}

	cliVersions, err = getCliRemoteVersions()
	if nil != err {
		return
	}

	return metaVersions, cliVersions, nil
}

func download(cliVersion string, metaVersions []string) error {
	if 0 != len(metaVersions) {
		err := meta.DownloadFile(metaVersions)
		if nil != err {
			return err
		}
	}

	if 0 != len(cliVersion) {
		err := downloadCli()
		if nil != err {
			meta.RemoveDownloadFile(metaVersions)
			return err
		}
	}

	return nil
}

func unzipAndReplace(cmd string, cliVersion string, metaVersions []string) error {

	if 0 != len(cliVersion) {
		err := replaceCli(cmd)
		if nil != err {
			return err
		}
	}

	if 0 != len(metaVersions) {
		err := meta.UnzipMetaFiles(metaVersions)
		if nil != err {
			return err
		}
	}

	return nil

}

func upgrade(cmd string, cliVersion string, metaVersions []string) error {
	err := download(cliVersion, metaVersions)
	if nil != err {
		return err
	}

	err = unzipAndReplace(cmd, cliVersion, metaVersions)
	if nil != err {
		meta.RemoveDownloadFile(metaVersions)
		return err
	}

	return nil
}

func getCurrentVersion() (metaVersion string, cliVersion string, err error) {
	metaVersion, err = meta.GetCurrentVersion()
	if nil != err {
		return
	}

	cliVersion = config.GetVersion()

	return
}

func parseAndGetLatestVersion(versions []string) (latestVersion string) {
	sort.Strings(versions)

	tmpVersion := versions[len(versions)-1]
	latestVersion = strings.Split(tmpVersion, "v")[1]

	return latestVersion
}

func isNeedUpdate(currentMetaVer string, latestMetaVer string, currentCliVer string, latestCliVer string) bool {

	return meta.IsLargerVersionNum(latestCliVer, currentCliVer) || meta.IsLargerVersionNum(latestMetaVer, currentMetaVer)
}

func getUpgradeVersion(currentVersion, latestVersion string) string {
	upgradeVersion := latestVersion
	if latestVersion == currentVersion {
		upgradeVersion = ""
	}

	return upgradeVersion
}

func checkUpgradeParam(singleCmd []string) error {
	operation := singleCmd[1]
	description := "Update cli and metadata to the latest version."

	if util.IsHelp(singleCmd) {
		SingleCmdHelpWithoutParam(operation, description)
		return fmt.Errorf("this is help")
	}

	if len(singleCmd) != 2 {
		fmt.Println("input error")
		SingleCmdHelpWithoutParam(operation, description)
		return fmt.Errorf("param error")
	}

	return nil
}

func upgradeStatement(currentMetaVer, currentCliVer, latestMetaVer, latestCliVer string) error {
	var inputStr string
	fmt.Printf("your current metadata version is %s, cli version is %s\nyou will upgrade to metadata version %s, cli version %s\nDo you want to continue (Y/N)\n",
		currentMetaVer, currentCliVer, latestMetaVer, latestCliVer)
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

	metaVersions, cliVersions, err := getRemoteVersions()
	if nil != err {
		fmt.Println(err)
		return
	}

	currentMetaVer, currentCliVer, err := getCurrentVersion()
	if nil != err {
		fmt.Println(err)
		return
	}

	latestMetaVer := parseAndGetLatestVersion(metaVersions)
	latestCliVer := parseAndGetLatestVersion(cliVersions)

	if !isNeedUpdate(currentMetaVer, latestMetaVer, currentCliVer, latestCliVer) {
		fmt.Println("this is the latest version, no need update")
		return
	}

	err = upgradeStatement(currentMetaVer, currentCliVer, latestMetaVer, latestCliVer)
	if nil != err {
		return
	}

	metaUpgradeVersions := meta.GetUpgradeVersions(currentMetaVer, metaVersions)
	cliUpgradeVersion := getUpgradeVersion(currentCliVer, latestCliVer)

	err = upgrade(singleCmd[0], cliUpgradeVersion, metaUpgradeVersions)
	if nil != err {
		fmt.Println(err)
		return
	}

	fmt.Printf("upgrade successfully, metadata version is %s, cli version is %s\n", latestMetaVer, latestCliVer)
}