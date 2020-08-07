package meta

import (
    "encoding/json"
    "fmt"
    "gopkg.in/yaml.v2"
    "hwcloudcli/util"
    "time"
)

type CacheType string

const (
    FC_HELP      CacheType = "FC_HELP"
    FC_OPERATION CacheType = "FC_OPERATION"
    FC_API       CacheType = "FC_API"
    FC_HOST      CacheType = "FC_HOST"
    FC_REGION    CacheType = "FC_REGION"
)

type FileCache struct {
    FcType     CacheType
    filename   string
    dataByte   []byte
    Data       interface{}
    LoadFlag   bool
    updateTime int64
}

func NewFileCache(fcType CacheType, filename string) *FileCache {
    return &FileCache{
        FcType:   fcType,
        filename: filename,
    }
}

// if load failed, you need get meta remote
func (fc *FileCache) load() error {

    dataByte, err := util.ReadFileWithLock(fc.filename)
    if err != nil {
        return fmt.Errorf(util.GetMessage1(util.MSG_CACHE_READ_FAILED_ERROR, Language, fc.filename))
    }

    if FC_HELP == fc.FcType {
        tempItem := ItemList{}
        err := json.Unmarshal(dataByte, &tempItem)
        if err != nil {
            return fmt.Errorf(util.GetMessage1(util.MSG_CACHE_LOAD_FAILED_ERROR, Language, string(FC_HELP)+" "+fc.filename))
        }

        fc.Data = &tempItem
        fc.updateTime = tempItem.UpdateTime
    } else if FC_API == fc.FcType {
        tempApi := ApiDefinition{}
        err := yaml.Unmarshal(dataByte, &tempApi)
        if err != nil {
            return fmt.Errorf(util.GetMessage1(util.MSG_CACHE_LOAD_FAILED_ERROR, Language, string(FC_API)+" "+fc.filename))
        }

        fc.Data = &tempApi
        fc.updateTime = tempApi.UpdateTime
    } else if fc.FcType == FC_REGION {
        tempRegionList := ApiRegionList{}
        err := json.Unmarshal(dataByte, &tempRegionList)
        if err != nil {
            return fmt.Errorf(util.GetMessage1(util.MSG_CACHE_LOAD_FAILED_ERROR, Language, string(FC_REGION)+" "+fc.filename))
        }
        fc.Data = &tempRegionList
        fc.updateTime = tempRegionList.UpdateTime
    } else {
        panic(util.GetMessage1(util.MSG_CACHE_UNKNOW_TYPE_ERROR, Language, string(fc.FcType)))
    }

    fc.dataByte = dataByte
    fc.LoadFlag = true
    return nil
}

func (fc *FileCache) UpdateTime() error {

    var dataByte []byte
    var err error

    if !fc.LoadFlag {
        return fmt.Errorf(util.GetMessage1(util.MSG_CACHE_NOLOAD_ERROR, Language, fc.filename))
    }

    if fc.FcType == FC_HELP {
        if tempItem, ok := fc.Data.(*ItemList); ok {
            tempItem.UpdateTime = time.Now().Unix()
            dataByte, err = json.MarshalIndent(tempItem, "", "\t")
            if err != nil {
                util.CLIDebug(fmt.Sprintf("udpate help cache time failed:%v", err))
                return fmt.Errorf(util.GetMessage1(util.MSG_CACHE_UPDATETIME_ERROR, Language, string(FC_HELP)+" "+fc.filename))
            }
        }
    } else if fc.FcType == FC_API {
        if tempAPI, ok := fc.Data.(*ApiDefinition); ok {
            tempAPI.UpdateTime = time.Now().Unix()
            dataByte, err = yaml.Marshal(tempAPI)
            if err != nil {
                util.CLIDebug(fmt.Sprintf("udpate template cache time failed:%v", err))
                return fmt.Errorf(util.GetMessage1(util.MSG_CACHE_UPDATETIME_ERROR, Language, string(FC_API)+" "+fc.filename))
            }
        }
    } else if fc.FcType == FC_REGION {
        if tempRegionList, ok := fc.Data.(*ApiRegionList); ok {
            tempRegionList.UpdateTime = time.Now().Unix()
            dataByte, err = json.MarshalIndent(tempRegionList, "", "\t")
            if err != nil {
                util.CLIDebug(fmt.Sprintf("udpate regionlist cache time failed:%v", err))
                return fmt.Errorf(util.GetMessage1(util.MSG_CACHE_UPDATETIME_ERROR, Language, string(FC_HOST)+" "+fc.filename))
            }
        }
    } else if fc.FcType == FC_OPERATION {
        if tempOperationList, ok := fc.Data.(*OperationList); ok {
            tempOperationList.UpdateTime = time.Now().Unix()
            dataByte, err = json.MarshalIndent(tempOperationList, "", "\t")
            if err != nil {
                util.CLIDebug(fmt.Sprintf("udpate help cache time failed:%v", err))
                return fmt.Errorf(util.GetMessage1(util.MSG_CACHE_UPDATETIME_ERROR, Language, string(FC_OPERATION)+" "+fc.filename))
            }
        }
    }

    err = util.WriteFileWithLock(fc.filename, dataByte)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("udpate cache time failed:%v", err))
        return fmt.Errorf(util.GetMessage1(util.MSG_CACHE_WRITE_FAILED_ERROR, Language, fc.filename))
    }

    return nil
}

func (fc *FileCache) IsExpired() bool {

    if fc.FcType == FC_HELP {
        if HelpInfoListExpireTime > time.Now().Unix()-fc.updateTime {
            return false
        }
    } else if fc.FcType == FC_API {
        if TemplateExpireTime > time.Now().Unix()-fc.updateTime {
            return false
        }
    } else if fc.FcType == FC_REGION {
        if RegionListExpireTime > time.Now().Unix()-fc.updateTime {
            return false
        }
    } else {
        panic(util.GetMessage1(util.MSG_CACHE_UNKNOW_TYPE_ERROR, Language, string(fc.FcType)))
    }

    return true
}

func (fc *FileCache) SetCacheData(data interface{}) {

    fc.Data = data
    fc.LoadFlag = true
}

func GetTemplateCache(templatePath string, fcType CacheType) (*FileCache, error) {

    templateCache := NewFileCache(fcType, templatePath)
    err := templateCache.load()
    if err != nil {
        return nil, err
    }

    return templateCache, nil
}
