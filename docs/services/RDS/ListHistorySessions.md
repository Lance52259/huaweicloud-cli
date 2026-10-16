# ListHistorySessions

查询历史会话

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/history-session`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID。
  --end_time
    required    integer    query    参数解释：
    结束时间。
    格式为UTC时间戳。
    取值范围：
    不涉及。
    默认取值：
    不涉及。
  --start_time
    required    integer    query    参数解释：
    开始时间。
    格式为UTC时间戳。
    取值范围：
    不涉及。
    默认取值：
    不涉及。
  --database_name
    optional    string    query    数据库名
  --limit
    optional    integer    query    参数解释：
    查询记录数。
    约束限制：
    不涉及。
    取值范围：
    [1, 1000]
    默认取值：
    100
  --offset
    optional    integer    query    参数解释：
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，值为0表示从第一条数据开始查询）。
    约束限制：
    必须为数字，不能为负数。
    取值范围：
    大于等于0的整数。
    默认取值：
    0
  --pid
    optional    string    query    进程ID
  --user_name
    optional    string    query    用户名
```

## 请求示例

1. 执行 `hcloud RDS ListHistorySessions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListHistorySessions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "pid": "value",
    "start_time": 1,
    "user_name": "value"
  }
}
```

```bash
hcloud RDS ListHistorySessions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sessions": [
    {
      "app_name": "",
      "backend_user_oid": 16392,
      "blocked_process_id": "",
      "client_port": -1,
      "cpu_usage": 0,
      "database_name": "postgres",
      "database_oid": 5,
      "disk_read_rate": 0,
      "disk_write_rate": 0,
      "io_wait_status": 0,
      "memory_usage": 0.5593106,
      "process_status": "sleeping",
      "process_type": "client backend",
      "query_id": "134890507541751252",
      "query_start_time": "2025-12-02 18:03:24",
      "sample_time": "2025-12-02 18:03:27",
      "session_id": 16152,
      "session_start_time": "2025-12-01 15:57:34",
      "session_status": "idle",
      "sql_statement": "select failed_count from pg_stat_archiver;",
      "state_change_time": "2025-12-02 18:03:24",
      "user_name": "rdsMetric",
      "wait_event_name": "ClientRead",
      "wait_event_type": "Client"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
