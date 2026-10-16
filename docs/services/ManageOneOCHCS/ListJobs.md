# ListJobs

查询作业列表。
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
- 请求方式：`POST /rest/moautoops/v1/jobs/query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --alarmGroupId
    optional    string    body    告警分组ID，最大长度128。
  --alarmId
    optional    string    body    告警ID，最大长度128。
  --ciInstanceId
    optional    string    body    归属资源实例ID，最大长度36。
  --ciType
    optional    string    body    归属资源类型，最大长度64。
  --executeMode
    optional    string    body    执行方式，可取值为：
    * manual  （手动执行）
    * once    （定时单次执行）
    * repeat  （周期执行）
    * event   （告警触发执行）
  --executor
    optional    string    body    执行人，最大长度64。
  --lastExecuteStatus
    optional    string    body    作业状态，可取值为：
    * success （执行成功）
    * failed （执行失败）
    * partial_success （部分成功）
    * executing （执行中）
    * timeout （执行超时）
    * stop （执行终止）
  --lastExecuteTimeBefore
    optional    integer    body    查询该时间之前执行的任务。
  --lastExecuteTimeRange
    optional    string    body    查询最近一段时间的任务，可取值为：
    * lastWeek （最近7天）
    * lastMouth （最近30天）
    * lastThreeMouth （最近90天）
  --lastExecuteTimeSince
    optional    integer    body    查询该时间之后执行的任务。
  --limit
    optional    integer    body    数量，最大值1000。
  --name
    optional    string    body    作业名称，最大长度256。
  --offset
    optional    integer    body    偏移。
  --operationName
    optional    string    body    操作名称，最大长度256。
  --sort
    optional    string    body    排序字段。可取字段为：
    * lastExecuteTime
    * name
    * updateTime
  --startingStatus
    optional    string    body    启动状态，可取值为：
    * on （启动）
    * off （暂停）
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarmGroupId": "value",
    "alarmId": "value",
    "ciInstanceId": "value",
    "ciType": "value",
    "executeMode": "value",
    "executor": "value",
    "lastExecuteStatus": "value",
    "lastExecuteTimeBefore": 1,
    "lastExecuteTimeRange": "value",
    "lastExecuteTimeSince": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "operationName": "value",
    "sort": "value",
    "startingStatus": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "createType": "custom",
      "executeMode": "manual",
      "executor": "admin",
      "frequency": null,
      "fretime": 0,
      "id": "5076D003447E4220ABFF0A95AE0D6DF0",
      "jobType": "operation",
      "lastExecuteStatus": null,
      "lastExecuteTime": "0",
      "name": "111",
      "operationId": "65662EDD6F084A44A2A27AE103F063CC",
      "operationName": "shell",
      "sameParams": true,
      "startTime": 0,
      "startingStatus": "on",
      "supportDownload": false,
      "supportHtml": false,
      "updateTime": 1583998067770,
      "version": 0
    }
  ],
  "total": 20
}
```

## 常见错误码

该云服务暂无内置错误码数据。
