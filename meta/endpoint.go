package meta

import (
	"encoding/json"
	"fmt"
	"hwcloudcli/util"
	"io/ioutil"
)

type normalEndpoint struct {
	Region   []string `json:"region"`   /* 正常的endpoint支持的region */
	Endpoint string   `json:"endpoint"` /* 标准endpoint 后缀 */
}

type specialEndpoint struct {
	Region   string `json:"region"`   /* 特殊的endpoint支持的region */
	Scheme   string `json:"scheme"`   /* 支持的协议类型 */
	Endpoint string `json:"endpoint"` /* 特殊的全量endpoint */
}

type endPointInfo struct {
	Normal  normalEndpoint    `json:"normal"`
	Special []specialEndpoint `json:"special"`
}

type ServiceInfo struct {
	Service        string       `json:"service"`        /* 服务名 */
	SupportGlobal  bool         `json:"supportGlobal"`  /* 是否支持全局endpoint */
	GlobalEndPoint string       `json:"globalEndPoint"` /* 全局endPoint */
	EndPoint       endPointInfo `json:"endPointInfo"`   /* 服务各region的endpoint信息 */
	UpdateTime     int64        `json:"updateTime"`
}

type ServiceEndpoint struct {
	ServiceInfo []ServiceInfo `json:"serviceInfo"`
	UpdateTime  int64         `json:"updateTime"`
}

func getServiceInfo() (servicesInfo *ServiceEndpoint, err error) {

	var jsonBytes []byte
	if UseLocalMeta {
		jsonBytes, err = ioutil.ReadFile(GetRootPath() + "endpoint.json")
	} else {
		jsonBytes, err = util.ReadTemplate("endpoint.json")
	}
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(jsonBytes, &servicesInfo)
	if err != nil {
		return nil, err
	}

	return
}

func matchGlobalRegion(product, region string, serviceInfo *ServiceInfo) (string, error) {

	if region == GlobalRegion {
		if serviceInfo.SupportGlobal {
			return serviceInfo.GlobalEndPoint, nil
		} else {
			return "", fmt.Errorf("%s do not support Global host", product)
		}
	}

	return "", nil
}

func matchNormalRegion(product, region, endPointSuffix string, normalRegions []string) (endpoint string) {

	/* match normal region */
	if len(normalRegions) > 0 {
		for _, normalRegion := range normalRegions {
			if region == normalRegion {
				return product + "." + region + "." + endPointSuffix
			}
		}
	}

	return
}

func matchSpecialRegion(region string, specialRegions []specialEndpoint) (endpoint string) {

	/* match special region */
	if len(specialRegions) > 0 {
		for _, specialRegion := range specialRegions {
			if region == specialRegion.Region {
				return specialRegion.Endpoint
			}
		}
	}

	return
}


func getServiceEndpoint(service string) (*ServiceInfo, error) {

	servicesInfo, err := getServiceInfo()
	if err != nil {
		return nil, err
	}

	for _, serviceInfo := range servicesInfo.ServiceInfo {
		if service == serviceInfo.Service {
			return &serviceInfo, nil
		}
	}

	return nil, fmt.Errorf("do not support %s servie ", service)
}

func GetEndPoint(product, region string) (endpoint string, err error) {

	serviceInfo, err := getServiceEndpoint(product)
	if nil != err {
		return "", err
	}

	/* global region endPoint */
	endpoint, err = matchGlobalRegion(product, region, serviceInfo)
	if nil != err {
		return "", err
	}

	if len(endpoint) > 0 {
		return
	}

	/* normal region endPoint */
	endpoint = matchNormalRegion(product, region, serviceInfo.EndPoint.Normal.Endpoint, serviceInfo.EndPoint.Normal.Region)
	if len(endpoint) > 0 {
		return
	}

	/* special region endPoint */
	endpoint = matchSpecialRegion(region, serviceInfo.EndPoint.Special)

	return

	/* do not support the region */
	return "", nil
}