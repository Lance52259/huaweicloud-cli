// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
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
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    context := initializeNewCLIContext()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    setDomainIdByRemote(context, tmpProfile, regionValue)
    assert.Equal(t, util.NullString, tmpProfile.DomainId)
    context.command.customProfile = &config.Profile{DomainId: "domainIdxxxxxxxxxxxxxxxxxxxxx001"}
    setDomainIdByRemote(context, tmpProfile, regionValue)
    assert.Equal(t, "domainIdxxxxxxxxxxxxxxxxxxxxx001", tmpProfile.DomainId)
}

func TestSetProjectIdByRemote(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    context := initializeNewCLIContext()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    setProjectIdByRemote(context, tmpProfile, regionValue)
    assert.Equal(t, util.NullString, tmpProfile.ProjectId)
    context.command.customProfile = &config.Profile{ProjectId: "domainIdxxxxxxxxxxxxxxxxxxxxx001"}
    setProjectIdByRemote(context, tmpProfile, regionValue)
    assert.Equal(t, "domainIdxxxxxxxxxxxxxxxxxxxxx001", tmpProfile.ProjectId)
}

func TestGetParentProjectIdFromRemote(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    context := initializeNewCLIContext()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    projectIdFromRemote, projectIdContext, err := getParentProjectIdFromRemote(context, tmpProfile, regionValue)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, projectIdFromRemote)
    assert.Nil(t, projectIdContext)
}

func TestGetProjectIdsFromRemote(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    context := initializeNewCLIContext()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    projectIdsFromRemote := getProjectIdsFromRemote(context, tmpProfile, regionValue)
    assert.Len(t, projectIdsFromRemote, 0)
}

func TestCreateProjectId(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    context := initializeNewCLIContext()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    projectId, err := createProjectId(context, tmpProfile, regionValue)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, projectId)
}

func TestGetPublicRegionList(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    publicRegionList, err := getPublicRegionList(tmpProfile, regionValue)
    assert.NotNil(t, err)
    assert.Nil(t, publicRegionList)
}
