# ShowAggregateResourceConfig

查询源帐号中特定资源的详情。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-resource-config`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --aggregator_id
    required    string    body    资源聚合器ID。
  --resource_identifier
    required    string    body    资源详细信息的列表。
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

1. **获取操作参数JSON骨架**

执行 `hcloud Config ShowAggregateResourceConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowAggregateResourceConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "aggregator_id": "string",
    "resource_identifier": {
      "provider": "string",
      "region_id": "string",
      "resource_id": "string",
      "resource_name": "string",
      "source_account_id": "string",
      "type": "string"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ShowAggregateResourceConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_id
    string    资源ID。
  aggregator_id
    string    聚合器ID。
  aggregator_domain_id
    string    聚合器帐号。
  domain_id
    string    聚合资源所属帐号的ID。
  ep_id
    string    企业项目ID。
  provider
    string    云服务名称。
  type
    string    资源类型。
  name
    string    资源名称。
  region_id
    string    区域ID。
  project_id
    string    Openstack中的项目ID。
  created
    string    资源创建时间。
  updated
    string    资源更新时间。
  tags.{*}
    string    资源标签。
  properties.{*}
    object    资源详细属性。
```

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
