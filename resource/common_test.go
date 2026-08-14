// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package resource

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	system.DepositoryUrl = os.Getenv("Depository")
	ApiExplorerDomain = os.Getenv("Api_Url")
	_ = SetDependencyRequestUrl()
	_ = model.SetDefaultPathAndGlobalMode(model.NewCommand(), []string{})
	util.SetMessageByLang(util.LangCn)
	util.SetLanguageVars(util.MsgLang)
	util.RemovePath(filepath.Join(common.RootPath, common.OfflineMetaRepo), filepath.Join(common.RootPath, common.OnlineMetaRepo))
	config.SaveTimeRecord()
	_ = m.Run()
}

func setOnlineModeForTest() {
	common.SetMetadataPath(util.FalseStr)
}

func setOfflineModeForTest() {
	common.SetMetadataPath(util.TrueStr)
}

func buildCommandForTest() (*model.Command, error) {
	ctx, err := prepareContextForTest(&config.Profile{AccessKeyId: config.SecureBytes("testak"), SecretAccessKey: config.SecureBytes("testsk"), Region: "cn-north-7"})
	if err != nil {
		return nil, err
	}
	return ctx.Command, nil
}

func setCacheExpiredForTest(fileName string) error {
	dataByte, err := util.ReadFileWithLock(fileName)
	if err != nil {
		return err
	}
	afterModify := regexp.MustCompile("\"updateTime\": \\d+").ReplaceAllString(string(dataByte), "\"updateTime\": "+fmt.Sprint(time.Now().AddDate(0, -1, 0).Unix()))
	return util.WriteFileWithLock(fileName, []byte(afterModify))
}

func TestIsOffline(t *testing.T) {
	cmd := model.NewMiddleCommand(&config.Conf{}, nil)
	assert.False(t, IsOffline(cmd))
	cmd.Conf.CreateConfiguration()
	assert.Nil(t, cmd.Conf.GetErr)
	assert.False(t, IsOffline(cmd))
	cmd.Conf.Configuration.Offline = util.TrueStr
	assert.True(t, IsOffline(cmd))
}

func TestSendRequestAndParseForMetaData(t *testing.T) {
	_, err := sendRequestAndParseForMetaData("testUrl")
	assert.NotNil(t, err)
	_, err = sendRequestAndParseForMetaData(system.OriginRepoUrl)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "API response body")
	servicesOriginUrl := fmt.Sprintf("%slatest/%s/%s", system.OriginRepoUrl, common.OfflineMetaRepo, common.ServiceListOriginCnFile)
	_, err = sendRequestAndParseForMetaData(servicesOriginUrl)
	assert.Nil(t, err)
	_, err = sendRequestAndParseForMetaData(strings.ReplaceAll(servicesUrl, model.HttpsScheme, "test"))
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, "test")))
}

func TestIsAllowReqUrl(t *testing.T) {
	util.Station = "g42"
	reqUrl := "http://huawei.com"
	assert.True(t, isAllowReqUrl(reqUrl))
	util.Station = "cn"
	assert.False(t, isAllowReqUrl(reqUrl))
	reqUrl = "https://test.com"
	assert.False(t, isAllowReqUrl(reqUrl))
	reqUrl = "https://huaweicloud.com"
	assert.True(t, isAllowReqUrl(reqUrl))
	reqUrl = "https://huawei.com"
	assert.True(t, isAllowReqUrl(reqUrl))
}

func TestSetDependencyRequestUrl(t *testing.T) {
	util.Environment = "prod"
	ApiExplorerDomain = "http://test.huawei.com"
	err := SetDependencyRequestUrl()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, ApiExplorerDomain)))
	ApiExplorerDomain = "https://test.com"
	err = SetDependencyRequestUrl()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, ApiExplorerDomain)))
	ApiExplorerDomain = "https://test.huaweicloud.com"
	system.DepositoryUrl = "http://test.huawei.com"
	err = SetDependencyRequestUrl()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, system.DepositoryUrl)))
	system.DepositoryUrl = "https://test.com"
	err = SetDependencyRequestUrl()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, system.DepositoryUrl)))
	system.DepositoryUrl = "https://test.huawei.com"
	err = SetDependencyRequestUrl()
	assert.Nil(t, err)
	assert.Equal(t, "https://test.huaweicloud.com/v4/products?online_cli=true", servicesUrl)
	assert.Equal(t, "https://test.huaweicloud.com/v2/versions", versionListUrl)
	assert.Equal(t, "https://test.huaweicloud.com/v3/apis", apiListUrl)
	assert.Equal(t, "https://test.huaweicloud.com/v2/groups", endPointsUrl)
	assert.Equal(t, "https://test.huaweicloud.com/v4/apis/detail", apiUrl)
	assert.Equal(t, "https://test.huawei.com/cli/", system.CliToolUrl)
	assert.Equal(t, "https://test.huawei.com/openapi-metadata/", system.OriginRepoUrl)
	util.Environment = "beta"
	system.DepositoryUrl = os.Getenv("Depository")
	ApiExplorerDomain = os.Getenv("Api_Url")
	err = SetDependencyRequestUrl()
	assert.Nil(t, err)
}
