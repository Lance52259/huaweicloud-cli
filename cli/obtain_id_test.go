// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

var (
    tmpProfile = &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
        Region:          "xxx",
    }
)

func TestSetDomainIdByRemote(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    setDomainIdByRemote(tmpProfile)
    assert.Equal(t, util.NullString, tmpProfile.DomainId)
}

func TestSetProjectIdByRemote(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    setProjectIdByRemote(tmpProfile)
    assert.Equal(t, util.NullString, tmpProfile.ProjectId)
}

func TestGetParentProjectIdFromRemote(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    projectIdFromRemote, context := getParentProjectIdFromRemote(tmpProfile)
    assert.Equal(t, util.NullString, projectIdFromRemote)
    assert.Nil(t, context)
}

func TestGetProjectIdsFromRemote(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    projectIdsFromRemote, context := getParentProjectIdFromRemote(tmpProfile)
    assert.Len(t, projectIdsFromRemote, 0)
    assert.Nil(t, context)
}

func TestCreateProjectId(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    projectId, err := createProjectId(tmpProfile, "cn-north-7")
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, projectId)
}

func TestGetPublicRegionList(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    publicRegionList, err := getPublicRegionList(tmpProfile, "cn-north-7")
    assert.NotNil(t, err)
    assert.Nil(t, publicRegionList)
}
