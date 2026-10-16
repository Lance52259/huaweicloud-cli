# ShowAggregateDiscoveredResourceCounts

查询聚合器中帐号资源的计数，支持通过过滤器和GroupByKey来统计资源数量。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/aggregate-discovered-resource-counts`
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
  --group_by_key
    required    string    body    用于对资源计数进行分组的键（RESOURCE_TYPE | ACCOUNT_ID）。
  --filter.account_id
    optional    string    body    帐号ID。
  --filter.region_id
    optional    string    body    区域ID。
  --filter.resource_type
    optional    string    body    资源类型。
```

## 请求示例

1. 执行 `hcloud Config ShowAggregateDiscoveredResourceCounts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowAggregateDiscoveredResourceCounts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "aggregator_id": "value",
    "filter": {
      "account_id": "value",
      "region_id": "value",
      "resource_type": "value"
    },
    "group_by_key": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config ShowAggregateDiscoveredResourceCounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_by_key": "DOMAIN",
  "grouped_resource_counts": [
    {
      "group_name": "3fd23817bd85480e8dc4f520075de348",
      "resource_count": 23
    }
  ],
  "total_discovered_resources": 23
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
