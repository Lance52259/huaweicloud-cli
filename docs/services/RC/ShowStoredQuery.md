# ShowStoredQuery

Show Resource Query Language

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`GET /v1/resource-center/stored-queries/{{query_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --query_id
    required    string    path    查询ID
```

## 请求示例

```bash
hcloud RC ShowStoredQuery --cli-profile=profileName --query_id=value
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
