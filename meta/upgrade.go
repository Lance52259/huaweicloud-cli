package meta

import (
	"archive/zip"
	"fmt"
	"hwcloudcli/cli"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	updateServerHost = "http://mds.inhuawei.com:8080/"
)

var (
	baseVersion = time.Unix(1, 1) //it should be a const, but golang DOES NOT support struct const.
)

func cleanSessionData() {
	// clean the session data
	for k := range config.Session {
		delete(config.Session, k)
	}
	cli.Logout(true)
}

func checkMetadata(version util.JsonObject) (existed bool) {
	// check the metadata
	existed = false
	s := version["upgraded_at"]
	if s != nil {
		current, err := time.Parse(time.RFC3339, s.(string))
		// Every three days, check the new version
		if err == nil && current.After(time.Now().Add(-72 * time.Hour)) {
			existed = true
		}
	}

	return
}

func isExpired() (expired bool) {
	expired = true
	config.Init()
	s := config.Session["expire_at"]
	if s != nil {
		t, err := time.Parse(time.RFC3339, s.(string))
		if err == nil && t.After(time.Now()) {
			expired = false
		}
	}

	return
}

func CheckUpgrade() {
	existed := false
	current := baseVersion
	config.SessionFile = config.GetRootPath() + ".session.json"

	version := util.LoadJson(config.GetRootPath() + ".version.json")
	if version != nil {
		_, ok := version["resourceName"]
		if ok {
			existed = true
		}
	}

	expired := true
	if existed {
        expired = isExpired()
		if expired {
			cleanSessionData()
			existed = checkMetadata(version)
		}
	}

	//the first time or
	if !existed {
		upgrade(current)
	}
}

func downloadFile(filepath string, url string) error {

	// Get the data
	resp, err := http.Get(url)
	if err != nil {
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

func unzip(src string, dest string) ([]string, error) {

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

func updateLocal() {
	v := make(util.JsonObject)
	v["MetaDataName"] = config.MetaDataName
	v["updated_at"] = time.Now().Format(time.RFC3339)
	_ = os.MkdirAll(config.GetRootPath(), os.ModePerm)
	_ = ioutil.WriteFile(config.GetRootPath()+".version.json", []byte(util.EncodePretty(v)), 0600)

	//Reload the config files.
	config.Global = nil
	config.Init()
}

func downloadAndUnzip(fileName string) error {
	// Download Latest Version
	err := downloadFile(config.GetRootPath() + fileName + ".zip", updateServerHost + fileName + ".zip")
	if err != nil {
		if config.IsDebug() {
			log.Println("Get Latest version resource failed, ", err)
		}
		return err
	}

	targetFolder := config.GetRootPath() + fileName + string(os.PathSeparator)
	_, err = unzip(config.GetRootPath() + fileName +".zip", targetFolder)
	if err != nil {
		if config.IsDebug() {
			log.Println("Get Latest version resource , unzip failed, ", err)
		}
		return err
	}

	return nil
}

func upgrade(current time.Time) (upgraded bool) {
	upgraded = false

	// HTTP Get current Version Number
	// docker run -dit -p 8080:80 -v "$PWD":/usr/local/apache2/htdocs/ httpd:2.4
	resp, err := http.Get(updateServerHost + "version.json")
	if err != nil || resp.StatusCode > 300 {
		if err != nil && config.IsDebug() {
			log.Println("Get Latest version failed, ", err)
		}

		if current == baseVersion {
			//the first time failed, should set default value
			updateLocal()
		}
		return
	}
	defer func() { _ = resp.Body.Close() }()

	data, _ := ioutil.ReadAll(resp.Body)

	/*  the template of version.json
		{
	        "updated_at": "1985-04-12T23:20:50.52Z",
	        "version":   "1.0.1"
		}
	*/
	// log.Println(string(data))
	// Check Local Version Number
	version, err := util.ByteToObject(data)
	if err != nil {
		if config.IsDebug() {
			log.Println("Get Latest version failed, ", "bad version information from server:", err.Error())
		}
		return
	}
	s, _ := version["updated_at"]
	if s != nil {
		t, _ := time.Parse(time.RFC3339, s.(string))
		if t.Before(current) {
			updateLocal()
			return
		}
	}

	fileName := version["MetaDataName"].(string)
	if err = downloadAndUnzip(fileName); nil != err {
		return
	}

	// Upgrade local (Save Version into .version.json file
	config.MetaDataName = fileName
	config.SetMetadataPath(config.GetRootPath() + fileName + string(os.PathSeparator))

	upgraded = true
	updateLocal()

	return
}
