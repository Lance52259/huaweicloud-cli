// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "bytes"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "log"
    "net/http"
    "time"
)

type WaitContext struct {
    WaitRequest meta.CLIRequest
    Region      string
    Project     string
    JobId       string
    Response    *http.Response
    WaitOpera   *meta.WaitDefinition
}

func buildWaitContext(cliContext *Context, response *http.Response) (*WaitContext, error) {

    waitCtx := new(WaitContext)
    waitCtx.Region = cliContext.region
    waitCtx.Project = cliContext.projectId

    bodyBytes, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return waitCtx, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_WAIT_TIMEOUT_ERROR, config.Language, cliContext.command.operation, err.Error()))
    }

    var bodyMap = make(map[string]interface{})
    err = util.ConvertStrToMap(string(bodyBytes), &bodyMap)
    if err != nil {
        return waitCtx, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_WAIT_TIMEOUT_ERROR, config.Language, cliContext.command.operation, err.Error()))
    }

    response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))
    waitCtx.JobId = util.GetString(bodyMap, "job_id")

    return waitCtx, nil
}

func (wCtx *WaitContext) setWaitRequest() {

    waitMap := make(map[string]string)
    waitMap["region"] = wCtx.Region
    waitMap["project_id"] = wCtx.Project
    waitMap["job_id"] = wCtx.JobId
    wCtx.WaitRequest.Path = util.Render(wCtx.WaitOpera.Path, waitMap)
    wCtx.WaitRequest.Scheme = wCtx.WaitOpera.Scheme
    wCtx.WaitRequest.Method = wCtx.WaitOpera.Method
}

func (wCtx *WaitContext) doWait() {

    wCtx.setWaitRequest()

    var leftLoopCount = maxWaitLoop
    for ; leftLoopCount > 0; leftLoopCount-- {
        // wait 5s
        time.Sleep(5 * time.Second)

        response, err := restInvoke(&wCtx.WaitRequest)
        if err != nil {
            util.Errorln(err)
            break
        }

        if !isSuccess(response.StatusCode) {
            log.Println(response.Status)
            break
        }

        bodyBytes, err := ioutil.ReadAll(response.Body)
        if err != nil {
            util.CliError.Errorln(err)
            break
        }

        var bodyMap = make(map[string]interface{})
        err = util.ConvertStrToMap(string(bodyBytes), &bodyMap)
        if err != nil {
            util.CliError.Errorln(err)
            break
        }

        if isJobFinish(bodyMap, wCtx.WaitOpera) {
            // Restore the io.ReadCloser to its original state
            response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))
            wCtx.Response = response
            return
        }

        err = response.Body.Close()
        if err != nil {
            util.CliError.Errorln(err)
        }
    }

    if leftLoopCount > 0 {
        util.CliError.Errorln(util.GetMessage(util.MSG_WAIT_COMMAND_COMPLETE_TIMEOUT_ERROR, config.Language))
    }
    util.CliError.Errorln(util.GetMessage(util.MSG_CHECK_THE_COMMAND_STATUS_BY_JOB_ID_ERROR, config.Language))
}
