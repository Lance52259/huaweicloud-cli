# UpdateStoredQuery

Update Resource Query Language

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-center/stored-queries/{{query_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --query_id
    required    string    path    查询ID
  --expression
    required    string    body    ResourceQL 表达式
  --name
    required    string    body    ResourceQL 名字
  --description
    optional    string    body    ResourceQL 描述
```

## 请求示例

1. 执行 `hcloud RC UpdateStoredQuery --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RC UpdateStoredQuery --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "expression": "value",
    "name": "value"
  },
  "path": {
    "query_id": "value"
  }
}
```

```bash
hcloud RC UpdateStoredQuery --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created
    string    ResourceQL 创建时间
  description
    string    ResourceQL 描述
  expression
    string    ResourceQL 表达式
  id
    string    ResourceQL ID
  name
    string    ResourceQL 名字
  updated
    string    ResourceQL 更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created": "string",
  "description": "string",
  "expression": "string",
  "id": "string",
  "name": "string",
  "updated": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
