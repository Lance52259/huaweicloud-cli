# ShowDatabaseLevelDatabase

查询库级备份包含的库

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/database/db-table-name`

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
  --backup_id
    required    string    query    备份id
```

## 请求示例

```bash
hcloud RDS ShowDatabaseLevelDatabase --cli-profile=profileName --project_id=value --instance_id=value --backup_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"bucket_name\": \"backet1\",\n    \"databases\": [\n        {\n            \"database_name\": \"databases1\",\n            \"backup_file_name\": \"file1\",\n            \"backup_file_size\": 10\n        },\n        {\n            \"database_name\": \"databases2\",\n            \"backup_file_name\": \"file2\",\n            \"backup_file_size\": 11\n        },\n        {\n            \"database_name\": \"databases3\",\n            \"backup_file_name\": \"file3\",\n            \"backup_file_size\": 12\n        },\n    ],\n    \"database_limit\": 50\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
