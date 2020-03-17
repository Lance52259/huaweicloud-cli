package meta

import (
	"fmt"
	"hwcloudcli/util"
	"io/ioutil"
	"net/http"
	"os"
	"strings"
	"time"
)

func SetRootPath(rootPath string) {
	util.MakeDirIfNotExist(rootPath)
	RootPath = rootPath
}

func GetRootPath() string {
	return RootPath
}

func SetMetadataPath(metadataPath string) {
	util.MakeDirIfNotExist(metadataPath)
	MetadataPath = metadataPath
}

func GetMetadataPath() string {
	return MetadataPath
}

func SetTemplateMetaPath(templatePath string) {
	util.MakeDirIfNotExist(templatePath)

	TemplatePath = templatePath
}

func GetTemplateMetaPath() string {
	return TemplatePath
}

func SetCustomMetaPath(customPath string) {
	util.MakeDirIfNotExist(customPath)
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

func GetServiceOperations(service string) []string {

	sep := util.GetSeparator()
	servicePath := GetTemplateMetaPath() + service + sep
	fileName := servicePath + "apis.json"

	localOperations, isExpired, err := GetServicesOrOperationsFromLocal(fileName)
	if nil == err && !isExpired {
		return localOperations
	}

    util.MakeDirIfNotExist(servicePath)

	remoteOperations, err := getOperationsFromRemote(fileName, service)
	if nil == err {
		return remoteOperations
	}

	if isExpired {
		UpdateExpiredTime(service, FC_HELP)
		return localOperations
	}

	return nil
}

func getServicesFromRemote(fileName string) ([]string, error) {

	url := "https://apiexplorer.developer.huaweicloud.com/v1/product"
	response, err := http.Get(url)
	if nil != err {
		return nil, err
	}

	var services []string
	var jsonMap = make(map[string]interface{})
	err = parseResponseBody(response, jsonMap)
	if nil != err {
		return nil, err
	}

	if resultArr, ok := jsonMap["result"].([]interface{}); ok {
		for i := 0; i < len(resultArr); i++ {
			if resultMap, ok := resultArr[i].(map[string]interface{}); ok {
				services = parseServices(resultMap, services)
			}
		}
	}

	serviceList := ItemList{}
	serviceList.UpdateTime = time.Now().Unix()
	serviceList.Items = services
	writeLocalCache(fileName, serviceList)
	return services, nil
}

func GetAllService() (services []string) {
	fileName := GetMetadataPath() + "services.json"
	isExpired := false
	fc := &FileCache {
		fcType : FC_HELP,
		filename: fileName,
	}

	err := fc.load()
	if nil == err {
		if itemList, ok := fc.data.(ItemList); ok {
			services = itemList.Items
		}

		isExpired = fc.isExpired()
		if nil == err && !isExpired {
			return services
		}
	}

	remoteServices, err := getServicesFromRemote(fileName)
	if nil == err {
		return remoteServices
	}

	if isExpired {
		_ = fc.updateTime()
		return services
	}

	return nil
}