# ExportFullSql

Console Full Sql Export

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/fullsql/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_at
    required    integer    body    结束时间（Unix timestamp），单位：毫秒
  --start_at
    required    integer    body    开始时间（Unix timestamp），单位：毫秒
  --affect_max
    optional    integer    body    最大影响行数
  --affect_min
    optional    integer    body    最小影响行数
  --bucket_name
    optional    string    body    OBS桶名
  --client_ip_list.[N]
    optional    array<string>    body    客户端IP
  --cost_max
    optional    number    body    最大执行耗时（毫秒）
  --cost_min
    optional    number    body    最小执行耗时（毫秒）
  --db_list.[N]
    optional    array<string>    body    数据库
  --export_column_list.[N]
    optional    array<string>    body    导出的列名
  --fuzzy
    optional    boolean    body    是否模糊匹配
  --instance_id
    optional    string    body    实例ID
  --keyword
    optional    string    body    关键字
  --node_id
    optional    string    body    节点ID
  --operation_list.[N]
    optional    array<string>    body    操作类型
  --return_max
    optional    integer    body    最大返回行数
  --return_min
    optional    integer    body    最小返回行数
  --scan_max
    optional    integer    body    最大扫描行数
  --scan_min
    optional    integer    body    最小扫描行数
  --session_id_list.[N]
    optional    array<integer>    body    会话ID
  --status_list.[N]
    optional    array<integer>    body    执行状态（0：成功，1：失败）
  --task_id
    optional    integer    body    任务ID
  --task_ids.[N]
    optional    array<integer>    body    SQL洞察任务ID列表
  --thread_id_list.[N]
    optional    array<integer>    body    线程ID
  --time_zone
    optional    string    body    时区
  --trx_id_list.[N]
    optional    array<integer>    body    事务ID
  --user_list.[N]
    optional    array<string>    body    用户名
```

## 请求示例

1. 执行 `hcloud DAS ExportFullSql --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportFullSql --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "affect_max": 1,
    "affect_min": 1,
    "bucket_name": "value",
    "client_ip_list": [
      {}
    ],
    "cost_max": 1,
    "cost_min": 1,
    "db_list": [
      {}
    ],
    "end_at": 1,
    "export_column_list": [
      {}
    ],
    "fuzzy": true,
    "instance_id": "value",
    "keyword": "value",
    "node_id": "value",
    "operation_list": [
      {}
    ],
    "return_max": 1,
    "return_min": 1,
    "scan_max": 1,
    "scan_min": 1,
    "session_id_list": [
      {}
    ],
    "start_at": 1,
    "status_list": [
      {}
    ],
    "task_id": 1,
    "task_ids": [
      {}
    ],
    "thread_id_list": [
      {}
    ],
    "time_zone": "value",
    "trx_id_list": [
      {}
    ],
    "user_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ExportFullSql --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    integer    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
