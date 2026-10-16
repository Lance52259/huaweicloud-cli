# ShowAggregateResourceConfig

查询源帐号中特定资源的详情。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-resource-config`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --aggregator_id
    required    string    body    资源聚合器ID。
  --resource_identifier.provider
    required    string    body    云服务类型。
  --resource_identifier.region_id
    required    string    body    资源所属区域。
  --resource_identifier.resource_id
    required    string    body    资源ID。
  --resource_identifier.source_account_id
    required    string    body    源帐号ID。
  --resource_identifier.type
    required    string    body    资源类型。
  --resource_identifier.resource_name
    optional    string    body    资源名称。
```

## 请求示例

1. 执行 `hcloud Config ShowAggregateResourceConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowAggregateResourceConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "aggregator_id": "value",
    "resource_identifier": {
      "provider": "value",
      "region_id": "value",
      "resource_id": "value",
      "resource_name": "value",
      "source_account_id": "value",
      "type": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config ShowAggregateResourceConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aggregator_domain_id": "e74e043fab784a45ad88f5ef6a4bcffc",
  "aggregator_id": "7ca3447830bd49c9b630a99680eaf90f",
  "created": "2022-10-24T07:03:40Z",
  "domain_id": "3fd23817bd85480e8dc4f520075de348\"",
  "ep_id": 0,
  "name": "vpc-xxx",
  "project_id": "377cd852c57e4e949fc27c4882310364",
  "properties": {
    "cidr": "192.168.0.0/16",
    "status": "OK"
  },
  "provider": "vpc",
  "region_id": "regionid1",
  "resource_id": "1a429d95-3723-4bfa-b54a-19f041f66fe5",
  "type": "vpcs",
  "updated": "2022-10-24T07:04:17Z"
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
