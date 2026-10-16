# ListFailureJobs

查询所有保护组失败任务列表或者指定保护组下的所有失败任务列表。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/task-center/failure-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --failure_status
    optional    string    query    失败任务状态。createFail：表示创建失败。deleteFail：表示删除失败。attachFail：表示挂载失败。detachFail：表示卸载失败。expandFail：表示扩容失败。resizeFail：表示变更规格失败。startFail：表示开启保护失败。stopFail：表示停止保护失败。reverseFail：表示切换失败。failoverFail：表示故障切换失败。reprotectFail : 表示重保护失败。
  --limit
    optional    integer    query    每次请求返回结果个数限制。取值范围为[0,1000]的正整数，默认值为1000。
  --offset
    optional    integer    query    每次请求开始的下标，即偏移量，默认值为0。offset必须为数字，不能为负数。
  --resource_name
    optional    string    query    保护组资源名称。
  --resource_type
    optional    string    query    资源类型。server_groups：表示保护组。protected_instances：表示保护实例。replications：表示复制对。disaster_recovery_drills：表示容灾演练。
  --server_group_id
    optional    string    query    保护组ID。
```

## 请求示例

1. 执行 `hcloud SDRS ListFailureJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SDRS ListFailureJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "failure_status": "value",
    "limit": 1,
    "offset": 1,
    "resource_name": "value",
    "resource_type": "value",
    "server_group_id": "value"
  }
}
```

```bash
hcloud SDRS ListFailureJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failure_jobs.[N].job_type
    string    任务名称。
  failure_jobs.[N].job_status
    string    任务状态。当前仅支持“FAIL”。FAIL：表示任务失败。
  failure_jobs.[N].begin_time
    string    任务操作时间。默认格式为："yyyy-MM-ddTHH:mm:ss.SSSZ"，例："2019-04-01T12:00:00.000Z"。
  failure_jobs.[N].job_id
    string    任务id。执行异步API命令下发成功的返回参数。
  failure_jobs.[N].failure_status
    string    失败任务状态。createFail：表示创建失败。deleteFail：表示删除失败。attachFail：表示挂载失败。detachFail：表示卸载失败。expandFail：表示扩容失败。resizeFail：表示变更规格失败。startFail：表示开启保护失败。stopFail：表示停止保护失败。reverseFail：表示切换失败。failoverFail：表示故障切换失败。reprotectFail : 表示重保护失败。
  failure_jobs.[N].resource_id
    string    资源ID。
  failure_jobs.[N].resource_name
    string    资源名称。
  failure_jobs.[N].error_code
    string    任务失败错误码。
  failure_jobs.[N].fail_reason
    string    任务失败原因。
  failure_jobs.[N].resource_type
    string    资源类型。
    server_groups：表示保护组。
    protected_instances：表示保护实例。
    replications：表示复制对。
    disaster_recovery_drills：表示容灾演练。
  count
    integer    列表中失败任务个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "failure_jobs": [
    {
      "begin_time": "2019-01-21T12:56:35.754Z",
      "error_code": "EVS.2024",
      "fail_reason": "SdrsGenerateNativeServerParamsTask-fail:volume is error!",
      "failure_status": "createFail",
      "job_id": "ff808082686f229a0168707beaab014e",
      "job_status": "FAIL",
      "job_type": "createProtectedInstance",
      "resource_id": "17984002-ad8a-438b-8ba6-b850224634c5",
      "resource_name": "Protected-Instance-ab14",
      "resource_type": "protectedInstance"
    },
    {
      "begin_time": "2019-01-21T12:56:15.591Z",
      "error_code": "EVS.2024",
      "fail_reason": "SdrsGenerateNativeServerParamsTask-fail:volume is error!",
      "failure_status": "createFail",
      "job_id": "ff808082686f229a0168707b9be9013e",
      "job_status": "FAIL",
      "job_type": "createProtectedInstance",
      "resource_id": "897f57b2-6e94-4179-b414-9532726c59f2",
      "resource_name": "Protected-Instance-5e2e",
      "resource_type": "protectedInstance"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
