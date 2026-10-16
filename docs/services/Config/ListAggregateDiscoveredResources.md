# ListAggregateDiscoveredResources

查询资源聚合器中特定资源的列表。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/aggregate-discovered-resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Config ListAggregateDiscoveredResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListAggregateDiscoveredResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "aggregator_id": "value",
    "filter": {
      "account_id": "value",
      "region_id": "value",
      "resource_id": "value",
      "resource_name": "value"
    },
    "provider": "value",
    "resource_type": "value"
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

```bash
hcloud Config ListAggregateDiscoveredResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
