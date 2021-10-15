// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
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
    response, err := config.SendRequest(request, -1)
    if err != nil {
        return agencyProfile, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
    }
    err = util.CheckResponseBody(response)
    if err != nil {
        return agencyProfile, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
    }
    responseBody, err := config.ResponseBodyToMap(response)
    if err != nil {
        return agencyProfile, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
    }
    err = getAgencyCredentialFromResponse(responseBody, &agencyProfile)
    return agencyProfile, err
}

// 从response中获取ECS委托的临时AK/SK和securityToken
func getAgencyCredentialFromResponse(responseBody map[string]interface{}, agencyProfile *config.Profile) error {
    credential, ok := responseBody["credential"]
    if !ok {
        util.CLIDebug("Response body does not contain 'credential' field.")
        return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
    }
    credentialMap, ok := credential.(map[string]interface{})
    if !ok {
        util.CLIDebug("The value of 'credential' in response is not a map.")
        return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
    }
    credentialParams := make([]string, 3)
    for index, param := range []string{"access", "secret", "securitytoken"} {
        accessKey, ok := credentialMap[param]
        if !ok {
            util.CLIDebug("Response body does not contain '" + param + "' field.")
            return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
        }
        paramStr, ok := accessKey.(string)
        if !ok {
            util.CLIDebug("The value of '" + param + "' in the response is not a string.")
            return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
        }
        credentialParams[index] = paramStr
    }
    agencyProfile.AuthMode = meta.AkSk
    err := setConfigKeyAndNonce(agencyProfile)
    if err != nil {
        return util.CliError.FormatError(err)
    }
    err = agencyProfile.SetEncryptAkAndSk(config.AccessKey, credentialParams[0], config.SecretKey, credentialParams[1])
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    err = agencyProfile.SetEncryptSecurityToken(config.SecurityToken, credentialParams[2])
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    util.CLIDebug("Get ECS agency credential successful.")
    return nil
}
