# ShowTask

查询任务详情

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/tasks/{{task_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --task_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud BCC ShowTask --cli-profile=profileName --domain_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_basic_info.task_id
    string    任务ID
  task_basic_info.task_type
    string    任务类型枚举
  task_basic_info.task_status
    string    任务状态枚举
  task_basic_info.resource_name
    string    资源名称
  task_basic_info.resource_id
    string    资源ID
  task_basic_info.resource_type
    string    Server：云服务器
    Volume：云硬盘
    Sfs-Turbo：高性能文件系统
    Workspace：云桌面
    MySQL：云数据库RDS(MySQL)
    PostgreSQL：云数据库RDS(PostgreSQL)
    SQLServer：云数据库RDS(SQLServer)
    MariaDB：云数据库RDS(MariaDB)
    GaussDB：云数据库GaussDB
  task_basic_info.region_id
    string    任务归属的区域ID
  task_basic_info.vault_name
    string    存储库名称
  task_basic_info.vault_id
    string    存储库ID
  task_basic_info.task_start_time
    string    任务开始时间
  task_basic_info.task_end_time
    string    任务结束时间
  task_additional_info.item_number
    integer    附加信息条数
  task_additional_info.additional_info.{*}
    string    附加信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_additional_info": {
    "additional_info": {
      "{*}": "string"
    },
    "item_number": 0
  },
  "task_basic_info": {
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
