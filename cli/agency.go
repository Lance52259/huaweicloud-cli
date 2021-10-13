package cli

import (
    "bytes"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
)

// 通过在ECS服务器中发送请求获取临时AK/SK和securityToken
func getEcsAgencyTempAKSK() (config.Profile, error) {
    var agencyProfile config.Profile
    util.CLIDebug("The url of get ECS agency credential is " + ecsAgencyAKSKUrl)
    request, err := http.NewRequest(util.GetMethod, ecsAgencyAKSKUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return agencyProfile, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
    }
    response, err := config.SendRequestAndCheckResponse(request)
    if err != nil {
        return agencyProfile, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
    }
    responseBody, err := config.ResponseBodyToMap(response)
    if err != nil {
        return agencyProfile, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
    }
    err = getAgencyCredentialFromResponse(responseBody, &agencyProfile)
    if err != nil {
        return agencyProfile, err
    }
    return agencyProfile, nil
}

// 从response中获取ECS委托的临时AK/SK和securityToken
func getAgencyCredentialFromResponse(responseBody map[string]interface{}, agencyProfile *config.Profile) error {
    credential, ok := responseBody["credential"]
    if !ok {
        util.CLIDebug("Response body does not contain credential field.")
        return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
    }
    credentialMap, ok := credential.(map[string]interface{})
    if !ok {
        util.CLIDebug("Response body is not a map.")
        return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
    }
    credentialParams := make([]string, 3)
    for index, param := range []string{"access", "secret", "securitytoken"} {
        accessKey, ok := credentialMap[param]
        if !ok {
            util.CLIDebug("Response body does not contain " + param + " field.")
            return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
        }
        paramStr, ok := accessKey.(string)
        if !ok {
            util.CLIDebug("The " + param + " field in the response body is not a string.")
            return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
        }
        credentialParams[index] = paramStr
    }
    agencyProfile.AuthMode = meta.AkSk
    if err := setConfigKeyAndNonce(agencyProfile); err != nil {
        return util.CliError.FormatError(err)
    }
    if err := agencyProfile.SetEncryptAkAndSk(config.AccessKey, credentialParams[0], config.SecretKey, credentialParams[1]); err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    if err := agencyProfile.SetEncryptSecurityToken(config.SecurityToken, credentialParams[2]); err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    return nil
}
