package meta

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestMatchEndpoint(t *testing.T) {

    iamEndpoint := ServiceEndpointInfo{
        Service: "iam",
        GroupInfo: []ServiceGroupInfo{
            {
                Region:   "cn-north-1",
                GroupId:  "123",
                Endpoint: "iam.cn-north-1.myhuaweicloud.com",
            },
            {
                Region:   "cn-north-2",
                GroupId:  "456",
                Endpoint: "iam.cn-north-2.myhuaweicloud.com",
            },
        },
        UpdateTime: 0,
    }

    region := "cn-north-1"
    endpoint := iamEndpoint.MatchEndpoint(region, "")
    assert.Equal(t, "iam.cn-north-1.myhuaweicloud.com", endpoint)

    region = "cn-north-XXX"
    endpoint = iamEndpoint.MatchEndpoint(region, "")
    assert.Equal(t, "", endpoint)
}
