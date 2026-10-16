# RetryFactoryJobInstance

支持重跑作业实例以及上下游的作业实例。该接口功能处于邀测阶段，后续将随功能公测逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/factory/jobs/{{job_name}}/instances/retry`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --job_name
    required    string    path    当前作业名称
  --retry_location
    required    string    body    重跑开始位置，取值有firstNode、errorNode和specifiedNode。
  --retry_task_version
    required    string    body    使用的作业参数，取值有original_version和current_version。
  --begin_time
    optional    integer    body    实例开始时间，当重跑当前作业及其上下游作业实例类型时，该参数有效。
  --concurrent
    optional    integer    body    并行度，当重跑当前作业及其上下游作业实例类型时，该参数有效，默认值为1，取值范围为1到128。
  --end_time
    optional    integer    body    实例结束时间，当重跑当前作业及其上下游作业实例类型时，该参数有效。
  --ignore_obs_monitor
    optional    boolean    body    是否忽略obs监听，默认为true。
  --jobs.[N].job_name
    optional    string    body    重跑的作业名称。
  --jobs.[N].workspace_id
    optional    string    body    工作空间id
  --node_name
    optional    string    body    节点名称。
  --task_retrys.[N].job_id
    optional    integer    body    作业id，当前重跑实例的作业id。
  --task_retrys.[N].plan_time
    optional    integer    body    实例计划时间，13位时间戳，可通过查询作业实例列表接口获取。
  --task_retrys.[N].submit_time
    optional    integer    body    实例提交时间，13位时间戳，可通过查询作业实例列表接口获取。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio RetryFactoryJobInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio RetryFactoryJobInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "begin_time": 1,
    "concurrent": 1,
    "end_time": 1,
    "ignore_obs_monitor": true,
    "jobs": [
      {
        "job_name": "value",
        "workspace_id": "value"
      }
    ],
    "node_name": "value",
    "retry_location": "value",
    "retry_task_version": "value",
    "task_retrys": [
      {
        "job_id": 1,
        "plan_time": 1,
        "submit_time": 1
      }
    ]
  },
  "path": {
    "job_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio RetryFactoryJobInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.1000",
  "error_msg": "Failed to find the job."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
