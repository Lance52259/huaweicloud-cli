// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "path/filepath"
    "testing"
)

func TestBuildEcsAgencyProfile(t *testing.T) {
    profile, err := buildEcsAgencyProfile()
    assert.NotNil(t, err)
    assert.Empty(t, profile.AccessKeyId)
    assert.Empty(t, profile.SecretAccessKey)
}

func TestGetEcsAgencyTempAKSK(t *testing.T) {
    profile := &config.Profile{}
    err := getEcsAgencyTempAKSK(profile)
    assert.NotNil(t, err)
    assert.Empty(t, profile.AccessKeyId)
    assert.Empty(t, profile.SecretAccessKey)
}

func TestInjectOneMessageForExistError(t *testing.T) {
    err := injectOneMessageForExistError(string(util.OpenApiError)+"sss", util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, "sss")))

    err = injectOneMessageForExistError("sss", util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, "sss")))
}

func TestGetAgencyCredentialFromResponse(t *testing.T) {
    agencyProfile := &config.Profile{}
    err := config.SetConfigKeyAndNonce(agencyProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    responseBodyMap := map[string]interface{}{
        "credential": map[string]interface{}{
            "access":        "63W6LMIxxxxxxxxZBGRT",
            "secret":        "GwebFmYCPUxxxxxxxxxxxxxxxxxxxxxxxxUBy03h",
            "securitytoken": "gQpxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxjbi",
            "expires_at":    "2021-10-08T10:48:22.542000Z"}}
    err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    accessKeyID, err := agencyProfile.GetEncryptAccessKeyId()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    secretKeyID, err := agencyProfile.GetEncryptSecretAccessKey()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    securityToken, err := agencyProfile.GetEncryptSecurityToken()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "63W6LMIxxxxxxxxZBGRT", string(accessKeyID))
    assert.Equal(t, "GwebFmYCPUxxxxxxxxxxxxxxxxxxxxxxxxUBy03h", string(secretKeyID))
    assert.Equal(t, "gQpxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxjbi", string(securityToken))

    agencyProfile = &config.Profile{}
    responseBodyMap = map[string]interface{}{}
    err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
    assert.NotNil(t, err)

    responseBodyMap = map[string]interface{}{"credential": map[string]string{"expires_at": "2021-10-08T10:48:22.542000Z"}}
    err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
    assert.NotNil(t, err)

    responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{"expires_at": "2021-10-08T10:48:22.542000Z"}}
    err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
    assert.NotNil(t, err)

    responseBodyMap["credential"].(map[string]interface{})["access"] = config.IndexInitValue
    err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
    assert.NotNil(t, err)
}

func TestCreateAndSetProfileByAgency(t *testing.T) {
    cliContext := initializeNewCLIContext()
    cliContext.command.hasProjectIdParam = true
    cliContext.options = meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", HasParsed: true}}
    cliContext.authParams = meta.UserParams{
        config.AgencyDomainName: &meta.UserParamValue{Value: "test", HasParsed: true},
    }
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{}
    err := createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AgencyDomainId+util.RefSeparator+config.AgencyDomainName+util.Comma+config.AgencyName)))

    cliContext.authParams[config.AgencyName] = &meta.UserParamValue{Value: "test", HasParsed: true}
    cliContext.options[config.ModeWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.Agency), config.ModeWithCli, string(meta.Agency))))
}

func prepareContextForAgencyProfileTest() *Context {
    cliContext := initializeNewCLIContext()
    cliContext.command.hasProjectIdParam = true
    cliContext.options = meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", HasParsed: true}}
    cliContext.authParams = meta.UserParams{
        config.AgencyDomainName: &meta.UserParamValue{Value: "test", HasParsed: true},
        config.AgencyName:       &meta.UserParamValue{Value: "test", HasParsed: true},
    }
    return cliContext
}

func TestCreateAndSetProfileByAgency_UserProfile(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    cipherPath := filepath.Join(meta.GetRootPath(), "cipher.json")
    configPath := filepath.Join(meta.GetRootPath(), "config.json")
    rootPath := filepath.Join(meta.GetRootPath(), "root")
    util.RemovePath(cipherPath, configPath, rootPath)
    cliContext := prepareContextForAgencyProfileTest()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{}
    cliContext.options[config.ProfileFieldWithCli] = &meta.UserParamValue{Value: "testA", HasParsed: true}
    cliContext.authParams[config.SourceProfile] = &meta.UserParamValue{Value: "testB", HasParsed: true}
    cliContext.authParams[config.UserNameWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err := createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))

    delete(cliContext.authParams, config.UserNameWithCli)
    err = createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testB")))
}

func TestCreateAndSetProfileByAgency_AKSK(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    cliContext := prepareContextForAgencyProfileTest()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{}
    cliContext.authParams[config.AccessKeyWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err := createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli)))

    cliContext.authParams[config.SecretKeyWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli)))

    profile.Region = defaultRegionValue
    err = createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.NotNil(t, err)
    if err != nil {
        assert.Contains(t, err.Error(), "error")
    }
}

func TestCreateAndSetProfileByAgency_Account(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    cliContext := prepareContextForAgencyProfileTest()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{}
    cliContext.authParams[config.UserNameWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err := createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.UserNameWithCli+util.Comma+config.PasswordWithCli+util.Comma+config.DomainWithCli)))

    cliContext.authParams[config.PasswordWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    cliContext.authParams[config.DomainWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.NotNil(t, err)
    if err != nil {
        assert.Contains(t, err.Error(), "Unauthorized")
    }
}

func TestCreateAndSetProfileByAgency_Token(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    cliContext := prepareContextForAgencyProfileTest()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{Region: defaultRegionValue}
    cliContext.authParams[config.XAuthTokenWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err := createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.NotNil(t, err)
    if err != nil {
        assert.Contains(t, err.Error(), "error")
    }
}

func TestCreateAndSetProfileByAgency_Profile(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    cliContext := prepareContextForAgencyProfileTest()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{Region: defaultRegionValue}
    cliContext.command.customProfile = &config.Profile{SourceProfile: "testBB"}
    err := createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testBB")))
}

func TestChangeAgencyProfileToTokenProfile(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    cliContext := prepareContextForAgencyProfileTest()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    cliContext.command.customProfile = &config.Profile{ProfileName: "agency", Region: defaultRegionValue, AgencyDomainId: "domainIdxxxxxxxxxxxxxxxxxxxxx001", AgencyName: "TEST", SourceProfile: "testBB"}
    err := changeAgencyProfileToTokenProfile(cliContext, regionValue)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, "agency", "agency")))
    cliContext.command.customProfile.AuthMode = meta.Agency
    err = changeAgencyProfileToTokenProfile(cliContext, regionValue)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testBB")))
}

func TestBuildGlobalScopeForAgencyToken(t *testing.T) {
    authParams := meta.UserParams{
        config.AgencyDomainId:   &meta.UserParamValue{Value: "testA", HasParsed: true},
        config.AgencyDomainName: &meta.UserParamValue{Value: "testB", HasParsed: true},
    }
    targetParams := meta.UserParams{}
    buildGlobalScopeForAgencyToken(authParams, targetParams)
    assert.Len(t, targetParams, 2)
}
