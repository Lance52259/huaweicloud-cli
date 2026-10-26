# ShowReportTaskDetailsData

查询指定租户下的指定报告的详情类数据

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/reports/{{report_id}}/task-details-data`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户ID
  --report_id
    required    string    path    报告ID
  --limit
    optional    integer    query    单次查询的条数限制,取值范围(0,100]，默认值为10，用于限制结果数据条数。
  --marker
    optional    string    query    请求游标
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCC ShowReportTaskDetailsData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ShowReportTaskDetailsData --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value",
    "report_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCC ShowReportTaskDetailsData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
