# ShowMigrationProjectDetail

查询迁移项目详情。只有migration_project_status为"READY"时才能调用该接口。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/migration-projects/{{migration_project_id}}/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --migration_project_id
    required    string    path    迁移项目ID。
```

## 请求示例

```bash
hcloud UGO ShowMigrationProjectDetail --cli-profile=profileName --project_id=value --migration_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  migration_project_id
    integer    迁移项目ID。
  migration_project_name
    string    迁移项目状态。
  evaluation_project_name
    string    对应的评估项目名称。
  source_db_info.port
    string    端口。
  source_db_info.ip
    string    连接IP。
  source_db_info.user_name
    string    用户名。
  source_db_info.service_name
    string    服务名。
  source_db_info.connection_string
    string    连接字符串。
  target_db_info.port
    string    端口。
  target_db_info.ip
    string    连接IP。
  target_db_info.user_name
    string    用户名。
  target_db_info.service_name
    string    服务名。
  target_db_info.connection_string
    string    连接字符串。
  created_time
    string    创建时间。
  updated_time
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "2022-06-20T04:11:13Z",
  "evaluation_project_name": "ugo_best",
  "migration_project_id": 220,
  "migration_project_name": "ugo_migration_2",
  "source_db_info": {
    "connection_string": "100.xx.xxx.xxx:1521:ORCL",
    "ip": "",
    "port": "",
    "service_name": "",
    "user_name": "ugo"
  },
  "target_db_info": {
    "connection_string": "",
    "ip": "19x.1x8.x.96",
    "port": "3306",
    "service_name": "ugo",
    "user_name": "root"
  },
  "updated_time": "2022-06-20T04:11:13Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
