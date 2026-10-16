# ShowPlaybookMonitors

剧本运行监控（待下线）

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/{{playbook_id}}/monitor`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --playbook_id
    required    string    path    剧本ID
  --workspace_id
    required    string    path    工作空间ID
  --end_time
    required    string    query    结束时间。格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。例如：2021-01-30T23:00:00Z+0800。时区信息为剧本实例产生的时区，无法解析时区的时间，默认时区填东八区。
  --start_time
    required    string    query    开始时间。格式ISO8601：YYYY-MM-DDTHH:mm:ss.ms+timezone。例如：2021-01-30T23:00:00Z+0800。时区信息为剧本实例产生的时区，无法解析时区的时间，默认时区填东八区。
  --version_query_type
    required    string    query    统计剧本版本类型（ALL:全部，VALID:有效的，DELETED:已删除）
```

## 请求示例

1. 执行 `hcloud SecMaster ShowPlaybookMonitors/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ShowPlaybookMonitors/v1 --skeleton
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
hcloud SecMaster ShowPlaybookMonitors/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  data.total_instance_run_num
    integer    运行总次数
  data.schedule_instance_run_num
    integer    定时触发执行次数
  data.event_instance_run_num
    integer    时间触发执行次数
  data.average_run_time
    number    平均运行时间
  data.min_run_time_instance.playbook_instance_id
    string    剧本实例ID
  data.min_run_time_instance.playbook_instance_name
    string    剧本实例名称
  data.min_run_time_instance.playbook_instance_run_time
    number    剧本实例运行时间
  data.max_run_time_instance.playbook_instance_id
    string    剧本实例ID
  data.max_run_time_instance.playbook_instance_name
    string    剧本实例名称
  data.max_run_time_instance.playbook_instance_run_time
    number    剧本实例运行时间
  data.total_instance_num
    integer    剧本实例总数
  data.success_instance_num
    integer    运行成功实例数量
  data.fail_instance_num
    integer    运行失败实例数量
  data.terminate_instance_num
    integer    运行终止实例数量
  data.running_instance_num
    integer    运行中实例数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "average_run_time": 9999999999,
    "event_instance_run_num": 99999999,
    "fail_instance_num": 99999999,
    "max_run_time_instance": {
      "playbook_instance_id": "string",
      "playbook_instance_name": "string",
      "playbook_instance_run_time": 9999999999
    },
    "min_run_time_instance": {
      "playbook_instance_id": "string",
      "playbook_instance_name": "string",
      "playbook_instance_run_time": 9999999999
    },
    "running_instance_num": 99999999,
    "schedule_instance_run_num": 99999999,
    "success_instance_num": 99999999,
    "terminate_instance_num": 99999999,
    "total_instance_num": 99999999,
    "total_instance_run_num": "Unknown Type: in"
  },
  "message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
