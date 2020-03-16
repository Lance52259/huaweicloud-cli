package meta

import (
	"fmt"
	"hwcloudcli/util"
	"io/ioutil"
	"os"
	"strings"
)

func SetRootPath(rootPath string) {
	if _, err := os.Stat(rootPath); os.IsNotExist(err) {
		err = os.MkdirAll(rootPath, 0755)
		if err != nil {
			panic(err)
		}
	}

	RootPath = rootPath
}

func GetRootPath() string {
	return RootPath
}

func SetMetadataPath(metadataPath string) {
	if _, err := os.Stat(metadataPath); os.IsNotExist(err) {
		err = os.MkdirAll(metadataPath, 0755)
		if err != nil {
			panic(err)
		}
	}

	MetadataPath = metadataPath
}

func GetMetadataPath() string {
	return MetadataPath
}

func SetTemplateMetaPath(templatePath string) {
	if _, err := os.Stat(templatePath); os.IsNotExist(err) {
		err = os.MkdirAll(templatePath, 0755)
		if err != nil {
			panic(err)
		}
	}

	TemplatePath = templatePath
}

func GetTemplateMetaPath() string {
	return TemplatePath
}

func SetCustomMetaPath(customPath string) {
	if _, err := os.Stat(customPath); os.IsNotExist(err) {
		err = os.MkdirAll(customPath, 0755)
		if err != nil {
			panic(err)
		}
	}

	CustomPath = customPath
}

func GetCustomMetaPath() string {
	return CustomPath
}

func SetDefaultPath() {
	if util.IsWindows() {
		SetRootPath(util.GetHomePath() + "\\.hcloud\\")
		SetMetadataPath(GetRootPath() + MetaDataName + "\\")
		SetTemplateMetaPath(GetMetadataPath() + TemplateMeta + "\\")
		SetCustomMetaPath(GetMetadataPath() + CustomMeta + "\\")
	} else {
		SetRootPath(util.GetHomePath() + "/.hcloud/")
		SetMetadataPath(GetRootPath() + MetaDataName + "/" )
		SetTemplateMetaPath(GetMetadataPath() + TemplateMeta + "/")
		SetCustomMetaPath(GetMetadataPath() + CustomMeta + "/")
	}
}

func removeTemplate() {

	/* remove api template, api list, endpoint cache file */
	templatePath, err := ioutil.ReadDir(GetTemplateMetaPath())
	if nil != err {
		fmt.Println("clear mata cache phrase1 failed, continue")
		return
	}

	for _, serviceDir := range templatePath {
		servicePath, err := ioutil.ReadDir(GetTemplateMetaPath() + serviceDir.Name())
		if nil != err {
			continue
		}

		apiPath := GetTemplateMetaPath() + serviceDir.Name() + string(os.PathSeparator)
		for _, apiFile := range servicePath {
			if !apiFile.IsDir() && strings.HasSuffix(apiFile.Name(), ".yaml") {
				_ = os.Remove(apiPath + apiFile.Name())
			}

			if !apiFile.IsDir() && ApiListFile == apiFile.Name() {
				_ = os.Remove(apiPath + ApiListFile)
			}

			if !apiFile.IsDir() && EndpointFile == apiFile.Name() {
				_ = os.Remove(apiPath + EndpointFile)
			}
		}
	}

	return
}

func removeSystemCache() {

	/* remove service list cache file */
	metaPath, err := ioutil.ReadDir(GetMetadataPath())
	if nil != err {
		fmt.Println("clear mata cache phrase2 failed, continue")
		return
	}

	for _, subMeta := range metaPath {
		if !subMeta.IsDir() && ServiceListFile == subMeta.Name() {
			_ = os.Remove(GetMetadataPath() + ServiceListFile)
		}
	}
}

func ClearMeta() {

	removeTemplate()
	removeSystemCache()

	fmt.Println("clear meta cache finish")

	return
}