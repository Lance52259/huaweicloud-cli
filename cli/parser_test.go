package cli

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestGetServiceName(t *testing.T) {
	serviceName := "ECS"
    result := getServiceName(serviceName)
    assert.Equal(t, result, serviceName)

    serviceName = "X X"
    result = getServiceName(serviceName)
    assert.Equal(t, result, "X%20X")
}

var groupInfoStr = `{
	"groups": [
		{
			"region_id": "cn-north-1",
			"group_id": "test",
			"domain_url": "ecs.cn-north-1.myhuaweicloud.com"
		},
		{
			"region_id": "cn-south-2",
			"group_id": "test",
			"domain_url": "ecs.cn-south-2.huaweicloud.com"
		}
	],
    "count": 120
}`

func TestParseEndpoint(t *testing.T) {

	groupInfo, err := parseEndpoint([]byte(groupInfoStr))
	assert.Nil(t, err)
	assert.Equal(t, "ecs.cn-north-1.myhuaweicloud.com", groupInfo[0].Endpoint)
}
