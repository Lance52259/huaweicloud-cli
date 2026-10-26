# ListSchemaNames

获取schema名称列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/schema/clouddba-get-schema-name-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ListSchemaNames --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListSchemaNames --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ListSchemaNames --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
