# ListMigrationTaskLogs

查询迁移日志列表

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/migration-task/{{task_id}}/logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
  --limit
    optional    integer    query    每页显示的条目数量。
  --log_level
    optional    string    query    日志级别
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0。
```

## 请求示例

1. 执行 `hcloud DCS ListMigrationTaskLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListMigrationTaskLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "limit": 1,
    "log_level": "value",
    "offset": 1
  }
}
```

```bash
hcloud DCS ListMigrationTaskLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  log_num
    integer    日志条数
  migration_logs.[N].created_at
    string    迁移日志生成时间，形如：2023-05-15T09:11:25.449Z
  migration_logs.[N].log_level
    string    日志级别
  migration_logs.[N].message
    string    日志信息
  migration_logs.[N].log_code
    string    日志的编码
  migration_logs.[N].keyword.[N]
    array<string>    日志中的关键字
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "log_num": 2,
  "migration_logs": [
    {
      "created_at": "2023-05-15T09:14:40.000Z",
      "keyword": [
        "8abfa7aa87ef158901881ead51a47dcd"
      ],
      "log_code": "migration.0012",
      "log_level": "INFO",
      "message": "job success, all files import complete.Job id: 8abfa7aa87ef158901881ead51a47dcd."
    },
    {
      "created_at": "2023-05-15T09:14:38.000Z",
      "keyword": [
        "DCS_Cache_Hidden_Image_3.0.10.tar.gz",
        "1/1"
      ],
      "log_code": "migration.0026",
      "log_level": "INFO",
      "message": "Migrating files succeeded. File name: DCS_Cache_Hidden_Image_3.0.10.tar.gz; progress: 1/1."
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "111400063",
  "error_msg": "Invalid {0} parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
