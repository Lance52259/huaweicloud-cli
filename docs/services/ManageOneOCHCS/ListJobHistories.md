# ListJobHistories

查询历史作业列表。
|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier 1|
|数据一致性|最终一致，不一致时长<1min|
|吞吐量|60次/分钟|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/moautoops/v1/job-histories`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --eventInstanceId
    optional    string    body    事件实例ID。
  --eventType
    optional    string    body    触发事件类型，最大长度128。可取值为：
    * alarm：告警
  --executeMode
    optional    string    body    执行方式，可取值为：
    * manual  （手动执行）
    * once    （定时单次执行）
    * repeat   (周期执行)
  --executeStatus
    optional    string    body    作业状态，可取值为：
    * success （执行成功）
    * failed （执行失败）
    * partial_success （部分成功）
    * executing （执行中）
    * timeout （执行超时）
    * stop （执行终止）
  --executor
    optional    string    body    执行人，最大长度64。
  --jobId
    optional    string    body    作业Id，最大长度64。
  --jobType
    optional    string    body    作业类型，可取值为：
    *  operation  （操作）
    *  workflow （编排）
  --limit
    optional    integer    body    数量，最大1000。
  --name
    optional    string    body    作业名称，最大长度256。
  --offset
    optional    integer    body    偏移。
  --operationId
    optional    string    body    操作Id，最大长度64。
  --operationName
    optional    string    body    操作名称，最大长度256。
  --remark
    optional    string    body    备注，最大长度128。
  --sort
    optional    string    body    排序字段，最大长度64，'-'开头表示降序。可取值为：
    *  startTime 
    *  endTime
    *  costTime 
    *  name
  --startTimeBefore
    optional    integer    body    查询该时间之前执行的任务，格式为时间戳。
  --startTimeSince
    optional    integer    body    查询该时间之后执行的任务，格式为时间戳。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListJobHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListJobHistories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "eventInstanceId": "value",
    "eventType": "value",
    "executeMode": "value",
    "executeStatus": "value",
    "executor": "value",
    "jobId": "value",
    "jobType": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "operationId": "value",
    "operationName": "value",
    "remark": "value",
    "sort": "value",
    "startTimeBefore": 1,
    "startTimeSince": 1
  }
}
```

```bash
hcloud ManageOneOCHCS ListJobHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobHistories": [
    {
      "costTime": 49680,
      "endTime": "1584321121439",
      "executeMode": "manual",
      "executingCount": 0,
      "executor": "admin",
      "failCode": null,
      "failedCount": 0,
      "id": "4020",
      "jobId": "2A1E226F35B74007A8083F961C61B2BB",
      "jobName": "test_20200316091111",
      "jobStatus": "success",
      "jobType": "workflow",
      "name": "test_20200316091111",
      "operationId": "mo_1034",
      "operationName": "test_20200316091111",
      "remark": null,
      "startTime": "1584321071759",
      "successCount": 0,
      "supportDownload": true,
      "supportHtml": false,
      "waitingCount": 0
    }
  ],
  "total": 1231
}
```

## 常见错误码

该云服务暂无内置错误码数据。
