# ShowAggregateDiscoveredResourceCounts

查询聚合器中帐号资源的计数，支持通过过滤器和GroupByKey来统计资源数量。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/aggregate-discovered-resource-counts`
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

1. **获取操作参数JSON骨架**

执行 `hcloud Config ShowAggregateDiscoveredResourceCounts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowAggregateDiscoveredResourceCounts --skeleton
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
      "resource_type": "string"
    },
    "group_by_key": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ShowAggregateDiscoveredResourceCounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_by_key
    string    资源计数进行分组的键。
  grouped_resource_counts.[N].group_name
    string    分组名称。
  grouped_resource_counts.[N].resource_count
    integer    资源数量。
  total_discovered_resources
    integer    指定过滤器的资源聚合器中存在的资源总数。
```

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
