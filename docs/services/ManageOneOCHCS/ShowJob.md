# ShowJob

查看作业详情。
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
- 请求方式：`GET /rest/moautoops/v1/jobs/{{jobId}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --jobId
    required    string    path    作业Id。最大长度64。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowJob --cli-profile=profileName --jobId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "executeMode": "repeat",
  "frequency": "day",
  "fretime": 1,
  "id": "MO_ID_ALERM",
  "inputParams": [],
  "jobType": "operation",
  "lastExecuteStatus": "failed",
  "lastExecuteTime": "1585133839361",
  "name": "test",
  "operationId": "check_resources_managed",
  "operationName": "test",
  "sameParams": true,
  "startTime": 1585047439275,
  "startingStatus": "on",
  "targets": [
    {
      "id": "local",
      "ip": null,
      "name": null,
      "runningStatus": null,
      "type": null
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
