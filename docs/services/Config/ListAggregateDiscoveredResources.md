# ListAggregateDiscoveredResources

查询资源聚合器中特定资源的列表。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/aggregate-discovered-resources`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --aggregator_id
    required    string    body    资源聚合器ID。
  --filter.account_id
    optional    string    body    帐号ID。
  --filter.region_id
    optional    string    body    区域ID。
  --filter.resource_id
    optional    string    body    资源ID。
  --filter.resource_name
    optional    string    body    资源名称。
  --provider
    optional    string    body    云服务类型。
  --resource_type
    optional    string    body    资源类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config ListAggregateDiscoveredResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListAggregateDiscoveredResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "aggregator_id": "string",
    "filter": {
      "account_id": "string",
      "region_id": "string",
      "resource_id": "string",
      "resource_name": "string"
    },
    "provider": "string",
    "resource_type": "string"
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ListAggregateDiscoveredResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_identifiers.[N].resource_id
    string    资源ID。
  resource_identifiers.[N].resource_name
    string    资源名称。
  resource_identifiers.[N].provider
    string    云服务类型。
  resource_identifiers.[N].type
    string    资源类型。
  resource_identifiers.[N].source_account_id
    string    源帐号ID。
  resource_identifiers.[N].region_id
    string    资源所属区域。
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "CAESIDdjYTM0NDc4MzBiZDQ5YzliNjMwYTk5NjgwZWFmOTBmGgQ-0aw3"
  },
  "resource_identifiers": [
    {
      "provider": "vpc",
      "region_id": "region1",
      "resource_id": "1a429d95-3723-4bfa-b54a-19f041f66fe5",
      "resource_name": "vpc1",
      "source_account_id": "3fd23817bd85480e8dc4f520075de348",
      "type": "vpcs"
    },
    {
      "provider": "vpc",
      "region_id": "region2",
      "resource_id": "3d23d144-82e8-4c7c-b0f7-06e4f413d0ee",
      "resource_name": "vpc2",
      "source_account_id": "3fd23817bd85480e8dc4f520075de348",
      "type": "vpcs"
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
