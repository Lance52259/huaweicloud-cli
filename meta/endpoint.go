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

func (se ServiceEndpointInfo) MatchEndpoint(region, groupId string) (endpoint string) {

    for _, groupInfo := range se.GroupInfo {
        if len(groupId) > 0 {
            if groupInfo.Region == region && groupInfo.GroupId == groupId {
                return groupInfo.Endpoint
            }
        } else {
            if groupInfo.Region == region {
                return groupInfo.Endpoint
            }
        }
    }

    return ""
}