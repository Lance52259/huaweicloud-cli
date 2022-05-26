// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "path/filepath"
)

// 切换nonce
func changeNonce(configuration *Configuration) error {
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate nonce when changing the nonce.")
        return fmt.Errorf(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR))
    }

    if configuration.Profiles == nil {
        configuration.Nonce = nonceStr
        return nil
    }
    newProfiles, err := changeProfiles(configuration)
    if err != nil {
        return err
    }
    configuration.Nonce = nonceStr
    configuration.Profiles = []Profile{}
    for _, profile := range newProfiles {
        profile.config = configuration
        if err := profile.SetEncryptAkAndSk(AccessKeyWithCli, SecretKeyWithCli, []byte(profile.AccessKeyId), []byte(profile.SecretAccessKey)); err != nil {
            return err
        }
        if err := profile.SetEncryptToken(XAuthTokenWithCli, []byte(profile.XAuthToken)); err != nil {
            return err
        }
        if err := profile.SetEncryptSecurityToken(SecurityTokenWithCli, []byte(profile.SecurityToken)); err != nil {
            return err
        }
        configuration.Profiles = append(configuration.Profiles, profile)
    }
    return nil
}

func changeProfiles(configuration *Configuration) (newProfiles []Profile, err error) {
    for _, profile := range configuration.Profiles {
        profile.config = configuration
        newProfile := Profile{
            config:         configuration,
            AuthMode:       profile.AuthMode,
            ProfileName:    profile.ProfileName,
            ExpiresAt:      profile.ExpiresAt,
            Region:         profile.Region,
            ProjectId:      profile.ProjectId,
            DomainId:       profile.DomainId,
            ReadTimeout:    profile.ReadTimeout,
            ConnectTimeout: profile.ConnectTimeout,
            RetryCount:     profile.RetryCount}
        accessKeyId, err := profile.GetEncryptAccessKeyId()
        if err != nil {
            util.CLIDebug("Failed to decrypt AK when changing nonce.")
            return nil, err
        }
        newProfile.AccessKeyId = string(accessKeyId)
        util.ClearByteMemory(accessKeyId)
        secretAccessKey, err := profile.GetEncryptSecretAccessKey()
        if err != nil {
            util.CLIDebug("Failed to decrypt SK when changing nonce.")
            return nil, err
        }
        newProfile.SecretAccessKey = string(secretAccessKey)
        util.ClearByteMemory(secretAccessKey)
        xAuthToken, err := profile.GetEncryptToken()
        if err != nil {
            util.CLIDebug("Failed to decrypt token when changing nonce.")
            return nil, err
        }
        newProfile.XAuthToken = string(xAuthToken)
        util.ClearByteMemory(xAuthToken)
        securityToken, err := profile.GetEncryptSecurityToken()
        if err != nil {
            util.CLIDebug("Failed to decrypt security token when changing nonce.")
            return nil, err
        }
        newProfile.SecurityToken = string(securityToken)
        util.ClearByteMemory(securityToken)
        newProfiles = append(newProfiles, newProfile)
    }
    return newProfiles, nil
}

func upgradeOldConf(configuration Configuration, configPath string) (Configuration, error) {
    // 将旧的config.json备份
    configPathBak := filepath.Join(meta.RootPath, configFileBak)
    err := util.CopyFile(configPath, configPathBak)
    if err != nil {
        util.CLIDebug("Failed to copy file. Cause: " + err.Error())
        return configuration, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_CONTENT_PARSE_FAILED_ERROR, util.CliShortName))
    }
    defer util.RemovePath(configPathBak)

    configuration.Crypter = configuration.CryptKey
    configuration.CryptKey = util.NullString
    // 将projectId转换为明文存储
    err = decryptProfileProjectId(&configuration)
    if err != nil {
        util.CLIDebug("Failed to obtain project ID. Cause: " + err.Error())
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
        return configuration, util.CliError.FormatError(err)
    }
    if err = saveConfiguration(configuration); err != nil {
        util.RemovePath(filepath.Join(meta.RootPath, cipherFile), filepath.Join(meta.RootPath, cipherRoot))
        util.RenamePath(configPathBak, configPath)
    }
    return configuration, err
}

func decryptProfileProjectId(conf *Configuration) error {
    if len(conf.Profiles) > 0 {
        var profilesNew []Profile
        for _, profile := range conf.Profiles {
            profile.config = conf
            projectId, err := profile.GetProjectId()
            if err != nil {
                return err
            }
            profile.ProjectId = projectId
            profilesNew = append(profilesNew, profile)
        }
        conf.Profiles = profilesNew
    }
    return nil
}
