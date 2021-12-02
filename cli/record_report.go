// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
// +build !unReport

package cli

import (
	"bytes"
	"encoding/json"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

var (
	ReportInfoFlag      = "false"
	reportInfoTag       = "time"
	ReportInfoUrl       = config.ApiExplorerDomain + "/v2/apis/actions"
	ReportInfoUrlBackup = config.ApiExplorerBackup + "/v2/apis/actions"
)

type TimeRecordFile struct {
	Time         time.Time `json:"time,omitempty"`
	PromptUpdate time.Time `json:"prompt_update,omitempty"`
}

// 上报用户信息对象
type ReportInfo struct {
	ActionType ActionType `json:"action_type,omitempty"`
}

func isAlreadyTimeOut(flag string) bool {
	if flag == reportInfoTag && ReportInfoFlag != config.TrueStr {
		return false
	}
	today := time.Now()
	compareTime := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())

	reportFile, err := getTimeRecordMessage()
	if err != nil {
		return true
	}
	if flag == reportInfoTag {
		return reportFile.Time.Before(compareTime)
	} else if flag == promptUpdateTag {
		return reportFile.PromptUpdate.Before(compareTime)
	}
	return false
}

// 上报用户使用信息
func SendReportInfoRequest(reportInfo ReportInfo, url string, profile *config.Profile) {
	jsons, err := json.Marshal(reportInfo)
	if err != nil {
		return
	}

	body := bytes.NewReader(jsons)
	request, err := http.NewRequest(util.PostMethod, url, body)
	if err != nil {
		return
	}

	request.Header.Add(contentTypeKey, tagApplicationJson)

	err = getCredential(request, profile, profile.AuthMode, util.NullString)
	if err != nil {
		return
	}
	response, err := sendSimpleRequest(request, time.Second, 500*time.Millisecond, false)
	if err != nil || !util.IsSuccess(response.StatusCode) {
		if url == ReportInfoUrl {
			SendReportInfoRequest(reportInfo, ReportInfoUrlBackup, profile)
		}
	} else {
		saveTimeRecord(reportInfoTag)
	}
}

// 上报调用接口类信息
func SendCmdReportInfo(profile *config.Profile) {
	defer wg.Done()
	reportInfo := ReportInfo{
		ActionType: debug,
	}
	SendReportInfoRequest(reportInfo, ReportInfoUrl, profile)
}

// 上报帮助类信息
func SendHelpReportInfo(service, operation string, serviceCmd meta.UserParams) {
	defer wg.Done()
	profile, err := getCurrentProfile(serviceCmd)
	if err != nil || profile.IsValid() != nil {
		return
	}
	actionType := view
	if service == util.NullString || operation == util.NullString {
		actionType = overview
	}
	reportInfo := ReportInfo{ActionType: actionType}
	SendReportInfoRequest(reportInfo, ReportInfoUrl, &profile)
}

func (c *Command) help(serviceCmd meta.UserParams, write io.Writer) {
	needReportInfo := isAlreadyTimeOut(reportInfoTag)
	if needReportInfo {
		wg.Add(1)
		go SendHelpReportInfo(c.service, c.operation, serviceCmd)
	}
	c.printHelpInfo(write)
	if needReportInfo {
		wg.Wait()
	}
}

func executeCommand(context *Context, regionValue *meta.UserParamValue) {
	if isAlreadyTimeOut(reportInfoTag) {
		wg.Add(1)
		go SendCmdReportInfo(context.profile)
		context.command.execute(context, regionValue)
		wg.Wait()
		return
	}
	context.command.execute(context, regionValue)
}

func executeHCloudHelp(inputCmd meta.UserParams, command *Command, writer io.Writer) {
	context := initializeCLIContext(command, writer, inputCmd)
	if isAlreadyTimeOut(reportInfoTag) {
		wg.Add(1)
		go SendHelpReportInfo(command.service, command.operation, inputCmd)
		SystemHelp(context)
		wg.Wait()
	} else {
		SystemHelp(context)
	}
}

func getTimeRecordMessage() (TimeRecordFile, error) {
	var reportFile TimeRecordFile
	fileName := filepath.Join(meta.GetRootPath(), "report.json")
	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		fileName = filepath.Join(meta.GetRootPath(), meta.TimeRecordFile)
	}
	b, err := ioutil.ReadFile(fileName)
	if err != nil {
		return reportFile, err
	}
	err = json.Unmarshal(b, &reportFile)
	return reportFile, err
}

func saveTimeRecord(flag string) {
	util.RemovePath(filepath.Join(meta.GetRootPath(), "report.json"))
	reportFile, err := getTimeRecordMessage()
	if err != nil {
		reportFile = TimeRecordFile{}
	}

	if flag == reportInfoTag {
		reportFile.Time = time.Now()
	} else if flag == promptUpdateTag {
		reportFile.PromptUpdate = time.Now()
	} else {
		return
	}

	reportBytes, err := json.Marshal(reportFile)
	if err != nil {
		return
	}
	path := filepath.Join(meta.GetRootPath(), meta.TimeRecordFile)
	err = ioutil.WriteFile(path, reportBytes, 0600)
	if err != nil {
		return
	}
}
