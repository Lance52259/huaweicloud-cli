# ListReplicationJobs

获取当前备份迁移任务列表，不包含已删除的任务。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/backup-migration-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
    en-us：英文
    zh-cn：中文
  --completed_at
    optional    string    query    完成时间。
  --create_at
    optional    string    query    创建时间。
  --dbs_instance_ids
    optional    array<string>    query    数据库实例ID，最大数量为10。
  --description
    optional    string    query    描述。
  --enterprise_project_id
    optional    string    query    企业项目ID。
  --limit
    optional    integer    query    查询返回记录的数量限制，默认值为10。
  --name
    optional    string    query    任务名称，支持模糊搜索。
  --offset
    optional    integer    query    偏移量，默认值为0，表示查询该偏移量后面的记录。
  --sort_dir
    optional    string    query    排序方法。
  --sort_key
    optional    string    query    排序字段。
    取值：name，db_type，inst_id，ip，created_at，description，tag_value
  --status
    optional    string    query    备份迁移任务状态。
    TRANSFERRING：恢复中
    SUCCESS：成功
    FAILED：失败
    PRECHECK FAILED：预检查失败
  --tags
    optional    string    query    标签。
```

## 请求示例

1. 执行 `hcloud DRS ListReplicationJobs/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ListReplicationJobs/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "completed_at": "value",
    "create_at": "value",
    "dbs_instance_ids": [
      "value1"
    ],
    "description": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud DRS ListReplicationJobs/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    备份迁移任务总数。
  jobs.[N].id
    string    任务ID。
  jobs.[N].name
    string    任务名称。
  jobs.[N].status
    string    任务状态。
    - TRANSFERRING：恢复中
    - SUCCESS：成功
    - FAILED：失败
    - PRECHECK FAILED：预检查失败
  jobs.[N].engine_type
    string    数据库引擎。
    - sqlserver：RDS for SQL Server引擎
  jobs.[N].error_log
    string    错误日志。
  jobs.[N].description
    string    描述。
  jobs.[N].create_time
    string    任务创建时间。
  jobs.[N].finish_time
    string    任务完成时间。
  jobs.[N].enterprise_project_id
    string    企业项目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 35,
  "jobs": [
    {
      "create_time": "2024-08-19T02:27:15Z",
      "description": "目标RDS实例名称：rds-sqlserver2022-stand",
      "engine_type": "sqlserver",
      "enterprise_project_id": "0",
      "finish_time": "2024-08-19T02:29:03Z",
      "id": "0667845a-6291-4e2a-95b0-190c0abjb703",
      "name": "DRS-6813",
      "status": "SUCCESS"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
