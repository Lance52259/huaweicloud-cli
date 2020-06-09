package meta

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

func (se ServiceEndpointInfo) MatchEndpoint(region string) (endpoint string) {

    for _, groupInfo := range se.GroupInfo {
        if groupInfo.Region == region {
            return groupInfo.Endpoint
        }
    }

    return ""
}