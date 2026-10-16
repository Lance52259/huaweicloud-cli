# UpdateConfigurationAggregator

更新资源聚合器。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/domains/{{domain_id}}/aggregators/{{aggregator_id}}`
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
  --aggregator_name
    required    string    body    资源聚合器名称
  --aggregator_type
    required    string    body    聚合器类型（ACCOUNT | ORGANIZATION）。
  --account_aggregation_sources.domain_ids.[N]
    optional    array<string>    body    帐号列表。
  --tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。 key符合3.1 KEY字符集规范。
  --tags.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。value符合3.2 VALUE字符集规范。
```

## 请求示例

1. 执行 `hcloud Config UpdateConfigurationAggregator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config UpdateConfigurationAggregator --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account_aggregation_sources": {
      "domain_ids": [
        {}
      ]
    },
    "aggregator_name": "value",
    "aggregator_type": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "aggregator_id": "value",
    "domain_id": "value"
  }
}
```

```bash
hcloud Config UpdateConfigurationAggregator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_aggregation_sources": {
    "domain_ids": [
      "3fd23817bd85480e8dc4f520075de348"
    ]
  },
  "aggregator_id": "7ca3447830bd49c9b630a99680eaf90f",
  "aggregator_name": "example_aggregator",
  "aggregator_type": "ACCOUNT",
  "aggregator_urn": "rms::e74e043fab784a45ad88f5ef6a4bcffc:aggregationAggregator:7ca3447830bd49c9b630a99680eaf90f",
  "created_at": "2020-01-18T02:49:12.465Z",
  "updated_at": "2020-01-18T02:49:12.465Z"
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
