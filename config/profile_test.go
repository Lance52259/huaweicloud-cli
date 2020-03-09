package config

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"testing"
)

func TestProfile_IsValid(t *testing.T) {

	p := &Profile{
		ProfileName: "test",
		AuthMode: meta.AKSK,
		AccessKeyId: "AccessKeyId",
		SecretAccessKey: "SecretAccessKey",
		Region: "cn-north-1",
	}

	err := p.IsValid()
	assert.Equal(t, err, nil)

	p = &Profile{
		ProfileName: "test",
		AuthMode: meta.XAuthToken,
		XAuthToken: "XAuthToken",
		Region: "cn-north-1",
	}

	err = p.IsValid()
	assert.Equal(t, err, nil)

	p = &Profile{
		ProfileName: "test",
		AuthMode: meta.XAuthToken,
		XAuthToken: "",
		Region: "cn-north-1",
	}

	err = p.IsValid()
	assert.NotNilf(t, err, "error message %s", err)

	p = &Profile{
		ProfileName: "test",
		AuthMode: meta.AKSK,
		AccessKeyId: "",
		SecretAccessKey: "SecretAccessKey",
		Region: "cn-north-1",
	}

	err = p.IsValid()
	assert.NotNilf(t, err, "error message %s", err)

	p = &Profile{
		ProfileName: "test",
		AuthMode: meta.AKSK,
		AccessKeyId: "AccessKeyId",
		SecretAccessKey: "",
		Region: "cn-north-1",
	}

	err = p.IsValid()
	assert.NotNilf(t, err, "error message %s", err)

	p = &Profile{
		ProfileName: "test",
		AuthMode: meta.AKSK,
		AccessKeyId: "AccessKeyId",
		SecretAccessKey: "SecretAccessKey",
		Region: "",
	}

	err = p.IsValid()
	assert.NotNilf(t, err, "error message %s", err)

	p.setExpiredTime("2020-12-31 23:59:59")
	p.setRegion("br-iaas-odin1")
}
