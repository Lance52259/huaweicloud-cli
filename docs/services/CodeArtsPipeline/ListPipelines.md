# ListPipelines

获取流水线列表/获取项目下流水线执行状况

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/api/pipelines/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --by_group
    optional    boolean    body    **参数解释**：
    是否分组查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是分组查询。
    - false：不是分组查询。
    **默认取值**：
    不涉及。
  --component_id
    optional    string    body    **参数解释**：
    微服务ID。可以通过[查询微服务列表](ListMicroservice.xml)接口获取，其中data.id即为微服务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符串。
    **默认取值**：
    不涉及。
  --creator_id
    optional    string    body    **参数解释**：
    创建人ID，用户的userId。
    **约束限制**：
    不涉及。
    **取值范围**：
    每个ID为32位字符串。
    **默认取值**：
    不涉及。
  --creator_ids.[N]
    optional    array<string>    body    **参数解释**：
    创建人ID列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    每个ID为32位字符串。
    **默认取值**：
    不涉及。
  --dev_uc_security_level_list.[N]
    optional    array<integer>    body    **参数解释**：
    DevUC流水线密级列表。
    **约束限制**：
    非涉密场景无该字段。
    **取值范围**：
    零及以上正整数。
    0：未设置密级。
    1：最低密级。
    **默认取值**：
    不涉及。
  --end_time
    optional    string    body    **参数解释**：
    流水线结束时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --exclude_pipeline_id
    optional    string    body    **参数解释**：
    排除的流水线ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，仅由数字和字母组成。
    **默认取值**：
    不涉及。
  --executor_ids.[N]
    optional    array<string>    body    **参数解释**：
    执行人ID列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    每个ID为32位字符串。
    **默认取值**：
    不涉及。
  --group_path_id
    optional    string    body    **参数解释**：
    流水线分组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --include_pipeline_id
    optional    string    body    **参数解释**：
    包含的流水线ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，仅由数字和字母组成。
    **默认取值**：
    不涉及。
  --is_banned
    optional    boolean    body    **参数解释**：
    是否包含被禁用的流水线。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：包含被禁用的流水线。
    - false：不包含被禁用的流水线。
    **默认取值**：
    不涉及。
  --is_publish
    optional    boolean    body    **参数解释**：
    是否为变更流水线。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：是变更流水线。
    - false：非变更流水线。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    body    **参数解释**：
    查询数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --manifest_version_list.[N]
    optional    array<string>    body    **参数解释**：
    流水线版本列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --name
    optional    string    body    **参数解释**：
    流水线名称，支持模糊查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    body    **参数解释**：
    起始偏移。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --pipeline_run_update_time
    optional    string    body    **参数解释**：
    流水线运行更新时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    时间戳或yyyy-MM-dd HH:mm:ss格式。
    **默认取值**：
    不涉及。
  --project_id
    optional    string    body    **参数解释**：
    CodeArts项目ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    每个项目ID为32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --project_ids.[N]
    optional    array<string>    body    **参数解释**：
    CodeArts项目ID列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    每个项目ID为32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --query_new
    optional    boolean    body    **参数解释**：
    是否只查询新版流水线。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：只查询新版流水线。
    - false：不只查询新版流水线。
    **默认取值**：
    true。
  --security_level_list.[N]
    optional    array<integer>    body    **参数解释**：
    流水线密集等级。
    **约束限制**：
    非涉密场景无该字段。
    **取值范围**：
    零及以上正整数。
    0：未设置密级。
    1：最低密级。
    **默认取值**：
    不涉及。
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
    - name：流水线名。
    - create_time：创建时间。
    - update_time：更新时间。
    **默认取值**：
    不涉及。
  --start_time
    optional    string    body    **参数解释**：
    流水线开始时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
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
  --tag_list.[N]
    optional    array<string>    body    **参数解释**：
    流水线标签列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListPipelines --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListPipelines --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "by_group": true,
    "component_id": "value",
    "creator_id": "value",
    "creator_ids": [
      {}
    ],
    "dev_uc_security_level_list": [
      {}
    ],
    "end_time": "value",
    "exclude_pipeline_id": "value",
    "executor_ids": [
      {}
    ],
    "group_path_id": "value",
    "include_pipeline_id": "value",
    "is_banned": true,
    "is_publish": true,
    "limit": 1,
    "manifest_version_list": [
      {}
    ],
    "name": "value",
    "offset": 1,
    "pipeline_run_update_time": "value",
    "project_id": "value",
    "project_ids": [
      {}
    ],
    "query_new": true,
    "security_level_list": [
      {}
    ],
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": "value",
    "status": [
      {}
    ],
    "tag_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListPipelines --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current_system_time
    integer    **参数解释**：
    当前系统时间。
    **取值范围**：
    不涉及。
  highest_confidentiality
    object    **参数解释**：
    最高密级。
    **约束限制**：
    非涉密场景无该字段。
    **取值范围**：
    不涉及。
  highest_confidentiality.code
    string    **参数解释**：
    密级等级逻辑ID。
    **取值范围**：
    不涉及。
  highest_confidentiality.id
    string    **参数解释**：
    密级ID。
    **取值范围**：
    不涉及。
  highest_confidentiality.reserve_1
    string    **参数解释**：
    预留字段。
    **取值范围**：
    不涉及。
  highest_confidentiality.sequence
    integer    **参数解释**：
    密级等级序号，密级越高数字越大。
    **取值范围**：
    正整数。
  highest_confidentiality.value
    string    **参数解释**：
    密级等级中文名。
    **取值范围**：
    不涉及。
  highest_confidentiality.value_en
    string    **参数解释**：
    密级等级英文名。
    **取值范围**：
    不涉及。
  limit
    integer    **参数解释**：
    查询大小。
    **取值范围**：
    不涉及。
  number_of_hidden_data
    integer    **参数解释**：
    隐藏数据数量。
    **约束限制**：
    非涉密场景无该字段。
    **取值范围**：
    不涉及。
  offset
    integer    **参数解释**：
    起始偏移。
    **取值范围**：
    不涉及。
  pipelines
    array    **参数解释**：
    流水线。
    **取值范围**：
    不涉及。
  pipelines.banned
    boolean    **参数解释**：
    是否禁用流水线。
    **取值范围**：
    - true：流水线已禁用。
    - false：流水线未禁用。
  pipelines.component_id
    string    **参数解释**：
    组件ID。
    **取值范围**：
    不涉及。
  pipelines.convert_sign
    integer    **参数解释**：
    旧版转新版标识。
    **取值范围**：
    不涉及。
  pipelines.create_time
    integer    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  pipelines.description
    string    **参数解释**：
    流水线描述。
    **取值范围**：
    不涉及。
  pipelines.is_collect
    boolean    **参数解释**：
    是否收藏此流水线。
    **取值范围**：
    - true：已收藏流水线。
    - false：未收藏流水线。
  pipelines.is_publish
    boolean    **参数解释**：
    是否为变更流水线。
    **取值范围**：
    - true：是变更流水线。
    - false：不是变更流水线。
  pipelines.latest_run
    object    **参数解释**：
    最近一次运行信息。
    **取值范围**：
    不涉及。
  pipelines.latest_run.artifact_params
    object    **参数解释**：
    制品源参数。
    **取值范围**：
    不涉及。
  pipelines.latest_run.artifact_params.branch_filter
    string    **参数解释**：
    过滤分支。
    **取值范围**：
    不涉及。
  pipelines.latest_run.artifact_params.organization
    string    **参数解释**：
    docker组织。
    **取值范围**：
    不涉及。
  pipelines.latest_run.artifact_params.package_name
    string    **参数解释**：
    包名称。
    **取值范围**：
    不涉及。
  pipelines.latest_run.artifact_params.version
    string    **参数解释**：
    包版本。
    **取值范围**：
    不涉及。
  pipelines.latest_run.build_params
    object    **参数解释**：
    构建参数。
    **取值范围**：
    不涉及。
  pipelines.latest_run.build_params.action
    string    **参数解释**：
    合并请求事件类型。
    **取值范围**：
    - open：打开。
    - reopen：重开。
    - update：更新。
    - merge：合并。
  pipelines.latest_run.build_params.build_type
    string    **参数解释**：
    基于分支还是标签触发。
    **取值范围**：
    - branch：分支触发。
    - tag：标签触发。
  pipelines.latest_run.build_params.codehub_id
    string    **参数解释**：
    Repo代码仓ID。
    **取值范围**：
    不涉及。
  pipelines.latest_run.build_params.commit_id
    string    **参数解释**：
    代码仓提交ID。
    **取值范围**：
    40位字符。
  pipelines.latest_run.build_params.event_type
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
  pipelines.latest_run.build_params.git_url
    string    **参数解释**：
    代码仓https地址。
    **取值范围**：
    不涉及。
  pipelines.latest_run.build_params.merge_id
    string    **参数解释**：
    合并请求ID。
    **取值范围**：
    不涉及。
  pipelines.latest_run.build_params.message
    string    **参数解释**：
    代码仓提交信息。
    **取值范围**：
    不涉及。
  pipelines.latest_run.build_params.source_branch
    string    **参数解释**：
    源分支。
    **取值范围**：
    不涉及。
  pipelines.latest_run.build_params.source_codehub_http_url
    string    **参数解释**：
    源Repo代码仓http地址。
    **取值范围**：
    不涉及。
  pipelines.latest_run.build_params.source_codehub_id
    string    **参数解释**：
    源Repo代码仓ID。
    **取值范围**：
    不涉及。
  pipelines.latest_run.build_params.source_codehub_url
    string    **参数解释**：
    源Repo代码仓地址。
    **取值范围**：
    不涉及。
  pipelines.latest_run.build_params.tag
    string    **参数解释**：
    标签。
    **取值范围**：
    不涉及。
  pipelines.latest_run.build_params.target_branch
    string    **参数解释**：
    目标分支。
    **取值范围**：
    不涉及。
  pipelines.latest_run.detail_url
    string    **参数解释**：
    详情页地址。
    **取值范围**：
    不涉及。
  pipelines.latest_run.end_time
    integer    **参数解释**：
    流水线结束时间。
    **取值范围**：
    不涉及。
  pipelines.latest_run.executor_id
    string    **参数解释**：
    执行人ID。
    **取值范围**：
    不涉及。
  pipelines.latest_run.executor_name
    string    **参数解释**：
    执行人名称。
    **取值范围**：
    不涉及。
  pipelines.latest_run.modify_url
    string    **参数解释**：
    修改页地址。
    **取值范围**：
    不涉及。
  pipelines.latest_run.pipeline_id
    string    **参数解释**：
    流水线ID，可以通过[查询流水线列表](ListPipelines.xml)接口，其中pipelines.pipelineId即为流水线ID。
    **取值范围**：
    不涉及。
  pipelines.latest_run.pipeline_run_id
    string    **参数解释**：
    流水线运行实例ID，[启动流水线](RunPipeline.xml)接口的返回值即为流水线运行实例ID。
    **取值范围**：
    不涉及。
  pipelines.latest_run.run_number
    integer    **参数解释**：
    流水线运行序号。
    **取值范围**：
    大于等于 1。
  pipelines.latest_run.stage_status_list
    array    **参数解释**：
    阶段信息列表。
    **取值范围**：
    不涉及。
  pipelines.latest_run.stage_status_list.end_time
    string    **参数解释**：
    阶段结束时间。
    **取值范围**：
    不涉及。
  pipelines.latest_run.stage_status_list.id
    string    **参数解释**：
    阶段ID。
    **取值范围**：
    不涉及。
  pipelines.latest_run.stage_status_list.name
    string    **参数解释**：
    阶段名称。
    **取值范围**：
    仅支持输入中文、大小写英文字母、数字、'-'、'_'、','、';'、':'、'.'、'/'、'('、')'、'（'、'）'及空格，其中空格不可在名称开头或结尾使用，且长度为[1,128]个字符。
  pipelines.latest_run.stage_status_list.sequence
    integer    **参数解释**：
    阶段序列号，0代表第一个流水线阶段。
    **取值范围**：
    大于等于零。
  pipelines.latest_run.stage_status_list.start_time
    string    **参数解释**：
    阶段开始时间。
    **取值范围**：
    不涉及。
  pipelines.latest_run.stage_status_list.status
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
  pipelines.latest_run.start_time
    integer    **参数解释**：
    流水线开始时间。
    **取值范围**：
    不涉及。
  pipelines.latest_run.status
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
  pipelines.latest_run.trigger_type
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
  pipelines.manifest_version
    string    **参数解释**：
    流水线版本。
    **取值范围**：
    默认3.0。
  pipelines.name
    string    **参数解释**：
    流水线名称。
    **取值范围**：
    仅包含中文、大小写英文字母、数字、'-'和'_'，且长度为[1,128]个字符。
  pipelines.pipeline_id
    string    **参数解释**：
    流水线ID，可以通过[查询流水线列表](ListPipelines.xml)接口，其中pipelines.pipelineId即为流水线ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  pipelines.project_id
    string    **参数解释**：
    项目ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  pipelines.project_name
    string    **参数解释**：
    项目名称。
    **取值范围**：
    不涉及。
  pipelines.security_level
    integer    **参数解释**：
    流水线涉密等级。
    **取值范围**：
    正整数。
    null：未设置密级。
    1：最低密级。
  pipelines.tag_list
    array    **参数解释**：
    流水线标签列表。
    **取值范围**：
    不涉及。
  pipelines.tag_list.color
    string    **参数解释**：
    标签颜色。
    **取值范围**：
    不涉及。
  pipelines.tag_list.create_time
    integer    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  pipelines.tag_list.creator_id
    string    **参数解释**：
    创建人ID。
    **取值范围**：
    不涉及。
  pipelines.tag_list.domain_id
    string    **参数解释**：
    租户ID。
    **取值范围**：
    不涉及。
  pipelines.tag_list.name
    string    **参数解释**：
    标签名称。
    **取值范围**：
    不涉及。
  pipelines.tag_list.project_id
    string    **参数解释**：
    项目ID。
    **取值范围**：
    不涉及。
  pipelines.tag_list.tag_id
    string    **参数解释**：
    标签ID。
    **取值范围**：
    不涉及。
  pipelines.tag_list.update_time
    integer    **参数解释**：
    更新时间。
    **取值范围**：
    不涉及。
  pipelines.tag_list.updater_id
    string    **参数解释**：
    更新人ID。
    **取值范围**：
    不涉及。
  total
    integer    **参数解释**：
    记录总数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current_system_time": 0,
  "highest_confidentiality": {
    "code": "string",
    "id": "string",
    "reserve_1": "string",
    "sequence": 0,
    "value": "string",
    "value_en": "string"
  },
  "limit": 10,
  "number_of_hidden_data": 0,
  "offset": 0,
  "pipelines": [
    {
      "banned": true,
      "component_id": "",
      "convert_sign": 0,
      "create_time": 1674893313000,
      "description": "string",
      "is_collect": true,
      "is_publish": false,
      "latest_run": {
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
            "end_time": "2023-01-29 11:20:23",
            "id": "string",
            "name": "阶段_1",
            "sequence": 0,
            "start_time": "2023-01-29 11:19:59",
            "status": "FAILED"
          }
        ],
        "start_time": 1674962399000,
        "status": "FAILED",
        "trigger_type": "Manual"
      },
      "manifest_version": 3,
      "name": "git-mvn-upload-演示demo勿动",
      "pipeline_id": "6d7fcc4192b14d928dd86dcc0ab5a88f",
      "project_id": "958a367001a24870a1002349e2e35914",
      "project_name": "测试项目",
      "security_level": 0,
      "tag_list": [
        {
          "color": "string",
          "create_time": 0,
          "creator_id": "string",
          "domain_id": "string",
          "name": "string",
          "project_id": "string",
          "tag_id": "string",
          "update_time": 0,
          "updater_id": "string"
        }
      ]
    }
  ],
  "total": 14355
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
