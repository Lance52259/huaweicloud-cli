package meta

import (
	"archive/zip"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	updateServerHost = "https://climetarepository.obs.br-iaas-odin1.myhuaweicloud.com/"
)

var (
	baseVersion = time.Unix(1, 1) //it should be a const, but golang DOES NOT support struct const.
)

func PrintMetaVersion() {
	versionMap := util.LoadJson(GetRootPath() + ".version.json")
	if versionMap != nil {
		version, ok := versionMap["version"].(string)
		if ok {
			fmt.Println("huaweicloud cli metadata version", version)
		}
	}
}

func download(filepath string, url string) error {
	// Get the data
	resp, err := sendHttpRequest(url)
	if nil != err {
		return err
	}

	defer func() { _ = resp.Body.Close() }()

	// Create the file
	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()

	// Write the body to file
	_, err = io.Copy(out, resp.Body)
	return err
}

func RemoveDownloadFile(versions []string) {
	for index := 0; index < len(versions); index++ {
		version := versions[index]

		fileName := "huaweicloud-cli-metadata-" + version[1:]
		_ = os.Remove(GetRootPath() + fileName + ".zip")
	}
}

func DownloadFile(versions []string) error {
	for index := 0; index < len(versions); index++ {
		version := versions[index]

		fileName := "huaweicloud-cli-metadata-" + version[1:]
		err := download(GetRootPath() + fileName + ".zip", updateServerHost + fileName +".zip")
		if nil != err {
			RemoveDownloadFile(versions[:index])
			return err
		}
	}

	return nil
}

func sendHttpRequest(url string) (*http.Response, error) {

	request, err := http.NewRequest(strings.ToUpper("GET"), url, nil)
	if nil != err {
		return nil, err
	}

	request.URL.Scheme = "https"
	request.Header.Add("User-Agent", fmt.Sprintf("HCloud/1.0 ( %s, %s )", runtime.GOOS, runtime.GOARCH))
	request.Header.Add("content-type", "application/text")

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	return client.Do(request)
}

func makeFile(f *zip.File, fpath string, rc io.ReadCloser) (err error) {
	if f.FileInfo().IsDir() {
		// Make Folder
		_ = os.MkdirAll(fpath, os.ModePerm)

	} else {
		// Make File
		if err = os.MkdirAll(filepath.Dir(fpath), os.ModePerm); err != nil {
			return err
		}

		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}

		_, err = io.Copy(outFile, rc)

		// Close the file without defer to close before next iteration of loop
		_ = outFile.Close()

		if err != nil {
			return err
		}

	}

	return nil
}

func Unzip(src string, dest string) ([]string, error) {

	var filenames []string

	r, err := zip.OpenReader(src)
	if err != nil {
		return filenames, err
	}
	defer func() { _ = r.Close() }()

	for _, f := range r.File {

		rc, err := f.Open()
		if err != nil {
			return filenames, err
		}
		defer func() { _ = rc.Close() }()

		// Store filename/path for returning and using later on
		fpath := filepath.Join(dest, f.Name)

		// Check for ZipSlip. More Info: http://bit.ly/2MsjAWE
		if !strings.HasPrefix(fpath, filepath.Clean(dest)+string(os.PathSeparator)) {
			return filenames, fmt.Errorf("%s: illegal file path", fpath)
		}

		filenames = append(filenames, fpath)
		if err = makeFile(f, fpath, rc); nil != err {
			return filenames, err
		}

	}
	return filenames, nil
}

func updateLocalMetaVersion(version string) error {
	v := make(util.JsonObject)
	v["upgraded_at"] = time.Now().Format(time.RFC3339)
	v["version"] = version

	_ = os.MkdirAll(GetRootPath(), os.ModePerm)
	vBytes, err := json.MarshalIndent(v, "", "\t")
	if nil != err {
		return err
	}

	_ = ioutil.WriteFile(GetRootPath()+".version.json", vBytes, 0600)

	return nil
}

func UnzipMetaFiles(versions []string) error {
	sort.Strings(versions)
	err := updateLocalMetaVersion(versions[len(versions)-1][1:])
	if nil != err {
		RemoveDownloadFile(versions)
		return err
	}

	for index := 0; index < len(versions); index++ {
		fileName := "huaweicloud-cli-metadata-" + versions[index][1:]
		_, err := Unzip(GetRootPath()+ fileName +".zip", GetMetadataPath())
		if err != nil {
			//removeAllUnzipFiles(versions[:index])
			return err
		}

		_ = os.Remove(GetRootPath()+ fileName +".zip")
	}

	return nil
}

func GetRemoteVersions() (metaVersions []string, err error) {
	url := updateServerHost + "version.txt"


	response, err := sendHttpRequest(url)
	if nil != err {
		return nil , err
	}

	data, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()

	tmpVersions := strings.Split(string(data), "\n")
	for index := 0; index < len(tmpVersions); index++ {
		version := strings.Split(tmpVersions[index], "\r")[0]
		metaVersions = append(metaVersions, version)
	}

	return
}

func GetCurrentVersion() (version string, err error) {
	versionMap := util.LoadJson(GetRootPath() + ".version.json")
	if versionMap != nil {
		version, ok := versionMap["version"].(string)
		if ok {
           return version, nil
		}
	}

	return "" , nil
}

func IsLargerVersionNum(newVersion, oldVersion string) bool {
	sep := "."
	newVersionArr := strings.Split(newVersion, sep)
	oldVersionArr := strings.Split(oldVersion, sep)

	length := len(oldVersionArr)
	if length > len(newVersionArr) {
		length = len(newVersionArr)
	}

	for index := 0; index < length; index++ {
		 if newVersionArr[index] > oldVersionArr[index] {
		 	return true
		 } else if newVersionArr[index] == oldVersionArr[index] {
		 	continue
		 } else {
		 	return false
		 }
	}

	return false
}

func GetUpgradeVersions(currentVersion string, allVersions []string) []string {
	sort.Strings(allVersions)
	for index := 0; index < len(allVersions); index++ {
		 tmpVersion := strings.Split(allVersions[index], "v")
		 if IsLargerVersionNum(tmpVersion[1], currentVersion) {
		 	return allVersions[index:]
		 }
	}

	return nil
}
