// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

func TestSetDomainIdByRemote(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    profile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
        Region:          "xxx",
    }
    setDomainIdByRemote(profile)
    assert.Equal(t, util.NullString, profile.DomainId)
}

func TestSetProjectIdByRemote(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    profile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
        Region:          "xxx",
    }
    setProjectIdByRemote(profile)
    assert.Equal(t, util.NullString, profile.ProjectId)
}

func TestCreateProjectId(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    profile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
        Region:          "xxx",
    }
    projectId, err := createProjectId(profile, "cn-north-7")
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, projectId)
}

func TestGetPublicRegionList(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    profile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
        Region:          "xxx",
    }
    publicRegionList, err := getPublicRegionList(profile, "cn-north-7")
    assert.NotNil(t, err)
    assert.Nil(t, publicRegionList)
}
