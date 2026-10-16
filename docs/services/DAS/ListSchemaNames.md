# ListSchemaNames

获取schema名称列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/schema/clouddba-get-schema-name-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --db_name
    required    string    query    数据库名
  --is_with_all_user
    optional    string    query    是否包含所有用户
  --node_id
    optional    string    query    节点ID
  --node_type
    optional    string    query    节点类型
  --obj_type
    optional    string    query    对象类型
```

## 请求示例

1. 执行 `hcloud DAS ListSchemaNames --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListSchemaNames --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "is_with_all_user": "value",
    "node_id": "value",
    "node_type": "value",
    "obj_type": "value"
  }
}
```

```bash
hcloud DAS ListSchemaNames --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].schema_name
    string    schema名称
  total
    integer    列表大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
