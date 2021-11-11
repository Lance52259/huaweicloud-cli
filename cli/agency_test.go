// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "testing"
)

func TestGetEcsAgencyTempAKSK(t *testing.T) {
    profile, err := getEcsAgencyTempAKSK()
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, profile.AccessKeyId)
    assert.Equal(t, util.NullString, profile.SecretAccessKey)
}

func TestGetAgencyCredentialFromResponse(t *testing.T) {
    profile := &config.Profile{}
    responseBodyMap := map[string]interface{}{
        "credential": map[string]interface{}{
            "access":        "63W6LMIxxxxxxxxZBGRT",
            "secret":        "GwebFmYCPUxxxxxxxxxxxxxxxxxxxxxxxxUBy03h",
            "securitytoken": "gQpxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxjbi",
            "expires_at":    "2021-10-08T10:48:22.542000Z"}}
    err := getAgencyCredentialFromResponse(responseBodyMap, profile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    accessKeyID, err := profile.GetEncryptAccessKeyId()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    secretKeyID, err := profile.GetEncryptSecretAccessKey()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    securityToken, err := profile.GetEncryptSecurityToken()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "63W6LMIxxxxxxxxZBGRT", accessKeyID)
    assert.Equal(t, "GwebFmYCPUxxxxxxxxxxxxxxxxxxxxxxxxUBy03h", secretKeyID)
    assert.Equal(t, "gQpxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxjbi", securityToken)

    profile = &config.Profile{}
    responseBodyMap = map[string]interface{}{}
    err = getAgencyCredentialFromResponse(responseBodyMap, profile)
    assert.NotNil(t, err)

    responseBodyMap = map[string]interface{}{
        "credential": map[string]string{
            "expires_at":    "2021-10-08T10:48:22.542000Z"}}
    err = getAgencyCredentialFromResponse(responseBodyMap, profile)
    assert.NotNil(t, err)

    responseBodyMap = map[string]interface{}{
        "credential": map[string]interface{}{
            "expires_at":    "2021-10-08T10:48:22.542000Z"}}
    err = getAgencyCredentialFromResponse(responseBodyMap, profile)
    assert.NotNil(t, err)

    responseBodyMap["credential"].(map[string]interface{})["access"] = config.IndexInitValue
    err = getAgencyCredentialFromResponse(responseBodyMap, profile)
    assert.NotNil(t, err)
}
