package config

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestProfile_IsValid(t *testing.T) {

	p := &Profile{
		ProfileName: "test",
		AuthMode: AKSK,
		AccessKeyId: "AccessKeyId",
		SecretAccessKey: "SecretAccessKey",
		Region: "cn-north-1",
	}

	err := p.IsValid()
	assert.Equal(t, err, nil)

	p = &Profile{
		ProfileName: "test",
		AuthMode: XAuthToken,
		XAuthToken: "XAuthToken",
		Region: "cn-north-1",
	}

	err = p.IsValid()
	assert.Equal(t, err, nil)

	p = &Profile{
		ProfileName: "test",
		AuthMode: XAuthToken,
		XAuthToken: "",
		Region: "cn-north-1",
	}

	err = p.IsValid()
	assert.NotNilf(t, err, "error message %s", err)

	p = &Profile{
		ProfileName: "test",
		AuthMode: AKSK,
		AccessKeyId: "",
		SecretAccessKey: "SecretAccessKey",
		Region: "cn-north-1",
	}

	err = p.IsValid()
	assert.NotNilf(t, err, "error message %s", err)

	p = &Profile{
		ProfileName: "test",
		AuthMode: AKSK,
		AccessKeyId: "AccessKeyId",
		SecretAccessKey: "",
		Region: "cn-north-1",
	}

	err = p.IsValid()
	assert.NotNilf(t, err, "error message %s", err)

	p = &Profile{
		ProfileName: "test",
		AuthMode: AKSK,
		AccessKeyId: "AccessKeyId",
		SecretAccessKey: "SecretAccessKey",
		Region: "",
	}

	err = p.IsValid()
	assert.NotNilf(t, err, "error message %s", err)
}
