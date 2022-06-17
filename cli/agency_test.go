// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

var paramMap = meta.UserParams{
    config.ProfileField:    &meta.UserParamValue{Value: "test", HasParsed: true},
    config.Mode:            &meta.UserParamValue{Value: string(meta.AkSk), HasParsed: true},
    config.AccessKey:       &meta.UserParamValue{Value: "TESTACCESSKEYIDNUM01", HasParsed: true},
    config.SecretKey:       &meta.UserParamValue{Value: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", HasParsed: true},
    config.Region:          &meta.UserParamValue{Value: "cn-north-1", HasParsed: true},
    config.SystemProjectId: &meta.UserParamValue{Value: "projectIdxxxxxxxxxxxxxxxxxxxx001", HasParsed: true},
}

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
    assert.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, "sss")))

    err = injectOneMessageForExistError(string(util.UseError)+"sss", util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, "sss")))

    err = injectOneMessageForExistError(string(util.CliError)+"sss", util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR)
    assert.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, "sss")))

    err = injectOneMessageForExistError("sss", util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, "sss")))
}

func TestGetAgencyCredentialFromResponse(t *testing.T) {
    agencyProfile := &config.Profile{}
    responseBodyMap := map[string]interface{}{}
    err := getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
    assert.NotNil(t, err)

    responseBodyMap = map[string]interface{}{"credential": "2021-10-08T10:48:22.542000Z"}
    err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
    assert.NotNil(t, err)

    responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{"expires_at": "2021-10-08T10:48:22.542000Z"}}
    err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
    assert.NotNil(t, err)

    responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{"access": 123}}
    err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
    assert.NotNil(t, err)

    err = config.SetConfigKeyAndNonce(agencyProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    responseBodyMap = map[string]interface{}{
        "credential": map[string]interface{}{
            "access":        "TestAK",
            "secret":        "TestSK",
            "securitytoken": "TestSecurityToken"}}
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
    assert.Equal(t, "TestAK", string(accessKeyID))
    assert.Equal(t, "TestSK", string(secretKeyID))
    assert.Equal(t, "TestSecurityToken", string(securityToken))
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
    util.RemovePath(meta.RootsFilePath, meta.ConfigPath, meta.RootKeyPath)
    cliContext := prepareContextForAgencyProfileTest()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{}
    cliContext.options[config.ProfileFieldWithCli] = &meta.UserParamValue{Value: "testA", HasParsed: true}
    cliContext.authParams[config.SourceProfile] = &meta.UserParamValue{Value: "testB", HasParsed: true}
    cliContext.authParams[config.UserNameWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err := createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))

    delete(cliContext.authParams, config.UserNameWithCli)
    err = createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testB")))
}

func TestCreateAndSetProfileByAgency_AKSK(t *testing.T) {
    cliContext := prepareContextForAgencyProfileTest()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{}
    cliContext.authParams[config.AccessKeyWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err := createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli)))

    cliContext.authParams[config.SecretKeyWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli)))

    profile.Region = defaultRegionValue
    err = createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.NotNil(t, err)
    if err != nil {
        assert.Contains(t, err.Error(), "error")
    }
}

func TestCreateAndSetProfileByAgency_Account(t *testing.T) {
    cliContext := prepareContextForAgencyProfileTest()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{}
    cliContext.authParams[config.UserNameWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err := createAndSetProfileByAgency(cliContext, profile, regionValue)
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
    cliContext := prepareContextForAgencyProfileTest()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{Region: defaultRegionValue}
    cliContext.command.customProfile = &config.Profile{SourceProfile: "testBB"}
    err := createAndSetProfileByAgency(cliContext, profile, regionValue)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testBB")))
}

func TestBuildTempAgencyProfile(t *testing.T) {
    profile := &config.Profile{}
    cliContext := prepareContextForAgencyProfileTest()
    err := buildTempAgencyProfile(cliContext, profile)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    cliContext.options[config.Mode] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = buildTempAgencyProfile(cliContext, profile)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.Agency), config.Mode, string(meta.Agency))).Error())

    delete(cliContext.authParams, config.AgencyName)
    err = buildTempAgencyProfile(cliContext, profile)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AgencyDomainId+util.RefSeparator+config.AgencyDomainName+util.Comma+config.AgencyName)).Error())
}

func TestGetAgencyToken(t *testing.T) {
    test := meta.UserParamValue{Value: "test", HasParsed: true}
    context := initializeNewCLIContext()
    profile := &config.Profile{}
    err := getAgencyToken(context, profile, &test)
    assert.NotNil(t, err)

    context.authParams[config.XAuthToken] = &test
    err = getAgencyToken(context, profile, &test)
    assert.NotNil(t, err)

    context.authParams[config.UserName] = &test
    context.authParams[config.Password] = &test
    context.authParams[config.Domain] = &test
    err = getAgencyToken(context, profile, &test)
    assert.NotNil(t, err)

    context.authParams[config.AccessKey] = &test
    context.authParams[config.SecretKey] = &test
    err = getAgencyToken(context, profile, &test)
    assert.NotNil(t, err)

    context.authParams[config.SourceProfile] = &test
    err = getAgencyToken(context, profile, &test)
    assert.NotNil(t, err)
}

func TestGetAgencyTokenBySourceProfile(t *testing.T) {
    context := initializeNewCLIContext()
    test := meta.UserParamValue{Value: "test", HasParsed: true}
    context.authParams[config.AccessKey] = &test
    profile := &config.Profile{}
    err := getAgencyTokenBySourceProfile(context, profile, "test01", &test)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)).Error())

    delete(context.authParams, config.AccessKey)
    err = getAgencyTokenBySourceProfile(context, profile, "test", &test)
    assert.NotNil(t, err)

    _, err = config.Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer util.RemovePath(meta.ConfigPath, meta.RootsFilePath, meta.RootKeyPath)
    paramMap[config.ProfileField].Value = "test01"
    _, err = config.Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = getAgencyTokenBySourceProfile(context, profile, "test", &test)
    assert.NotNil(t, err)

    context.command.customProfile = &config.Profile{AgencyDomainName: "test"}
    err = getAgencyTokenBySourceProfile(context, profile, "test", &test)
    assert.NotNil(t, err)

    context.command.customProfile.AgencyName = "test"
    context.command.customProfile.AgencyDomainId = "test"
    err = getAgencyTokenBySourceProfile(context, profile, "test", &test)
    assert.NotNil(t, err)

    context.authParams[config.AgencyDomainName] = &test
    err = getAgencyTokenBySourceProfile(context, profile, "test", &test)
    assert.NotNil(t, err)
}

func TestGetAgencyTokenByAkSk(t *testing.T) {
    context := initializeNewCLIContext()
    test := meta.UserParamValue{Value: "test", HasParsed: true}
    profile := &config.Profile{}
    err := getAgencyTokenByAkSk(context, profile, &test)
    assert.NotNil(t, err)

    context.authParams[config.AccessKey] = &test
    context.authParams[config.SecretKey] = &test
    err = getAgencyTokenByAkSk(context, profile, &test)
    assert.NotNil(t, err)
}

func TestGetAgencyTokenByAccount(t *testing.T) {
    context := initializeNewCLIContext()
    test := meta.UserParamValue{Value: "test", HasParsed: true}
    profile := &config.Profile{}
    err := getAgencyTokenByAccount(context, profile, &test)
    assert.NotNil(t, err)

    context.authParams[config.UserName] = &test
    context.authParams[config.Password] = &test
    context.authParams[config.Domain] = &test
    err = getAgencyTokenByAccount(context, profile, &test)
    assert.NotNil(t, err)
}

func TestGetAgencyTokenByToken(t *testing.T) {
    context := initializeNewCLIContext()
    test := meta.UserParamValue{Value: "test", HasParsed: true}
    profile := &config.Profile{}
    err := getAgencyTokenByToken(context, profile, &test)
    assert.NotNil(t, err)

    context.authParams[config.XAuthToken] = &test
    profile.Region = defaultRegionValue
    err = getAgencyTokenByToken(context, profile, &test)
    assert.NotNil(t, err)
}

func TestGetAgencyTokenByProfile(t *testing.T) {
    context := initializeNewCLIContext()
    test := meta.UserParamValue{Value: "test", HasParsed: true}
    profile := &config.Profile{}
    err := getAgencyTokenByProfile(context, profile, &test)
    assert.NotNil(t, err)

    paramMap := meta.UserParams{
        config.ProfileField:     &test,
        config.Mode:             &meta.UserParamValue{Value: string(meta.Agency), HasParsed: true},
        config.SourceProfile:    &meta.UserParamValue{Value: "test01", HasParsed: true},
        config.AgencyName:       &test,
        config.AgencyDomainName: &test,
    }
    _, err = config.Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer util.RemovePath(meta.ConfigPath, meta.RootsFilePath, meta.RootKeyPath)
    err = getAgencyTokenByProfile(context, profile, &test)
    assert.NotNil(t, err)

    _, err = config.Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    context.options[config.ProfileField] = &test
    err = getAgencyTokenByProfile(context, profile, &test)
    assert.NotNil(t, err)

    context.command.customProfile = &config.Profile{}
    err = getAgencyTokenByProfile(context, profile, &test)
    assert.NotNil(t, err)

    context.command.customProfile.SourceProfile = "test01"
    err = getAgencyTokenByProfile(context, profile, &test)
    assert.NotNil(t, err)
}

func TestChangeAgencyProfileToTokenProfile(t *testing.T) {
    cliContext := prepareContextForAgencyProfileTest()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    cliContext.command.customProfile = &config.Profile{ProfileName: "agency", Region: defaultRegionValue, AgencyDomainId: "domainIdxxxxxxxxxxxxxxxxxxxxx001", AgencyName: "TEST", SourceProfile: "testBB"}
    err := changeAgencyProfileToTokenProfile(cliContext, regionValue)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, "agency", util.CliShortName, "agency")))

    cliContext.command.customProfile.AuthMode = meta.Agency
    err = changeAgencyProfileToTokenProfile(cliContext, regionValue)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testBB")))

    paramMap := meta.UserParams{
        config.ProfileField:    &meta.UserParamValue{Value: "testBB", HasParsed: true},
        config.Mode:            &meta.UserParamValue{Value: string(meta.XAuthToken), HasParsed: true},
        config.XAuthToken:      &meta.UserParamValue{Value: "test", HasParsed: true},
        config.SystemProjectId: &meta.UserParamValue{Value: "projectIdxxxxxxxxxxxxxxxxxxxx001", HasParsed: true},
    }
    _, err = config.Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    cliContext.command.customProfile.AgencyDomainName = "test"
    err = changeAgencyProfileToTokenProfile(cliContext, regionValue)
    assert.NotNil(t, err)
    assert.Contains(t, err.Error(), "认证失败")
    util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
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
