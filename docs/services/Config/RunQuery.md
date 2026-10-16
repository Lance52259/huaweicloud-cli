# RunQuery

执行高级查询

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/run-query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --expression
    required    string    body    ResourceQL 表达式
```

## 请求示例

```bash
hcloud Config RunQuery --cli-profile=profileName --domain_id=value --expression=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  query_info
    string    -
  query_info.select_fields
    array    ResourceQL 查询字段
  results
    array    ResourceQL 查询结果.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "query_info": {
    "select_fields": [
      "string"
    ]
  },
  "results": [
    {}
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
