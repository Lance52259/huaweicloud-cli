# ListFtArtifacts

查询精调训练任务产物列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/ft-artifacts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
  --epoch
    optional    integer    query    轮数。
  --limit
    optional    integer    query    返回的数据条目数。
  --loss
    optional    number    query    loss值。
  --offset
    optional    integer    query    数据条目偏移量。
  --order_by_create_time_asc
    optional    boolean    query    是否按照创建时间排序。
  --status
    optional    string    query    状态。
  --steps
    optional    integer    query    步数。
```

## 请求示例

1. 执行 `hcloud ModelArts ListFtArtifacts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListFtArtifacts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "training_job_id": "value"
  },
  "query": {
    "epoch": 1,
    "limit": 1,
    "loss": 1,
    "offset": 1,
    "order_by_create_time_asc": true,
    "status": "value",
    "steps": 1
  }
}
```

```bash
hcloud ModelArts ListFtArtifacts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    本次查询到的数据条目数。
  artifact_info.[N].artifact_type
    string    产物类型，可选值：final(最终产物)、middle(中间产物)。
  artifact_info.[N].is_best
    boolean    是否最优。
  artifact_info.[N].artifact_id
    string    产物id。最终产物为模型ID，中间产物为断点ID。
  artifact_info.[N].continue_train_nums
    integer    续训任务数量。
  artifact_info.[N].asset_id
    string    产物发布成功后的资产id。
  artifact_info.[N].asset_name
    string    产物发布成功后的资产名称。
  artifact_info.[N].status
    string    发布状态。
  artifact_info.[N].epoch
    integer    轮数。
  artifact_info.[N].steps
    integer    步数。
  artifact_info.[N].loss
    number    loss值
  artifact_info.[N].create_time
    string    创建时间。
  artifact_info.[N].publish_error_msg
    string    产物发布失败的错误信息。
  artifact_info.[N].task_infos.[N].checkpoint_id
    string    中间产物id。
  artifact_info.[N].task_infos.[N].continue_task_id
    string    续训任务id。
  artifact_info.[N].task_infos.[N].continue_task_name
    string    续训任务名称。
  artifact_info.[N].task_infos.[N].continue_train_type
    string    续训训练类型。
  artifact_info.[N].task_infos.[N].skipped_steps
    integer    跳过步数，0表示不跳过。
  artifact_info.[N].task_infos.[N].restore_training
    integer    是否续训任务。
    0: 非续训, 1:续训。
  artifact_info.[N].task_infos.[N].create_time
    string    创建时间。
  artifact_info.[N].task_infos.[N].checkpoint_config
    string    中间产物配置信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "artifact_info": [
    {
      "artifact_id": "string",
      "artifact_type": "string",
      "asset_id": "string",
      "asset_name": "string",
      "continue_train_nums": 1,
      "create_time": "string",
      "epoch": 0,
      "is_best": true,
      "loss": 0,
      "publish_error_msg": "string",
      "status": "string",
      "steps": 0,
      "task_infos": [
        {
          "checkpoint_config": "string",
          "checkpoint_id": "string",
          "continue_task_id": "string",
          "continue_task_name": "string",
          "continue_train_type": "string",
          "create_time": "string",
          "restore_training": 0,
          "skipped_steps": 0
        }
      ]
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.2755",
  "error_msg": "Job not found.",
  "error_solution": "Check whether the training job in the request is valid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
