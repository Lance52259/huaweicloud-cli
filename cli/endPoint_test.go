package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"testing"
)

func TestGetEndPoint(t *testing.T) {

	config.SetDefaultPath()
	var service, region, endpoint string

	service = "iam"
	region = "cn-south-1"
	endpoint, _ = GetEndPoint(service, region)
	assert.Equal(t, endpoint, "iam.cn-south-1.myhuaweicloud.com")

	service = "iam"
	region = "ap-southeast-1"
	endpoint, _ = GetEndPoint(service, region)
	assert.Equal(t, endpoint, "iam.ap-southeast-1.myhwclouds.com")

	service = "iam"
	region = "Global"
	endpoint, _ = GetEndPoint(service, region)
	assert.Equal(t, endpoint, "iam.myhuaweicloud.com")

	service = "cdn"
	region = "Global"
	endpoint, _ = GetEndPoint(service, region)
	assert.Equal(t, endpoint, "cdn.myhuaweicloud.com")
}