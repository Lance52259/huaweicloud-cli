# ListConfigurationAggregators

查询资源聚合器列表。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/aggregators`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --aggregator_name
    optional    string    query    资源聚合器名称。
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config ListConfigurationAggregators --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListConfigurationAggregators --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "aggregator_name": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ListConfigurationAggregators --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configuration_aggregators.[N].aggregator_name
    string    资源聚合器名称。
  configuration_aggregators.[N].aggregator_id
    string    资源聚合器ID。
  configuration_aggregators.[N].aggregator_urn
    string    资源聚合器标识符。
  configuration_aggregators.[N].aggregator_type
    string    聚合器类型。
  configuration_aggregators.[N].account_aggregation_sources.domain_ids.[N]
    array<string>    domain_id。
  configuration_aggregators.[N].updated_at
    string    资源聚合器更新时间。
  configuration_aggregators.[N].created_at
    string    资源聚合器创建时间。
  configuration_aggregators.[N].tags.[N].key
    string    键。最大长度128个unicode字符。 key符合3.1 KEY字符集规范。
  configuration_aggregators.[N].tags.[N].value
    string    值。每个值最大长度255个unicode字符。value符合3.2 VALUE字符集规范。
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration_aggregators": [
    {
      "account_aggregation_sources": {
        "domain_ids": [
          "3fd23817bd85480e8dc4f520075de348"
        ]
      },
      "aggregator_id": "2f0cc4991bac4940ae20a3630818589e",
      "aggregator_name": "example_aggregator",
      "aggregator_type": "ACCOUNT",
      "aggregator_urn": "rms::e74e043fab784a45ad88f5ef6a4bcffc:aggregationAggregator:2f0cc4991bac4940ae20a3630818589e",
      "created_at": "2020-01-18T02:49:12.465Z",
      "updated_at": "2020-01-18T02:49:12.465Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "CAESIDdjYTM0NDc4MzBiZDQ5YzliNjMwYTk5NjgwZWFmOTBmGgQ-0aw3"
  }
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
