# ShowPipelineRunDetail

获取流水线状态/获取流水线执行详情

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipeline_id
    required    string    path    流水线ID
  --pipeline_run_id
    optional    string    query    流水线运行实例ID
  --pipeline_run_number
    optional    string    query    流水线运行编号
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowPipelineRunDetail --cli-profile=profileName --project_id=value --pipeline_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  artifacts
    array    **参数解释**：
    流水线运行产物。
    **取值范围**：
    不涉及。
  artifacts.downloadUrl
    string    **参数解释**：
    产物下载地址。
    **取值范围**：
    不涉及。
  artifacts.name
    string    **参数解释**：
    产物名。
    **取值范围**：
    不涉及。
  artifacts.packageType
    string    **参数解释**：
    产物类型。
    **取值范围**：
    不涉及。
  artifacts.version
    string    **参数解释**：
    产物版本号。
    **取值范围**：
    不涉及。
  component_id
    string    **参数解释**：
    微服务ID。可以通过[查询微服务列表](ListMicroservice.xml)接口获取，其中data.id即为微服务ID。
    **取值范围**：
    不涉及。
  current_system_time
    integer    **参数解释**：
    当前系统时间。
    **取值范围**：
    不涉及。
  description
    string    **参数解释**：
    流水线运行描述。
    **取值范围**：
    最长1024字符。
  detail_url
    string    **参数解释**：
    详情页地址。
    **取值范围**：
    不涉及。
  domain_id
    string    **参数解释**：
    租户ID，用户账号的domainId。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  end_time
    integer    **参数解释**：
    流水线结束时间。
    **取值范围**：
    不涉及。
  executor_id
    string    **参数解释**：
    运行人ID，用户的userId。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  executor_name
    string    **参数解释**：
    运行人名称。
    **取值范围**：
    不涉及。
  group_id
    string    **参数解释**：
    分组ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  group_name
    string    **参数解释**：
    分组名称。
    **取值范围**：
    不涉及。
  id
    string    **参数解释**：
    流水线运行实例ID，[启动流水线](RunPipeline.xml)接口的返回值即为流水线运行实例ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  is_publish
    boolean    **参数解释**：
    是否为变更流水线。
    **取值范围**：
    - true：是变更流水线。
    - false：不是变更流水线。
  language
    string    **参数解释**：
    语言，暂时仅包含中英文。
    **取值范围**：
    zh-cn, en-us。
  manifest_version
    string    **参数解释**：
    流水线版本。
    **取值范围**：
    默认3.0。
  name
    string    **参数解释**：
    流水线名称。
    **取值范围**：
    仅包含中文、大小写英文字母、数字、'-'和'_'，且长度为[1,128]个字符。
  pause_time
    integer    **参数解释**：
    流水线中断时间，单位毫秒。
    **取值范围**：
    大于等于 0。
  pipeline_id
    string    **参数解释**：
    流水线ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  project_id
    string    **参数解释**：
    项目ID。
    **取值范围**：
    32位字符，仅由数字和字母组成。
  region
    string    **参数解释**：
    局点。
    **取值范围**：
    不涉及。
  run_number
    integer    **参数解释**：
    流水线运行序号。
    **取值范围**：
    大于等于 1。
  sources
    array    **参数解释**：
    流水线执行源信息。
    **取值范围**：
    不涉及。
  sources.params
    object    **参数解释**：
    代码源相关参数。
    **取值范围**：
    不涉及。
  sources.params.alias
    string    **参数解释**：
    代码仓别名。
    **取值范围**：
    不涉及。
  sources.params.build_params
    object    **参数解释**：
    构建相关参数。
    **取值范围**：
    不涉及。
  sources.params.build_params.action
    string    **参数解释**：
    合并请求事件类型
    **取值范围**：
    - open：打开。
    - reopen：重开。
    - update：更新。
    - merge：合并。
  sources.params.build_params.build_type
    string    **参数解释**：
    基于分支还是tag运行。
    **取值范围**：
    - branch：分支触发。
    - tag：标签触发。
  sources.params.build_params.codehub_id
    string    **参数解释**：
    Repo代码仓ID。
    **取值范围**：
    不涉及。
  sources.params.build_params.commit_id
    string    **参数解释**：
    代码仓提交ID。
    **取值范围**：
    不涉及。
  sources.params.build_params.event_type
    string    **参数解释**：
    CodeArts项目ID。
    **取值范围**：
    - Manual：手动触发。
    - Scheduler：定时任务。
    - MR：MR触发。
    - Push：Push事件触发。
    - CreateTag：Tag事件触发。
    - Issue：Issue触发。
    - Note：评论触发。
  sources.params.build_params.merge_id
    string    **参数解释**：
    合并请求ID。
    **取值范围**：
    不涉及。
  sources.params.build_params.message
    string    **参数解释**：
    代码仓提交信息。
    **取值范围**：
    不涉及。
  sources.params.build_params.source_branch
    string    **参数解释**：
    源分支。
    **取值范围**：
    不涉及。
  sources.params.build_params.source_codehub_http_url
    string    **参数解释**：
    源Repo代码仓http地址。
    **取值范围**：
    不涉及。
  sources.params.build_params.source_codehub_id
    string    **参数解释**：
    源Repo代码仓ID。
    **取值范围**：
    不涉及。
  sources.params.build_params.source_codehub_url
    string    **参数解释**：
    源Repo代码仓地址。
    **取值范围**：
    不涉及。
  sources.params.build_params.tag
    string    **参数解释**：
    标签。
    **取值范围**：
    不涉及。
  sources.params.build_params.target_branch
    string    **参数解释**：
    目标分支。
    **取值范围**：
    不涉及。
  sources.params.build_params.virtual_merge_branch
    string    **参数解释**：
    预合并分支。
    **取值范围**：
    不涉及。
  sources.params.build_params.virtual_merge_commit_id
    string    **参数解释**：
    预合并提交ID。
    **取值范围**：
    不涉及。
  sources.params.codehub_id
    string    **参数解释**：
    Repo代码仓ID。
    **取值范围**：
    不涉及。
  sources.params.default_branch
    string    **参数解释**：
    默认分支。
    **取值范围**：
    不涉及。
  sources.params.endpoint_id
    string    **参数解释**：
    扩展点ID。
    **取值范围**：
    不涉及。
  sources.params.git_type
    string    **参数解释**：
    代码仓类型。
    **取值范围**：
    - codehub。
    - gitee。
    - github。
    - gitcode。
    - gitlab。
  sources.params.git_url
    string    **参数解释**：
    代码仓https地址。
    **取值范围**：
    不涉及。
  sources.params.repo_name
    string    **参数解释**：
    代码仓名。
    **取值范围**：
    不涉及。
  sources.params.ssh_git_url
    string    **参数解释**：
    代码仓ssh地址。
    **取值范围**：
    不涉及。
  sources.params.web_url
    string    **参数解释**：
    代码仓页面地址。
    **取值范围**：
    不涉及。
  sources.type
    string    **参数解释**：
    源类型。
    **取值范围**：
    目前支持code - 代码源类型。
  stages
    array    **参数解释**：
    阶段运行信息列表，包含各个阶段的详细运行信息。
    **约束限制**：
    不涉及。
  stages.category
    string    **参数解释**：
    阶段类型。
    **取值范围**：
    不涉及。
  stages.condition
    string    **参数解释**：
    运行条件。
    **取值范围**：
    不涉及。
  stages.depends_on
    array    **参数解释**：
    依赖阶段的identifier信息。
    **取值范围**：
    不涉及。
  stages.end_time
    integer    **参数解释**：
    阶段结束时间。
    **取值范围**：
    不涉及。
  stages.id
    string    **参数解释**：
    阶段ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  stages.identifier
    string    **参数解释**：
    阶段唯一标识。
    **取值范围**：
    不涉及。
  stages.is_select
    boolean    **参数解释**：
    是否选中。
    **取值范围**：
    - true：选中。
    - false：未选中。
  stages.jobs
    array    **参数解释**：
    任务列表。
    **取值范围**：
    不涉及。
  stages.jobs.async
    string    **参数解释**：
    是否异步。
    **取值范围**：
    - true：异步。
    - false：非异步。
  stages.jobs.category
    string    **参数解释**：
    任务类型。
    **取值范围**：
    不涉及。
  stages.jobs.condition
    string    **参数解释**：
    运行条件。
    **取值范围**：
    不涉及。
  stages.jobs.depends_on
    array    **参数解释**：
    依赖。
    **取值范围**：
    不涉及。
  stages.jobs.end_time
    integer    **参数解释**：
    任务结束时间。
    **取值范围**：
    不涉及。
  stages.jobs.exec_id
    string    **参数解释**：
    任务执行ID。
    **取值范围**：
    不涉及。
  stages.jobs.id
    string    **参数解释**：
    任务ID。
    **取值范围**：
    不涉及。
  stages.jobs.identifier
    string    **参数解释**：
    任务唯一标识。
    **取值范围**：
    不涉及。
  stages.jobs.is_select
    boolean    **参数解释**：
    是否选中。
    **取值范围**：
    - true：选中。
    - false：未选中。
  stages.jobs.last_dispatch_id
    string    **参数解释**：
    任务上次下发ID。
    **取值范围**：
    不涉及。
  stages.jobs.message
    string    **参数解释**：
    错误信息。
    **取值范围**：
    不涉及。
  stages.jobs.name
    string    **参数解释**：
    任务名称。
    **取值范围**：
    不涉及。
  stages.jobs.resource
    string    **参数解释**：
    执行资源。
    **取值范围**：
    不涉及。
  stages.jobs.sequence
    integer    **参数解释**：
    序列号。
    **取值范围**：
    不涉及。
  stages.jobs.start_time
    integer    **参数解释**：
    任务开始时间。
    **取值范围**：
    不涉及。
  stages.jobs.status
    string    **参数解释**：
    状态。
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
  stages.jobs.steps
    array    **参数解释**：
    步骤。
    **取值范围**：
    不涉及。
  stages.jobs.steps.business_type
    string    **参数解释**：
    插件业务类型。
    **取值范围**：
    - Normal：通用。
    - Build：构建。
    - Test：测试。
    - Check：代码检查。
    - Deploy：部署。
  stages.jobs.steps.daily_build_number
    string    **参数解释**：
    构建编号。
    **取值范围**：
    不涉及。
  stages.jobs.steps.end_time
    integer    **参数解释**：
    步骤结束时间。
    **取值范围**：
    不涉及。
  stages.jobs.steps.endpoint_ids
    array    **参数解释**：
    扩展点ID列表。
    **取值范围**：
    不涉及。
  stages.jobs.steps.id
    string    **参数解释**：
    步骤ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  stages.jobs.steps.identifier
    string    **参数解释**：
    唯一标识符。
    **取值范围**：
    不涉及。
  stages.jobs.steps.inputs
    array    **参数解释**：
    输入参数。
    **取值范围**：
    不涉及。
  stages.jobs.steps.inputs.key
    string    **参数解释**：
    输入参数名。
    **取值范围**：
    不涉及。
  stages.jobs.steps.inputs.value
    object    **参数解释**：
    输入参数值。
    **取值范围**：
    不涉及。
  stages.jobs.steps.last_dispatch_id
    string    **参数解释**：
    上次下发任务ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  stages.jobs.steps.message
    string    **参数解释**：
    错误消息。
    **取值范围**：
    不涉及。
  stages.jobs.steps.multi_step_editable
    integer    **参数解释**：
    是否可编辑。
    **取值范围**：
    - true：可编辑。
    - false：不可编辑。
  stages.jobs.steps.name
    string    **参数解释**：
    步骤名称。
    **取值范围**：
    不涉及。
  stages.jobs.steps.official_task_version
    string    **参数解释**：
    官方插件版本号。
    **取值范围**：
    不涉及。
  stages.jobs.steps.sequence
    integer    **参数解释**：
    序列号。
    **取值范围**：
    不涉及。
  stages.jobs.steps.start_time
    integer    **参数解释**：
    步骤开始时间。
    **取值范围**：
    不涉及。
  stages.jobs.steps.status
    string    **参数解释**：
    状态。
    **取值范围**：
    - RUNNING：运行中。
    - CANCELED：取消。
    - COMPLETED：已完成。
    - FAILED：失败。
  stages.jobs.steps.task
    string    **参数解释**：
    步骤插件名。
    **取值范围**：
    不涉及。
  stages.jobs.timeout
    string    **参数解释**：
    任务超时设置。
    **取值范围**：
    不涉及。
  stages.name
    string    **参数解释**：
    阶段名称。
    **取值范围**：
    仅支持输入中文、大小写英文字母、数字、'-'、'_'、','、';'、':'、'.'、'/'、'('、')'、'（'、'）'及空格，其中空格不可在名称开头或结尾使用，且长度为[1,128]个字符。
  stages.parallel
    string    **参数解释**：
    是否并行。
    **取值范围**：
    不涉及。
  stages.pause_time
    integer    **参数解释**：
    阶段中断时间，单位毫秒。
    **取值范围**：
    大于等于 0。
  stages.post
    array    **参数解释**：
    阶段准出。
    **取值范围**：
    不涉及。
  stages.post.business_type
    string    **参数解释**：
    插件业务类型。
    **取值范围**：
    - Normal：通用。
    - Build：构建。
    - Test：测试。
    - Check：代码检查。
    - Deploy：部署。
  stages.post.daily_build_number
    string    **参数解释**：
    构建编号。
    **取值范围**：
    不涉及。
  stages.post.end_time
    integer    **参数解释**：
    步骤结束时间。
    **取值范围**：
    不涉及。
  stages.post.endpoint_ids
    array    **参数解释**：
    扩展点ID列表。
    **取值范围**：
    不涉及。
  stages.post.id
    string    **参数解释**：
    步骤ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  stages.post.identifier
    string    **参数解释**：
    唯一标识符。
    **取值范围**：
    不涉及。
  stages.post.inputs
    array    **参数解释**：
    输入参数。
    **取值范围**：
    不涉及。
  stages.post.inputs.key
    string    **参数解释**：
    输入参数名。
    **取值范围**：
    不涉及。
  stages.post.inputs.value
    object    **参数解释**：
    输入参数值。
    **取值范围**：
    不涉及。
  stages.post.last_dispatch_id
    string    **参数解释**：
    上次下发任务ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  stages.post.message
    string    **参数解释**：
    错误消息。
    **取值范围**：
    不涉及。
  stages.post.multi_step_editable
    integer    **参数解释**：
    是否可编辑。
    **取值范围**：
    - true：可编辑。
    - false：不可编辑。
  stages.post.name
    string    **参数解释**：
    步骤名称。
    **取值范围**：
    不涉及。
  stages.post.official_task_version
    string    **参数解释**：
    官方插件版本号。
    **取值范围**：
    不涉及。
  stages.post.sequence
    integer    **参数解释**：
    序列号。
    **取值范围**：
    不涉及。
  stages.post.start_time
    integer    **参数解释**：
    步骤开始时间。
    **取值范围**：
    不涉及。
  stages.post.status
    string    **参数解释**：
    状态。
    **取值范围**：
    - RUNNING：运行中。
    - CANCELED：取消。
    - COMPLETED：已完成。
    - FAILED：失败。
  stages.post.task
    string    **参数解释**：
    步骤插件名。
    **取值范围**：
    不涉及。
  stages.pre
    array    **参数解释**：
    阶段准入。
    **取值范围**：
    不涉及。
  stages.pre.business_type
    string    **参数解释**：
    插件业务类型。
    **取值范围**：
    - Normal：通用。
    - Build：构建。
    - Test：测试。
    - Check：代码检查。
    - Deploy：部署。
  stages.pre.daily_build_number
    string    **参数解释**：
    构建编号。
    **取值范围**：
    不涉及。
  stages.pre.end_time
    integer    **参数解释**：
    步骤结束时间。
    **取值范围**：
    不涉及。
  stages.pre.endpoint_ids
    array    **参数解释**：
    扩展点ID列表。
    **取值范围**：
    不涉及。
  stages.pre.id
    string    **参数解释**：
    步骤ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  stages.pre.identifier
    string    **参数解释**：
    唯一标识符。
    **取值范围**：
    不涉及。
  stages.pre.inputs
    array    **参数解释**：
    输入参数。
    **取值范围**：
    不涉及。
  stages.pre.inputs.key
    string    **参数解释**：
    输入参数名。
    **取值范围**：
    不涉及。
  stages.pre.inputs.value
    object    **参数解释**：
    输入参数值。
    **取值范围**：
    不涉及。
  stages.pre.last_dispatch_id
    string    **参数解释**：
    上次下发任务ID。
    **取值范围**：
    32位字符，由数字和字母组成。
  stages.pre.message
    string    **参数解释**：
    错误消息。
    **取值范围**：
    不涉及。
  stages.pre.multi_step_editable
    integer    **参数解释**：
    是否可编辑。
    **取值范围**：
    - true：可编辑。
    - false：不可编辑。
  stages.pre.name
    string    **参数解释**：
    步骤名称。
    **取值范围**：
    不涉及。
  stages.pre.official_task_version
    string    **参数解释**：
    官方插件版本号。
    **取值范围**：
    不涉及。
  stages.pre.sequence
    integer    **参数解释**：
    序列号。
    **取值范围**：
    不涉及。
  stages.pre.start_time
    integer    **参数解释**：
    步骤开始时间。
    **取值范围**：
    不涉及。
  stages.pre.status
    string    **参数解释**：
    状态。
    **取值范围**：
    - RUNNING：运行中。
    - CANCELED：取消。
    - COMPLETED：已完成。
    - FAILED：失败。
  stages.pre.task
    string    **参数解释**：
    步骤插件名。
    **取值范围**：
    不涉及。
  stages.run_always
    boolean    **参数解释**：
    是否总是运行。
    **取值范围**：
    - true：总是运行。
    - false：非总是运行。
  stages.sequence
    integer    **参数解释**：
    序列号。
    **取值范围**：
    大于等于0。
  stages.start_time
    integer    **参数解释**：
    阶段开始时间。
    **取值范围**：
    不涉及。
  stages.status
    string    **参数解释**：
    状态。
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
  subject_id
    string    **参数解释**：
    流水线运行实例ID，[启动流水线](RunPipeline.xml)接口的返回值即为流水线运行实例ID。
    **取值范围**：
    不涉及。
  trigger_type
    string    **参数解释**：
    流水线触发类型。
    - Manual：手动触发。
    - Scheduler：定时任务。
    - MR：MR触发。
    - Push：Push事件触发。
    - CreateTag：Tag事件触发。
    - Issue：Issue触发。
    - Note：评论触发。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "artifacts": [
    {
      "downloadUrl": "string",
      "name": "string",
      "packageType": "string",
      "version": "string"
    }
  ],
  "component_id": "",
  "current_system_time": 0,
  "description": "",
  "detail_url": "string",
  "domain_id": "ce8df55870164338a72d7e828a966a2a",
  "end_time": 1674907589000,
  "executor_id": "847a5317086c41798469d0868535943a",
  "executor_name": "beta环境账号",
  "group_id": "string",
  "group_name": "string",
  "id": "7ba7be7de80c4b819f4c9e3c8ea79c7b",
  "is_publish": false,
  "language": "zh-cn",
  "manifest_version": 3,
  "name": "测试父流水线",
  "pause_time": 1000,
  "pipeline_id": "7bcedd0f556a4baead77105f8b238dde",
  "project_id": "6428c2e2b4b64affa14ec80896695c49",
  "region": "{region}",
  "run_number": 1,
  "sources": [
    {
      "params": {
        "alias": "",
        "build_params": {
          "action": null,
          "build_type": "branch",
          "codehub_id": 2111669099,
          "commit_id": "04a87f451e7b5ca46593c9997d3fa8b7720007cc",
          "event_type": "Manual",
          "merge_id": null,
          "message": "更新 readme2.md",
          "source_branch": null,
          "source_codehub_http_url": "string",
          "source_codehub_id": "string",
          "source_codehub_url": "string",
          "tag": null,
          "target_branch": "master",
          "virtual_merge_branch": "string",
          "virtual_merge_commit_id": "string"
        },
        "codehub_id": 2111669099,
        "default_branch": "master",
        "endpoint_id": "da10df00fb364236bc59549020a9076e",
        "git_type": "codehub",
        "git_url": "https://example.com/0915-demo-build-lint00001/build-codecheck-example.git",
        "repo_name": "build-codecheck-example",
        "ssh_git_url": "git@example.com:0915-demo-build-lint00001/build-codecheck-example.git",
        "web_url": ""
      },
      "type": "code"
    }
  ],
  "stages": [
    {
      "category": null,
      "condition": null,
      "depends_on": [
        "string"
      ],
      "end_time": 1674998165000,
      "id": "ade35e3345ed46579aa7e637547c74ea",
      "identifier": 0,
      "is_select": true,
      "jobs": [
        {
          "async": null,
          "category": null,
          "condition": null,
          "depends_on": [
            "string"
          ],
          "end_time": 1674998165000,
          "exec_id": "string",
          "id": "9844c5c7cca449498b208d3adeb0e315",
          "identifier": "16748933105556458214f-3795-44d3-86bb-691d1b5d4a1f",
          "is_select": true,
          "last_dispatch_id": "b79ce1bacbe64a42a020270671d9b473",
          "message": null,
          "name": "clone-build-upload",
          "resource": null,
          "sequence": 0,
          "start_time": 1674998128000,
          "status": "COMPLETED",
          "steps": [
            {
              "business_type": "Normal",
              "daily_build_number": 20260318.6,
              "end_time": 1674907513000,
              "endpoint_ids": null,
              "id": "ed3063666ad0487aaec3aa6267186471",
              "identifier": null,
              "inputs": [
                {
                  "key": "approvers",
                  "value": "847a5317086c41798469d0868535943a"
                }
              ],
              "last_dispatch_id": "dc2068e5e230408fbb3eb9e04ae7dc8e",
              "message": null,
              "multi_step_editable": 0,
              "name": "人工审核",
              "official_task_version": null,
              "sequence": 0,
              "start_time": 1674907506000,
              "status": "COMPLETED",
              "task": "official_devcloud_checkpoint"
            }
          ],
          "timeout": ""
        }
      ],
      "name": "阶段_1",
      "parallel": null,
      "pause_time": 1000,
      "post": [
        {
          "business_type": "Normal",
          "daily_build_number": 20260318.6,
          "end_time": 1674907513000,
          "endpoint_ids": null,
          "id": "ed3063666ad0487aaec3aa6267186471",
          "identifier": null,
          "inputs": [
            {
              "key": "approvers",
              "value": "847a5317086c41798469d0868535943a"
            }
          ],
          "last_dispatch_id": "dc2068e5e230408fbb3eb9e04ae7dc8e",
          "message": null,
          "multi_step_editable": 0,
          "name": "人工审核",
          "official_task_version": null,
          "sequence": 0,
          "start_time": 1674907506000,
          "status": "COMPLETED",
          "task": "official_devcloud_checkpoint"
        }
      ],
      "pre": [
        {
          "business_type": "Normal",
          "daily_build_number": 20260318.6,
          "end_time": 1674907513000,
          "endpoint_ids": null,
          "id": "ed3063666ad0487aaec3aa6267186471",
          "identifier": null,
          "inputs": [
            {
              "key": "approvers",
              "value": "847a5317086c41798469d0868535943a"
            }
          ],
          "last_dispatch_id": "dc2068e5e230408fbb3eb9e04ae7dc8e",
          "message": null,
          "multi_step_editable": 0,
          "name": "人工审核",
          "official_task_version": null,
          "sequence": 0,
          "start_time": 1674907506000,
          "status": "COMPLETED",
          "task": "official_devcloud_checkpoint"
        }
      ],
      "run_always": false,
      "sequence": 0,
      "start_time": 1674998127000,
      "status": "COMPLETED"
    }
  ],
  "start_time": 1674907575000,
  "status": "COMPLETED",
  "subject_id": "7ba7be7de80c4b819f4c9e3c8ea79c7b",
  "trigger_type": "Manual"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
