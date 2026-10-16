# ShowJobHistoryDetail

查看历史作业详情。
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
- 请求方式：`GET /rest/moautoops/v1/job-histories/{{jobHistoryId}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --jobHistoryId
    required    string    path    历史作业Id。数字，最大长度19位。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowJobHistoryDetail --cli-profile=profileName --jobHistoryId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "costTime": 5616,
  "endTime": "1584171929285",
  "executeEnvironment": "agent",
  "executeMode": "manual",
  "executingCount": 0,
  "executor": "admin",
  "failCode": null,
  "failDetail": null,
  "failedCount": 1,
  "graphContent": null,
  "id": "4011",
  "inputParams": [
    {
      "datatype": null,
      "fileName": null,
      "hide": false,
      "mandatory": false,
      "paramDesc": null,
      "paramId": "6056",
      "paramName": "user",
      "paramSeq": 0,
      "paramType": "text",
      "paramValue": "dbuser",
      "paramValueExt": [],
      "validateRule": null
    }
  ],
  "jobId": null,
  "jobName": "shell",
  "jobStatus": "failed",
  "jobType": "operation",
  "name": "shell20200314154523",
  "operationId": "FFFF116056654CFEB2496AFEC21D1B28",
  "operationName": "shell",
  "outputParams": [],
  "remark": null,
  "scriptContent": "eeee",
  "scriptLanguage": "shell",
  "startTime": "1584171923669",
  "successCount": 0,
  "taskInfos": [],
  "waitingCount": 0
}
```

## 常见错误码

该云服务暂无内置错误码数据。
