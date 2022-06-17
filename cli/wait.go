// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "bytes"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "log"
    "net/http"
    "time"
)

type WaitContext struct {
    WaitRequest  meta.CLIRequest
    debugRequest meta.CLIRequest
    profile      *config.Profile
    JobId        string
    Response     *http.Response
    WaitOpera    *meta.WaitDefinition
}

func buildWaitContext(cliContext *Context, response *http.Response) (*WaitContext, error) {
    waitCtx := new(WaitContext)
    waitCtx.profile = cliContext.profile
    waitCtx.debugRequest = cliContext.debugRequest
    bodyBytes, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return waitCtx, util.AddCliErrorTag(util.GetMessageWithTwoParam(util.MSG_WAIT_TIMEOUT_ERROR, cliContext.command.operation, err.Error()))
    }

    var bodyMap = make(map[string]interface{})
    err = util.ConvertStrToMap(string(bodyBytes), &bodyMap)
    if err != nil {
        return waitCtx, util.AddOpenApiErrorTag(util.GetMessageWithTwoParam(util.MSG_WAIT_TIMEOUT_ERROR, cliContext.command.operation, err.Error()))
    }

    response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))
    waitCtx.JobId = util.GetString(bodyMap, "job_id")

    return waitCtx, nil
}

func (wCtx *WaitContext) setWaitRequest() {
    waitMap := make(map[string]string)
    waitMap["region"] = wCtx.profile.Region
    waitMap["project_id"] = wCtx.profile.Region
    waitMap["job_id"] = wCtx.JobId
    wCtx.WaitRequest.Path = assignmentToPath(wCtx.WaitOpera.Path, waitMap)
    wCtx.WaitRequest.Scheme = wCtx.WaitOpera.Scheme
    wCtx.WaitRequest.Method = wCtx.WaitOpera.Method
}

func (wCtx *WaitContext) doWait(write io.Writer) {
    wCtx.setWaitRequest()

    var leftLoopCount = maxWaitLoop
    for ; leftLoopCount > 0; leftLoopCount-- {
        // wait 5s
        time.Sleep(5 * time.Second)

        response, err := restInvoke(&(wCtx.WaitRequest), &(wCtx.debugRequest), wCtx.profile, write)
        if err != nil {
            util.Errorln(err)
            break
        }

        if !util.IsSuccess(response.StatusCode) {
            log.Println(response.Status)
            break
        }

        bodyBytes, err := ioutil.ReadAll(response.Body)
        if err != nil {
            util.Errorln(util.AddCliErrorTag(err))
            break
        }

        var bodyMap = make(map[string]interface{})
        err = util.ConvertStrToMap(string(bodyBytes), &bodyMap)
        if err != nil {
            util.Errorln(util.AddCliErrorTag(err))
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
            util.Errorln(util.AddCliErrorTag(err))
        }
    }

    if leftLoopCount > 0 {
        util.Errorln(util.AddCliErrorTag(util.GetMessage(util.MSG_WAIT_COMMAND_COMPLETE_TIMEOUT_ERROR)))
    }
    util.Errorln(util.AddCliErrorTag(util.GetMessage(util.MSG_CHECK_THE_COMMAND_STATUS_BY_JOB_ID_ERROR)))
}

func isJobFinish(statusMap map[string]interface{}, waitOpera *meta.WaitDefinition) bool {
    for index := 0; index < len(waitOpera.Status); index++ {
        if statusMap["status"] == waitOpera.Status[index] {
            return false
        }
    }

    return true
}
