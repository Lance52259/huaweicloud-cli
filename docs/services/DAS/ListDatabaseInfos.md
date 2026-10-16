# ListDatabaseInfos

获取数据库相关的cpu和内存信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/list-database-infos`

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
    required    string    path    实例id
  --engine_type
    optional    string    query    数据库引擎类型
```

## 请求示例

```bash
hcloud DAS ListDatabaseInfos --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].database_name
    string    数据库名称
  [N].total_cpu
    number    该数据库的cpu占比
  [N].total_memory
    number    该数据库的内存占比
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "database_name": "postgres",
    "total_cpu": 0,
    "total_memory": 2.0636563
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
