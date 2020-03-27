package meta

import (
	"encoding/json"
	"fmt"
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

type ServiceGroupInfo struct {
	Region   string `json:"region"`
	GroupId  string `json:"groupId"`
	Endpoint string `json:"endpoint"`
}

type ServiceEndpointInfo struct {
	Service    string             `json:"service"`
	GroupInfo  []ServiceGroupInfo `json:"groupInfo"`
	UpdateTime int64              `json:"updateTime"`
}

func GetServiceInfo() (servicesInfo *ServiceEndpoint, err error) {

	jsonBytes, err := ioutil.ReadFile(GetRootPath() + "endpoint.json")
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(jsonBytes, &servicesInfo)
	if err != nil {
		return nil, err
	}

	return
}

func (s ServiceInfo) MatchGlobalRegion(service, region string) (string, error) {

	if region == GlobalRegion {
		if s.SupportGlobal {
			return s.GlobalEndPoint, nil
		} else {
			return "", fmt.Errorf("%s do not support Global host", service)
		}
	}

	return "", nil
}

func (s ServiceInfo) MatchNormalRegion(service, region string) (endpoint string) {

	normalRegions := s.EndPoint.Normal.Region
	/* match normal region */
	if len(normalRegions) > 0 {
		for _, normalRegion := range normalRegions {
			if region == normalRegion {
				return service + "." + region + "." + s.EndPoint.Normal.Endpoint
			}
		}
	}

	return
}

func (s ServiceInfo) MatchSpecialRegion(region string) (endpoint string) {

	specialRegions := s.EndPoint.Special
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

func (se ServiceEndpointInfo) MatchEndpoint(region string) (endpoint string) {

	for _, groupInfo := range se.GroupInfo {
		if groupInfo.Region == region {
			return groupInfo.Endpoint
		}
	}

	return ""
}