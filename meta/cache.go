package meta

import (
	"encoding/json"
	"fmt"
	"gopkg.in/yaml.v2"
	"hwcloudcli/util"
	"io/ioutil"
	"os"
	"time"
)

type CacheType string

const (
	FC_HELP CacheType = "FC_HELP"
	FC_API  CacheType = "FC_API"
	FC_HOST CacheType = "FC_HOST"
)

type FileCache struct {
	FcType     CacheType
	filename   string
	dataByte   []byte
	Data       interface{}
	LoadFlag   bool
	expireTime int64
}

func NewFileCache(fcType CacheType, filename string) *FileCache {
	return &FileCache{
		FcType:   fcType,
		filename: filename,
	}
}

/*
  if load failed, you need get meta remote
*/
func (fc *FileCache) load() error {

	dataByte, err := util.ReadFileWithLock(fc.filename)
	if nil != err {
		return fmt.Errorf("load cache failed")
	}

	if FC_HELP == fc.FcType {
		tempItem := ItemList{}
		err := json.Unmarshal(dataByte, &tempItem)
		if nil != err {
			return fmt.Errorf("load help cache failed")
		}

		fc.Data = &tempItem
		fc.expireTime = tempItem.UpdateTime
	} else if FC_API == fc.FcType {
		tempApi := ApiDefinition{}
		err := yaml.Unmarshal(dataByte, &tempApi)
		if nil != err {
			return fmt.Errorf("load template cache failed")
		}

		fc.Data = &tempApi
		fc.expireTime = tempApi.UpdateTime
	} else if FC_HOST == fc.FcType {
		tempHost := ServiceInfo{}
		err := json.Unmarshal(dataByte, &tempHost)
		if nil != err {
			return fmt.Errorf("load endpoint cache failed")
		}

		fc.Data = &tempHost
		fc.expireTime = tempHost.UpdateTime
	} else {
		panic("unknown cache type")
	}

	fc.dataByte = dataByte
	fc.LoadFlag = true
	return nil
}

func (fc *FileCache) UpdateTime() error {

	var dataByte []byte
	var err error

	if !fc.LoadFlag {
		return fmt.Errorf("load cache first")
	}

	if FC_HELP == fc.FcType {
		if tempItem, ok := fc.Data.(*ItemList); ok {
			tempItem.UpdateTime = time.Now().Unix()
			dataByte, err = json.MarshalIndent(tempItem, "", "\t")
			if nil != err {
				return fmt.Errorf("udpate help cache time failed")
			}
		}
	} else if FC_API == fc.FcType {
		if tempAPI, ok := fc.Data.(*ApiDefinition); ok {
			tempAPI.UpdateTime = time.Now().Unix()
			dataByte, err = yaml.Marshal(tempAPI)
			if nil != err {
				return fmt.Errorf("udpate template cache time failed")
			}
		}
	} else if FC_HOST == fc.FcType {
		if tempHost, ok := fc.Data.(*ServiceInfo); ok {
			tempHost.UpdateTime = time.Now().Unix()
			dataByte, err = json.MarshalIndent(tempHost, "", "\t")
			if nil != err {
				return fmt.Errorf("udpate endpoint cache time failed")
			}
		}
	}

	err = util.WriteFileWithLock(fc.filename, dataByte)
	if nil != err {
		return fmt.Errorf("udpate cache time failed")
	}

	return nil
}

func (fc *FileCache) IsExpired() bool {

	if FC_HELP == fc.FcType {
		if fc.expireTime+HelpInfoListExpireTime > time.Now().Unix() {
			return false
		}
	} else if FC_API == fc.FcType {
		if fc.expireTime+TemplateExpireTime > time.Now().Unix() {
			return false
		}
	} else if FC_HOST == fc.FcType {
		if fc.expireTime+EndpointExpireTime > time.Now().Unix() {
			return false
		}
	} else {
		panic("unknown cache type")
	}

	return true
}

func (fc *FileCache) SetCacheData(data interface{}) bool {

	fc.Data = data
	fc.LoadFlag = true

	return true
}

func GetEndpointCache(service string) (*FileCache, error) {

	endpointPath := GetTemplateMetaPath() + service + string(os.PathSeparator) + EndpointFile
	endpointCache := NewFileCache(FC_HOST, endpointPath)
	err := endpointCache.load()
	if nil != err {
		return nil, err
	}

	return endpointCache, nil
}

func GetTemplateCache(service, operation string) (*FileCache, error) {

	templatePath := GetTemplateMetaPath() + service + string(os.PathSeparator) + operation + ".yaml"
	templateCache := NewFileCache(FC_API, templatePath)
	err := templateCache.load()
	if nil != err {
		return nil, err
	}

	return templateCache, nil
}

func GetServicesOrOperationsFromLocal(fileName string) (services []string, isExpired bool, err error) {
	isExpired = false
	fc := &FileCache{
		FcType:   FC_HELP,
		filename: fileName,
	}

	err = fc.load()
	if nil != err {
		return
	}

	if itemList, ok := fc.Data.(*ItemList); ok {
		services = itemList.Items
	}

	isExpired = fc.IsExpired()

	return
}

func GetOperationDetailFromLocal(fileName string, fcType CacheType) (apiDef *ApiDefinition, isExpired bool, err error) {
	isExpired = false
	fc := &FileCache{
		FcType:   fcType,
		filename: fileName,
	}

	err = fc.load()
	if nil != err {
		return
	}

	if tempApi, ok := fc.Data.(ApiDefinition); ok {
		apiDef = &tempApi
	}

	isExpired = fc.IsExpired()

	return
}

func UpdateExpiredTime(fileName string, fileType CacheType) {

	fc := &FileCache{
		FcType:   fileType,
		filename: fileName,
	}

	err := fc.load()
	if nil != err {
		fmt.Println(err)
		return
	}

	err = fc.UpdateTime()
	if nil != err {
		fmt.Println(err)
		return
	}
}

func WriteLocalCache(fileName string, item ItemList) {
	dataByte, err := json.MarshalIndent(&item, "", "\t")
	if nil != err {
		fmt.Println(err)
		return
	}

	err = util.WriteFileWithLock(fileName, dataByte)
	if nil != err {
		fmt.Println(err)
		return
	}
}

func WriteApiDetail(fileName string, cli *ApiDefinition) {
	str, err := yaml.Marshal(cli)
	if nil != err {
		fmt.Println(err)
		return
	}

	err = ioutil.WriteFile(fileName, str, 0644)
	if nil != err {
		fmt.Println(err)
		return
	}
}
