# ListTasks

查询任务列表

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --end_time
    optional    string    query    查询范围结束时间，例如：2025-03-21T09:31:45Z。
  --limit
    optional    integer    query    单次查询的条数限制,取值范围(0,100]，默认值为10，用于限制结果数据条数。
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页。
  --region_id
    optional    string    query    RegionID
  --resource_type
    optional    string    query    资源类型，取值范围：Server,Volume,Sfs-Turbo,Workspace,MySQL,PostgreSQL,SQLServer,MariaDB,GaussDB
  --start_time
    optional    string    query    查询范围起始时间，例如：2025-03-20T09:31:45Z。
  --task_status
    optional    string    query    任务状态，取值范围：success,failed,running,skipped,timeout
  --task_type
    optional    string    query    任务类型，取值范围：backup,replication,restore,delete,vault_delete,remove_resource
```

## 请求示例

1. 执行 `hcloud BCC ListTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "marker": "value",
    "region_id": "value",
    "resource_type": "value",
    "start_time": "value",
    "task_status": "value",
    "task_type": "value"
  }
}
```

```bash
hcloud BCC ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    本次分页查询响应的任务条数
  next_marker
    string    下一页的marker
  tasks.[N].task_id
    string    任务ID
  tasks.[N].task_type
    string    任务类型枚举
  tasks.[N].task_status
    string    任务状态枚举
  tasks.[N].resource_name
    string    资源名称
  tasks.[N].resource_id
    string    资源ID
  tasks.[N].resource_type
    string    Server：云服务器
    Volume：云硬盘
    Sfs-Turbo：高性能文件系统
    Workspace：云桌面
    MySQL：云数据库RDS(MySQL)
    PostgreSQL：云数据库RDS(PostgreSQL)
    SQLServer：云数据库RDS(SQLServer)
    MariaDB：云数据库RDS(MariaDB)
    GaussDB：云数据库GaussDB
  tasks.[N].region_id
    string    任务归属的区域ID
  tasks.[N].vault_name
    string    存储库名称
  tasks.[N].vault_id
    string    存储库ID
  tasks.[N].task_start_time
    string    任务开始时间
  tasks.[N].task_end_time
    string    任务结束时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "next_marker": "string",
  "tasks": [
    {
      "region_id": "string",
      "resource_id": "string",
      "resource_name": "string",
      "resource_type": "Server",
      "task_end_time": "string",
      "task_id": "43e4feaab48f11e89039fa163ebaa7e4br01;4827f2da-b008-4507-ab7d-42d0df5ed912",
      "task_start_time": "string",
      "task_status": "success",
      "task_type": "backup",
      "vault_id": "string",
      "vault_name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
