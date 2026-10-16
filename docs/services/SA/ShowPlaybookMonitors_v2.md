# ShowPlaybookMonitors

剧本运行监控

- 云服务：SA（SA）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/{{playbook_id}}/monitor`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --playbook_id
    required    string    path    ID of playbook
  --workspace_id
    required    string    path    ID of workspace
  --end_time
    required    string    query    结束时间
  --start_time
    required    string    query    开始时间
  --version_query_type
    required    string    query    统计剧本版本类型（ALL:全部，VALID:有效的，DELETED:已删除）
```

## 请求示例

1. 执行 `hcloud SA ShowPlaybookMonitors/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SA ShowPlaybookMonitors/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "playbook_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "end_time": "value",
    "start_time": "value",
    "version_query_type": "value"
  }
}
```

```bash
hcloud SA ShowPlaybookMonitors/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    Error code
  data
    string    -
  data.average_run_time
    float    平均运行时间
  data.event_instance_run_num
    integer    时间触发执行次数
  data.fail_instance_num
    integer    运行失败实例数量
  data.max_run_time_instance
    string    最长运行时间流程实例
  data.max_run_time_instance.playbook_instance_id
    string    剧本实例ID
  data.max_run_time_instance.playbook_instance_name
    string    剧本实例名称
  data.max_run_time_instance.playbook_instance_run_time
    float    剧本实例运行时间
  data.min_run_time_instance
    string    最短运行时间流程实例
  data.min_run_time_instance.playbook_instance_id
    string    剧本实例ID
  data.min_run_time_instance.playbook_instance_name
    string    剧本实例名称
  data.min_run_time_instance.playbook_instance_run_time
    float    剧本实例运行时间
  data.running_instance_num
    integer    运行中实例数量
  data.schedule_instance_run_num
    integer    定时触发执行次数
  data.success_instance_num
    integer    运行成功实例数量
  data.terminate_instance_num
    integer    运行终止实例数量
  data.total_instance_num
    integer    剧本实例总数
  data.total_instance_run_num
    integer    运行总次数
  message
    string    Error message
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SOAR.0000",
  "data": {
    "average_run_time": 0,
    "event_instance_run_num": 0,
    "fail_instance_num": 0,
    "max_run_time_instance": {
      "playbook_instance_id": "string",
      "playbook_instance_name": "string",
      "playbook_instance_run_time": 0
    },
    "min_run_time_instance": {
      "playbook_instance_id": "string",
      "playbook_instance_name": "string",
      "playbook_instance_run_time": 0
    },
    "running_instance_num": 0,
    "schedule_instance_run_num": 0,
    "success_instance_num": 0,
    "terminate_instance_num": 0,
    "total_instance_num": 0,
    "total_instance_run_num": 0
  },
  "message": "Error message"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "CSB.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
