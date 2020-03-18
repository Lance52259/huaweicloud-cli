package meta

import (
	"encoding/json"
	"fmt"
	"gopkg.in/yaml.v2"
	"hwcloudcli/util"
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
	fcType      CacheType
	filename   string
	dataByte   []byte
	data       interface{}
	loadFlag   bool
	expireTime int64
}

func NewFileCache(fcType CacheType, filename string) *FileCache {
	return &FileCache {
		fcType : fcType,
		filename     : filename,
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

	if FC_HELP == fc.fcType {
		tempItem := ItemList{}
		err := json.Unmarshal(dataByte, &tempItem)
		if nil != err {
			return fmt.Errorf("load help cache failed")
		}

		fc.data = tempItem
		fc.expireTime = tempItem.UpdateTime
	} else if FC_API == fc.fcType {
		tempApi := ApiDefinition{}
		err := yaml.Unmarshal(dataByte, &tempApi)
		if nil != err {
			return fmt.Errorf("load template cache failed")
		}

		fc.data = tempApi
		fc.expireTime = tempApi.UpdateTime
	} else if FC_HOST == fc.fcType {
		tempHost := ServiceInfo{}
		err := json.Unmarshal(dataByte, &tempHost)
		if nil != err {
			return fmt.Errorf("load endpoint cache failed")
		}

		fc.data = tempHost
		fc.expireTime = tempHost.UpdateTime
	} else {
		panic("unknown cache type")
	}

	fc.dataByte = dataByte
	fc.loadFlag = true
	return nil
}

func (fc *FileCache) updateTime() error {

	var dataByte []byte
	var err error

	if !fc.loadFlag {
		return fmt.Errorf("load cache first")
	}

	if FC_HELP == fc.fcType {
		if tempItem, ok := fc.data.(ItemList); ok {
			tempItem.UpdateTime = time.Now().Unix()
			dataByte, err = json.MarshalIndent(&tempItem, "", "\t")
			if nil != err {
				return fmt.Errorf("udpate help cache time failed")
			}
		}
	} else if FC_API == fc.fcType {
		if tempAPI, ok := fc.data.(ApiDefinition); ok {
			tempAPI.UpdateTime = time.Now().Unix()
			dataByte, err = yaml.Marshal(&tempAPI)
			if nil != err {
				return fmt.Errorf("udpate template cache time failed")
			}
		}
	} else if FC_HOST == fc.fcType {
		if tempHost, ok := fc.data.(ServiceInfo); ok {
			tempHost.UpdateTime = time.Now().Unix()
			dataByte, err = json.MarshalIndent(&tempHost, "", "\t")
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

func (fc *FileCache) isExpired() bool {

	if FC_HELP == fc.fcType {
		if fc.expireTime + HelpInfoListExpireTime > time.Now().Unix() {
			return false
		}
	} else if FC_API == fc.fcType {
		if fc.expireTime + TemplateExpireTime > time.Now().Unix() {
			return false
		}
	} else if FC_HOST == fc.fcType {
		if fc.expireTime + EndpointExpireTime > time.Now().Unix() {
			return false
		}
	} else {
		panic("unknown cache type")
	}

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

func GetServicesOrOperationsFromLocal(fileName string) (services []string, isExpired bool, err error) {
	isExpired = false
	fc := &FileCache {
		fcType : FC_HELP,
		filename: fileName,
	}

	err = fc.load()
	if nil != err {
		return
	}

	if itemList, ok := fc.data.(ItemList); ok {
		services = itemList.Items
	}

	isExpired = fc.isExpired()

	return
}

func UpdateExpiredTime(fileName string, fileType CacheType) {

	fc := &FileCache {
		fcType : fileType,
		filename: fileName,
	}

	err := fc.load()
	if nil != err {
		fmt.Println(err)
		return
	}

	err = fc.updateTime()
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