# RunAggregateResourceQuery

对指定聚合器执行高级查询。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/{{aggregator_id}}/run-query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --aggregator_id
    required    string    path    资源聚合器ID。
  --domain_id
    required    string    path    帐号ID
  --expression
    required    string    body    ResourceQL 表达式
```

## 请求示例

```bash
hcloud Config RunAggregateResourceQuery --cli-profile=profileName --aggregator_id=value --domain_id=value --expression=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "query_info": {
    "select_fields": [
      "id"
    ]
  },
  "results": [
    {
      "id": "91252cc9-bfd9-0709-0912-56b397e0ba3f"
    }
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
