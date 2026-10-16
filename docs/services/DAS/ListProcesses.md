# ListProcesses

支持根据数据库、用户查询实例会话列表。
目前仅支持MySQL实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/processes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID
  --db_user_id
    required    string    query    数据库用户ID。用户使用数据库账号与数据库建立的连接ID（数据库用户ID由注册数据库用户接口创建）。
  --database
    optional    string    query    数据库
  --limit
    optional    integer    query    每页记录数，默认为20，最大取值100。
  --node_id
    optional    string    query    节点ID
  --offset
    optional    integer    query    偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --user
    optional    string    query    用户
```

## 请求示例

1. 执行 `hcloud DAS ListProcesses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListProcesses --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database": "value",
    "db_user_id": "value",
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "user": "value"
  }
}
```

```bash
hcloud DAS ListProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  processes.[N].id
    string    会话ID
  processes.[N].user
    string    用户
  processes.[N].host
    string    主机
  processes.[N].database
    string    数据库
  processes.[N].command
    string    命令
  processes.[N].time
    string    会话持续时间
  processes.[N].state
    string    状态
  processes.[N].sql
    string    SQL语句
  processes.[N].trx_executed_time
    string    事务持续时间
  count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "processes": [
    {
      "command": "Daemon",
      "database": "--",
      "host": "localhost",
      "id": "1",
      "sql": "",
      "state": "Waiting on empty queue",
      "time": "4260107",
      "trx_executed_time": "0",
      "user": "event_scheduler"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
