# ListUserJob

获取用户所属空间的作业列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_names
    optional    array<string>    query    空间名称列表，多个值之间使用逗号分隔。
  --end_create_time
    optional    integer    query    结束创建时间。
  --end_finish_time
    optional    integer    query    结束完成时间。
  --is_creator
    optional    boolean    query    是否仅展示本人创建资源。
  --job_name
    optional    string    query    作业名称，取值范围：长度为[1,63]，以小写字母开头，允许出现中划线（-）、小写字母和数字，且必须以小写字母或数字结尾。
  --labels
    optional    array<string>    query    标签列表。
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]。
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]。
  --sort_dir
    optional    string    query    排序规则，目前默认时间降序。
  --sort_key
    optional    string    query    排序规则，默认根据创建时间降序，支持create_time|finish_time。
  --start_create_time
    optional    integer    query    开始创建时间。
  --start_finish_time
    optional    integer    query    开始完成时间。
  --status_list
    optional    array<string>    query    作业运行状态列表，支持Succeeded|Running|Pending|Failed|Cancelling|Cancelled|Unknown。
  --types
    optional    array<string>    query    作业类型列表，支持workflow|app。
```

## 请求示例

1. 执行 `hcloud eiHealth ListUserJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListUserJob/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "eihealth_project_names": [
      "value1"
    ],
    "end_create_time": 1,
    "end_finish_time": 1,
    "is_creator": true,
    "job_name": "value",
    "labels": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "start_create_time": 1,
    "start_finish_time": 1,
    "status_list": [
      "value1"
    ],
    "types": [
      "value1"
    ]
  }
}
```

```bash
hcloud eiHealth ListUserJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].id
    string    作业id
  jobs.[N].name
    string    作业的名称，取值范围：[1,63]，允许大小写字母、数字、以及特殊字符中划线(-)
  jobs.[N].eihealth_project_id
    string    **参数解释**：
    作业所属空间ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  jobs.[N].eihealth_project_name
    string    **参数解释**：
    作业所属空间名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  jobs.[N].description
    string    作业的描述,取值范围：输入字符最大长度为255
  jobs.[N].labels.[N]
    array<string>    作业标签
  jobs.[N].priority
    integer    作业优先级，[0,9]，0表示最低，默认0
  jobs.[N].timeout
    integer    作业执行超时时长，取值范围: [1, 144000]，单位：分钟，默认数值1440
  jobs.[N].output_dir
    string    job结果存储目录，不指定则在workflow的工作目录下生产job同名子目录，指定则已指定路径为准
  jobs.[N].status
    string    作业状态
  jobs.[N].create_time
    string    作业创建时间
  jobs.[N].start_time
    string    **参数解释**：
    作业开始时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  jobs.[N].finish_time
    string    作业结束时间
  jobs.[N].failed_message
    string    失败提示，当作业执行失败时会返回
  jobs.[N].failed_reason
    string    失败原因，当作业执行失败时会返回
  jobs.[N].user_name
    string    创建任务的用户名称
  jobs.[N].tool_info.tool_id
    string    作业依赖的组件id
  jobs.[N].tool_info.tool_name
    string    作业依赖的组件名称
  jobs.[N].tool_info.tool_version
    string    作业依赖的组件版本
  jobs.[N].tool_info.tool_type
    string    作业依赖的组件类型，取值范围app|workflow
  jobs.[N].io_acc_id
    string    作业使用的IO加速实例id，不填表示不使用；
  jobs.[N].io_acc_expected_usage
    integer    作业使用的SFS-Turbo实例预期占用存储量，单位G，用于投递作业时评估当前加速实例余量是否充足
  jobs.[N].still_running_tasks.[N]
    array<string>    仍在运行中的子任务
  count
    integer    作业总数。
  running_count
    integer    运行中作业总数。
  waiting_count
    integer    等待中作业总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "jobs": [
    {
      "create_time": "2021-01-30T02:34:36Z",
      "description": "description",
      "eihealth_project_id": "project-id",
      "eihealth_project_name": "demo-project",
      "finish_time": "2021-01-30T02:53:26Z",
      "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "name": "demo-job",
      "output_dir": "/job",
      "priority": 0,
      "status": "SUCCEEDED",
      "still_running_tasks": [
        "task1",
        "task2"
      ],
      "timeout": 1440,
      "tool_info": {
        "tool_id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
        "tool_name": "demo-workflow",
        "tool_type": "workflow",
        "tool_version": "1.0.0"
      },
      "user_name": "gwj-test-01"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
