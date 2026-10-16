# DescribeTable

指定仓查询表属性，如容量，规模，配额。

- 云服务：KVS（KVS）
- 接口版本：v1
- 请求方式：`POST /v1/describe-table`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --store_name
    optional    string    query    仓名，全域唯一，不同租户的仓名不能相同。 
    - 格式：${prefix}-${region-code}-${account-id}，其中prefix为自定义前缀，region-code为kvs集群所在的区域代码，account-id为用户的账户id
    - 取值字符限制：[a-z0-9-]+
    - 长度：[16,52]
    > "-"不能出现在名字头部或尾部
  --table_name
    required    string    body    表名。
    - 长度：[3, 63]
    - 取值字符限制：[a-zA-Z0-9_-]+
```

## 请求示例

```bash
hcloud KVS DescribeTable --cli-profile=profileName --table_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  table_name
    string    表名。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
  primary_key_schema.shard_key_fields.[N].name
    string    字段名。
  primary_key_schema.shard_key_fields.[N].order
    boolean    bool值预留无意义。
  primary_key_schema.shard_mode
    string    分区模式。
  primary_key_schema.sort_key_fields.[N].name
    string    字段名。
  primary_key_schema.sort_key_fields.[N].order
    boolean    bool值预留无意义。
  local_secondary_index_schema.[N].index_name
    string    二级索引名称，表内唯一。
  local_secondary_index_schema.[N].sort_key_fields.[N].name
    string    字段名。
  local_secondary_index_schema.[N].sort_key_fields.[N].order
    boolean    bool值预留无意义。
  local_secondary_index_schema.[N].abstract_fields.[N]
    array<string>    摘要字段名数组。
  global_secondary_index_schema.[N].index_name
    string    二级索引名称，表内唯一。
  global_secondary_index_schema.[N].shard_key_fields.[N].name
    string    字段名。
  global_secondary_index_schema.[N].shard_key_fields.[N].order
    boolean    bool值预留无意义。
  global_secondary_index_schema.[N].shard_mode
    string    分区模式。
  global_secondary_index_schema.[N].sort_key_fields.[N].name
    string    字段名。
  global_secondary_index_schema.[N].sort_key_fields.[N].order
    boolean    bool值预留无意义。
  global_secondary_index_schema.[N].abstract_fields.[N]
    array<string>    摘要字段名数组。
  global_secondary_index_schema.[N].provisioned_throughput.rcu
    integer    预置表级读请求单元数
  global_secondary_index_schema.[N].provisioned_throughput.wcu
    integer    预置表级写请求单元数
  run_time_info.table_info.table_status
    string    表状态。
    - "creating"
    - "active"
    - "deleting"
  run_time_info.local_secondary_index_infos.[N].index_name
    string    索引状态。
    - 长度：[1, 255]
    - 取值字符限制：[a-z0-9_-]+
  run_time_info.local_secondary_index_infos.[N].index_status
    string    索引状态。
    - "creating"
    - "active"
    - "deleting"
  run_time_info.global_secondary_index_infos.[N].index_name
    string    二级索引名称。
  run_time_info.global_secondary_index_infos.[N].index_status
    string    二级索引名称。
    - "creating"
    - "active"
    - "deleting"
  ttl_specification.enable
    boolean    TTL开关
  ttl_specification.expire_after_seconds
    integer    生存时间，以秒为单位
  ttl_specification.field_name
    string    文档中记录TTL过期时间的字段名，字段值为UTC时间，单位秒
  sse_specification.enable
    boolean    启用静态加密。
  sse_specification.sse_type
    string    加密类型，支持SSE-KMS-S和SSE-KMS-C。
  sse_specification.sse_algorithm
    string    加密算法，支持AES256_GCM。
  sse_specification.cmk_id
    string    KMS中的用户主密钥ID。非必填项，仅当加密类型是SSE-KMS-C时需要填写该字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "primary_key_schema": {
    "shard_key_fields": [
      {
        "name": "owner",
        "order": true
      }
    ],
    "sort_key_fields": [
      {
        "name": "filename",
        "order": true
      }
    ]
  },
  "runtime_info": {
    "table_info": {
      "table_status": "ACTIVE"
    }
  },
  "table_name": "test_table_1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "KVS.00000001",
  "error_msg": "系统遇到内部错误，请重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
