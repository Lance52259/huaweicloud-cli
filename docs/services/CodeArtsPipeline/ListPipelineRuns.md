# ListPipelineRuns

获取流水线执行记录

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipeline_id
    required    string    path    流水线ID
  --end_time
    optional    string    body    **参数解释**：
    流水线结束时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    时间戳或者yyyy-MM-dd HH:mm:ss格式均可。
    **默认取值**：
    不涉及。
  --executor_ids.[N]
    optional    array<string>    body    **参数解释**：
    执行人ID列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，仅由数字和字母组成。
    **默认取值**：
    不涉及。
  --job_id
    optional    string    body    **参数解释**：
    Job ID，仅在show_job_details为true时生效，用于过滤包含指定Job的执行记录。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    body    **参数解释**：
    查询数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于零。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    body    **参数解释**：
    起始偏移。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于零。
    **默认取值**：
    不涉及。
  --show_job_details
    optional    boolean    body    **参数解释**：
    是否返回Job状态详情。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：返回Job状态列表。
    - false：不返回。
    **默认取值**：
    false。
  --sort_dir
    optional    string    body    **参数解释**：
    排序规则。
    **约束限制**：
    不涉及。
    **取值范围**：
    - asc：按排序字段升序。
    - desc：按排序字段降序。
    **默认取值**：
    不涉及。
  --sort_key
    optional    string    body    **参数解释**：
    排序字段名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    "start_time" - 流水线开始时间。
    "update_time" - 流水线更新时间。
    **默认取值**：
    不涉及。
  --stage_id
    optional    string    body    **参数解释**：
    阶段ID，用于指定返回Job状态详情的阶段。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，仅由数字和字母组成。
    **默认取值**：
    不涉及，为空时默认取流水线最后一个阶段。
  --start_time
    optional    string    body    **参数解释**：
    流水线开始时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    时间戳或者yyyy-MM-dd HH:mm:ss格式均可。
    **默认取值**：
    不涉及。
  --status.[N]
    optional    array<string>    body    **参数解释**：
    流水线状态列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    - COMPLETED：已完成。
    - RUNNING：运行中。
    - FAILED：失败。
    - CANCELED：取消。
    - PAUSED：暂停。
    - SUSPEND：挂起。
    - IGNORED：忽略。
    **默认取值**：
    不涉及。
  --trigger_type.[N]
    optional    array<string>    body    **参数解释**：
    触发类型列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    - Manual：手动触发。
    - Scheduler：定时触发。
    - RollBack：回退触发。
    - CreateTag：Tag事件触发。
    - Note：评论触发。
    - Issue：Issue触发。
    - MR：MR触发。
    - CR：CR触发。
    - Generic：流水线触发器触发。
    - Push：Push事件触发。
    - SubPipeline：子流水线触发。
    **默认取值**：
    不涉及。
  --update_time
    optional    string    body    **参数解释**：
    流水线状态更新时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    时间戳或者yyyy-MM-dd HH:mm:ss格式均可。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListPipelineRuns --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListPipelineRuns --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "executor_ids": [
      {}
    ],
    "job_id": "value",
    "limit": 1,
    "offset": 1,
    "show_job_details": true,
    "sort_dir": "value",
    "sort_key": "value",
    "stage_id": "value",
    "start_time": "value",
    "status": [
      {}
    ],
    "trigger_type": [
      {}
    ],
    "update_time": "value"
  },
  "path": {
    "pipeline_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListPipelineRuns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    **参数解释**：
    查询大小。
    **取值范围**：
    不涉及。
  offset
    integer    **参数解释**：
    起始偏移。
    **取值范围**：
    不涉及。
  pipeline_runs
    array    **参数解释**：
    流水线运行信息列表。
    **取值范围**：
    不涉及。
  pipeline_runs.artifact_params
    object    **参数解释**：
    制品源参数。
    **取值范围**：
    不涉及。
  pipeline_runs.artifact_params.branch_filter
    string    **参数解释**：
    过滤分支。
    **取值范围**：
    不涉及。
  pipeline_runs.artifact_params.organization
    string    **参数解释**：
    docker组织。
    **取值范围**：
    不涉及。
  pipeline_runs.artifact_params.package_name
    string    **参数解释**：
    包名称。
    **取值范围**：
    不涉及。
  pipeline_runs.artifact_params.version
    string    **参数解释**：
    包版本。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params
    object    **参数解释**：
    构建参数。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params.action
    string    **参数解释**：
    合并请求事件类型。
    **取值范围**：
    - open：打开。
    - reopen：重开。
    - update：更新。
    - merge：合并。
  pipeline_runs.build_params.build_type
    string    **参数解释**：
    基于分支还是标签触发。
    **取值范围**：
    - branch：分支触发。
    - tag：标签触发。
  pipeline_runs.build_params.codehub_id
    string    **参数解释**：
    Repo代码仓ID。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params.commit_id
    string    **参数解释**：
    代码仓提交ID。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params.event_type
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
  pipeline_runs.build_params.git_url
    string    **参数解释**：
    代码仓https地址。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params.merge_id
    string    **参数解释**：
    合并请求ID。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params.message
    string    **参数解释**：
    代码仓提交信息。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params.source_branch
    string    **参数解释**：
    源分支。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params.source_codehub_http_url
    string    **参数解释**：
    源Repo代码仓http地址。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params.source_codehub_id
    string    **参数解释**：
    源Repo代码仓ID。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params.source_codehub_url
    string    **参数解释**：
    源Repo代码仓地址。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params.tag
    string    **参数解释**：
    标签。
    **取值范围**：
    不涉及。
  pipeline_runs.build_params.target_branch
    string    **参数解释**：
    目标分支。
    **取值范围**：
    不涉及。
  pipeline_runs.detail_url
    string    **参数解释**：
    详情页地址，如果x-auth-token中的region信息为空，则详情页地址也返回空。
    **取值范围**：
    不涉及。
  pipeline_runs.end_time
    integer    **参数解释**：
    流水线结束时间。
    **取值范围**：
    不涉及。
  pipeline_runs.executor_id
    string    **参数解释**：
    执行人ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  pipeline_runs.executor_name
    string    **参数解释**：
    执行人名称。
    **取值范围**：
    不涉及。
  pipeline_runs.modify_url
    string    **参数解释**：
    修改页地址，如果x-auth-token中的region信息为空，则修改页地址也返回空。
    **取值范围**：
    不涉及。
  pipeline_runs.pipeline_id
    string    **参数解释**：
    流水线ID，可以通过[查询流水线列表](ListPipelines.xml)接口，其中pipelines.pipelineId即为流水线ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  pipeline_runs.pipeline_run_id
    string    **参数解释**：
    流水线运行实例ID，[启动流水线](RunPipeline.xml)接口的返回值即为流水线运行实例ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  pipeline_runs.run_number
    integer    **参数解释**：
    流水线运行序号。
    **取值范围**：
    大于等于 1。
  pipeline_runs.stage_status_list
    array    **参数解释**：
    阶段信息列表。
    **取值范围**：
    不涉及。
  pipeline_runs.stage_status_list.end_time
    string    **参数解释**：
    阶段结束时间。
    **取值范围**：
    不涉及。
  pipeline_runs.stage_status_list.id
    string    **参数解释**：
     阶段ID。
    **取值范围**：
    不涉及。
  pipeline_runs.stage_status_list.name
    string    **参数解释**：
    阶段名称。
    **取值范围**：
    仅支持输入中文、大小写英文字母、数字、'-'、'_'、','、';'、':'、'.'、'/'、'('、')'、'（'、'）'及空格，其中空格不可在名称开头或结尾使用，且长度为[1,128]个字符。
  pipeline_runs.stage_status_list.sequence
    integer    **参数解释**：
    阶段序列号，0代表第一个流水线阶段。
    **取值范围**：
    大于等于零。
  pipeline_runs.stage_status_list.start_time
    string    **参数解释**：
    阶段开始时间。
    **取值范围**：
    不涉及。
  pipeline_runs.stage_status_list.status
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
  pipeline_runs.start_time
    integer    **参数解释**：
    流水线开始时间。
    **取值范围**：
    不涉及。
  pipeline_runs.status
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
  pipeline_runs.trigger_type
    string    **参数解释**：
    触发类型
    **取值范围**：
    - Manual：手动触发。
    - Scheduler：定时任务。
    - MR：MR触发。
    - Push：Push事件触发。
    - CreateTag：Tag事件触发。
    - Issue：Issue触发。
    - Note：评论触发。
  total
    integer    **参数解释**：
    执行记录总数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 10,
  "offset": 0,
  "pipeline_runs": [
    {
      "artifact_params": null,
      "build_params": {
        "action": null,
        "build_type": "branch",
        "codehub_id": 2111669099,
        "commit_id": "984404f1a7cff7c0d01925dc1eaec00aacf0dcd4",
        "event_type": "Manual",
        "git_url": "https://example.com/0915-demo-build-lint00001/build-codecheck-example.git",
        "merge_id": null,
        "message": "更新 readme2.md",
        "source_branch": null,
        "source_codehub_http_url": "string",
        "source_codehub_id": "string",
        "source_codehub_url": "string",
        "tag": null,
        "target_branch": "master"
      },
      "detail_url": "string",
      "end_time": 1674962423000,
      "executor_id": "847a5317086c41798469d0868535943a",
      "executor_name": "beta环境账号",
      "modify_url": "string",
      "pipeline_id": "6d7fcc4192b14d928dd86dcc0ab5a88f",
      "pipeline_run_id": "6fd46591ad9f46dda269af2868e27f41",
      "run_number": 11,
      "stage_status_list": [
        {
          "end_time": null,
          "id": "string",
          "name": "阶段_1",
          "sequence": 0,
          "start_time": null,
          "status": "FAILED"
        }
      ],
      "start_time": 1674962399000,
      "status": "FAILED",
      "trigger_type": "Manual"
    }
  ],
  "total": 11
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
