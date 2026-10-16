# BatchShowPipelinesLatestStatus

批量获取流水线状态

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/api/pipelines/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N]
    required    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline BatchShowPipelinesLatestStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline BatchShowPipelinesLatestStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline BatchShowPipelinesLatestStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  artifact_params
    object    **参数解释**：
    制品源参数。
    **取值范围**：
    不涉及。
  artifact_params.branch_filter
    string    **参数解释**：
    过滤分支。
    **取值范围**：
    不涉及。
  artifact_params.organization
    string    **参数解释**：
    docker组织。
    **取值范围**：
    不涉及。
  artifact_params.package_name
    string    **参数解释**：
    包名称。
    **取值范围**：
    不涉及。
  artifact_params.version
    string    **参数解释**：
    包版本。
    **取值范围**：
    不涉及。
  build_params
    object    **参数解释**：
    构建参数。
    **取值范围**：
    不涉及。
  build_params.action
    string    **参数解释**：
    合并请求事件类型。
    **取值范围**：
    - open：打开。
    - reopen：重开。
    - update：更新。
    - merge：合并。
  build_params.build_type
    string    **参数解释**：
    基于分支还是标签触发。
    **取值范围**：
    - branch：分支触发。
    - tag：标签触发。
  build_params.codehub_id
    string    **参数解释**：
    Repo代码仓ID。
    **取值范围**：
    不涉及。
  build_params.commit_id
    string    **参数解释**：
    代码仓提交ID。
    **取值范围**：
    40位字符。
  build_params.event_type
    string    **参数解释**：
    运行事件类型。
    **取值范围**：
    - Manual：手动触发。
    - Scheduler：定时任务。
    - MR：MR触发。
    - Push：Push事件触发。
    - CreateTag：Tag事件触发。
    - Issue：Issue触发。
    - Note：评论触发。
  build_params.git_url
    string    **参数解释**：
    代码仓https地址。
    **取值范围**：
    不涉及。
  build_params.merge_id
    string    **参数解释**：
    合并请求ID。
    **取值范围**：
    不涉及。
  build_params.message
    string    **参数解释**：
    代码仓提交信息。
    **取值范围**：
    不涉及。
  build_params.source_branch
    string    **参数解释**：
    源分支。
    **取值范围**：
    不涉及。
  build_params.source_codehub_http_url
    string    **参数解释**：
    源Repo代码仓http地址。
    **取值范围**：
    不涉及。
  build_params.source_codehub_id
    string    **参数解释**：
    源Repo代码仓ID。
    **取值范围**：
    不涉及。
  build_params.source_codehub_url
    string    **参数解释**：
    源Repo代码仓地址。
    **取值范围**：
    不涉及。
  build_params.tag
    string    **参数解释**：
    标签。
    **取值范围**：
    不涉及。
  build_params.target_branch
    string    **参数解释**：
    目标分支。
    **取值范围**：
    不涉及。
  detail_url
    string    **参数解释**：
    详情页地址。
    **取值范围**：
    不涉及。
  end_time
    integer    **参数解释**：
    流水线结束时间。
    **取值范围**：
    不涉及。
  executor_id
    string    **参数解释**：
    执行人ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  executor_name
    string    **参数解释**：
    执行人名称。
    **取值范围**：
    不涉及。
  modify_url
    string    **参数解释**：
    修改页地址。
    **取值范围**：
    不涉及。
  pipeline_id
    string    **参数解释**：
    流水线ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  pipeline_run_id
    string    **参数解释**：
    流水线运行实例ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  run_number
    integer    **参数解释**：
    流水线运行序号。
    **取值范围**：
    大于等于 1。
  stage_status_list
    array    **参数解释**：
    阶段状态信息列表，包含各阶段的详细状态信息。
    **约束限制**：
    不涉及。
  stage_status_list.end_time
    string    **参数解释**：
    阶段结束时间。
    **取值范围**：
    不涉及。
  stage_status_list.name
    string    **参数解释**：
    阶段名称。
    **取值范围**：
    仅支持输入中文、大小写英文字母、数字、'-'、'_'、','、';'、':'、'.'、'/'、'('、')'、'（'、'）'及空格，其中空格不可在名称开头或结尾使用，且长度为[1,128]个字符。
  stage_status_list.sequence
    integer    **参数解释**：
    阶段序列号，0代表第一个流水线阶段。
    **取值范围**：
    大于等于零。
  stage_status_list.start_time
    string    **参数解释**：
    阶段开始时间。
    **取值范围**：
    不涉及。
  stage_status_list.status
    string    **参数解释**：
    流水线阶段状态。
    **取值范围**：
    - INIT：初始化。
    - QUEUED：排队。
    - RUNNING：运行中。
    - CANCELED：取消。
    - COMPLETED：已完成。
    - FAILED：失败。
    - SKIPPED：跳过。
    - IGNORED：忽略。
    - PAUSED：暂停。
    - SUSPEND：挂起。
    - ASYNC_RUNNING：异步运行。
    - ASYNC_FAILED：异步失败。
    - UNSELECTED：未选择。
    - REDISPATCH：重新调度。
  start_time
    integer    **参数解释**：
    流水线开始时间。
    **取值范围**：
    不涉及。
  status
    string    **参数解释**：
    流水线运行实例状态。
    **取值范围**：
    - COMPLETED：已完成。
    - RUNNING：运行中。
    - FAILED：失败。
    - CANCELED：取消。
    - PAUSED：暂停。
    - SUSPEND：挂起。
    - IGNORED：忽略。
  trigger_type
    string    **参数解释**：
    触发类型。
    **取值范围**：
    - Manual：手动触发。
    - Scheduler：定时任务。
    - MR：MR触发。
    - Push：Push事件触发。
    - CreateTag：Tag事件触发。
    - Issue：Issue触发。
    - Note：评论触发。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "artifact_params": null,
    "build_params": {
      "action": null,
      "build_type": "branch",
      "codehub_id": 2111679719,
      "commit_id": "0cfeedae26b21e79cee71fea6497db329f06ea8e",
      "event_type": "Manual",
      "git_url": "https://example.com/CloudPipelinezycs00001/2000.git",
      "merge_id": null,
      "message": "更新 file.md",
      "source_branch": null,
      "source_codehub_http_url": "string",
      "source_codehub_id": "string",
      "source_codehub_url": "string",
      "tag": null,
      "target_branch": "master"
    },
    "detail_url": "string",
    "end_time": 1674958429000,
    "executor_id": "847a5317086c41798469d0868535943a",
    "executor_name": "beta环境账号",
    "modify_url": "string",
    "pipeline_id": "bfbc13d216c344ab9905716a0c88f9c6",
    "pipeline_run_id": "dd6dca8c68974640b9ce4fe6dbc8089f",
    "run_number": 42,
    "stage_status_list": [
      {
        "end_time": null,
        "name": "构建和检查",
        "sequence": 0,
        "start_time": null,
        "status": "UNSELECTED"
      }
    ],
    "start_time": 1674958376000,
    "status": "FAILED",
    "trigger_type": "Manual"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
