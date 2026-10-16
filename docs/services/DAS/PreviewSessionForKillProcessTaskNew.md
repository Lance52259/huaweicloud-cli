# PreviewSessionForKillProcessTaskNew

预览Kill进程任务的会话

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/auto-flow/preview-session-for-kill-process-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --task_duration
    required    integer    body    任务持续时间
  --task_type
    required    string    body    任务类型
  --time
    required    integer    body    会话执行时间
  --command
    optional    string    body    命令类型
  --db
    optional    string    body    数据库名称
  --host
    optional    string    body    数据库主机
  --info
    optional    string    body    SQL信息
  --user
    optional    string    body    数据库用户
```

## 请求示例

1. 执行 `hcloud DAS PreviewSessionForKillProcessTaskNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS PreviewSessionForKillProcessTaskNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "command": "value",
    "db": "value",
    "host": "value",
    "info": "value",
    "task_duration": 1,
    "task_type": "value",
    "time": 1,
    "user": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS PreviewSessionForKillProcessTaskNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  processes.[N].id
    integer    会话ID
  processes.[N].user
    string    数据库用户
  processes.[N].host
    string    数据库主机
  processes.[N].db
    string    数据库名称
  processes.[N].command
    string    命令类型
  processes.[N].sql_info
    string    SQL信息
  processes.[N].state_duration
    integer    当前状态持续时间
  processes.[N].state
    string    当前状态
  data_sync_time
    integer    数据同步的时间
  total_count
    integer    会话总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_sync_time": 0,
  "processes": [
    {
      "command": "string",
      "db": "string",
      "host": "string",
      "id": 0,
      "sql_info": "string",
      "state": "string",
      "state_duration": 0,
      "user": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
