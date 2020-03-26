package meta

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEndpoint(t *testing.T) {

	serviceInfo := ServiceInfo{
		Service:        "iam",
		SupportGlobal:  true,
		GlobalEndPoint: "iam.myhuaweicloud.com",
		EndPoint:       endPointInfo{
			Normal:  normalEndpoint{
				Region:   []string{"cn-northeast-1"},
				Endpoint: "myhuaweicloud.com",
			},
			Special: []specialEndpoint{
				{
					Region:   "ap-southeast-1",
					Scheme:   "HTTPS",
					Endpoint: "iam.ap-southeast-1.myhwclouds.com",
				},
			},
		},
		UpdateTime:     0,
	}

	ep1, err := serviceInfo.MatchGlobalRegion("iam", GlobalRegion)
	assert.Nil(t, err)
	assert.Equal(t, "iam.myhuaweicloud.com", ep1)

	ep2 := serviceInfo.MatchNormalRegion("iam", "cn-northeast-1")
	assert.Equal(t, "iam.cn-northeast-1.myhuaweicloud.com", ep2)

	ep3 := serviceInfo.MatchSpecialRegion("ap-southeast-1")
	assert.Equal(t, "iam.ap-southeast-1.myhwclouds.com", ep3)
}

func TestMatchEndpoint(t *testing.T) {

	iamEndpoint := ServiceEndpointInfo{
		Service:    "iam",
		GroupInfo:  []ServiceGroupInfo{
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
	endpoint := iamEndpoint.MatchEndpoint(region)
	assert.Equal(t, "iam.cn-north-1.myhuaweicloud.com", endpoint)

	region = "cn-north-XXX"
	endpoint = iamEndpoint.MatchEndpoint(region)
	assert.Equal(t, "", endpoint)

}