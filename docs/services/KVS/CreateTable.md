# CreateTable

在指定仓内创建表，表名在仓内唯一；创建表时，指定主键模板及本地二级索引模板及全局二级索引模板。创建表时，如果仓不存在，将会自动创建仓。

- 云服务：KVS（KVS）
- 接口版本：v1
- 请求方式：`POST /v1/create-table`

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
  --primary_key_schema.shard_key_fields.[N].name
    required    string    body    字段名。
  --table_name
    required    string    body    表名，仓内唯一。
  --bill_mode
    optional    string    body    表计费模式，可为"provisioned"或"on_demand"
    - 预置模式：provisioned
    - 按需模式：on_demand
  --global_secondary_index_schema.[N].abstract_fields.[N]
    optional    array<string>    body    摘要字段名数组。
  --global_secondary_index_schema.[N].index_name
    optional    string    body    二级索引名称，表内唯一。
  --global_secondary_index_schema.[N].provisioned_throughput.rcu
    optional    integer    body    预置表级读请求单元数
  --global_secondary_index_schema.[N].provisioned_throughput.wcu
    optional    integer    body    预置表级写请求单元数
  --global_secondary_index_schema.[N].shard_key_fields.[N].name
    optional    string    body    字段名。
  --global_secondary_index_schema.[N].shard_key_fields.[N].order
    optional    boolean    body    bool值预留无意义。
  --global_secondary_index_schema.[N].shard_mode
    optional    string    body    分区模式。
  --global_secondary_index_schema.[N].sort_key_fields.[N].name
    optional    string    body    字段名。
  --global_secondary_index_schema.[N].sort_key_fields.[N].order
    optional    boolean    body    bool值预留无意义。
  --local_secondary_index_schema.[N].abstract_fields.[N]
    optional    array<string>    body    摘要字段名数组。
  --local_secondary_index_schema.[N].index_name
    optional    string    body    二级索引名称，表内唯一。
  --local_secondary_index_schema.[N].sort_key_fields.[N].name
    optional    string    body    字段名。
  --local_secondary_index_schema.[N].sort_key_fields.[N].order
    optional    boolean    body    bool值预留无意义。
  --pre_split_key_options.range_split_points.[N]
    optional    array<string>    body    在range分区模式有效，最大10个。
  --primary_key_schema.shard_key_fields.[N].order
    optional    boolean    body    bool值预留无意义。
  --primary_key_schema.shard_mode
    optional    string    body    分区模式。
  --primary_key_schema.sort_key_fields.[N].name
    optional    string    body    字段名。
  --primary_key_schema.sort_key_fields.[N].order
    optional    boolean    body    bool值预留无意义。
  --provisioned_throughput.rcu
    optional    integer    body    预置表级读请求单元数
  --provisioned_throughput.wcu
    optional    integer    body    预置表级写请求单元数
  --sse_specification.cmk_id
    optional    string    body    KMS中的用户主密钥ID。非必填项，仅当加密类型是SSE-KMS-C时需要填写该字段。
  --sse_specification.enable
    optional    boolean    body    启用静态加密。
  --sse_specification.sse_algorithm
    optional    string    body    加密算法，支持AES256_GCM。
  --sse_specification.sse_type
    optional    string    body    加密类型，支持SSE-KMS-S和SSE-KMS-C。
  --ttl_specification.enable
    optional    boolean    body    TTL开关
  --ttl_specification.expire_after_seconds
    optional    integer    body    生存时间，以秒为单位
  --ttl_specification.field_name
    optional    string    body    文档中记录TTL过期时间的字段名，字段值为UTC时间，单位秒
```

## 请求示例

1. 执行 `hcloud KVS CreateTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KVS CreateTable --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bill_mode": "value",
    "global_secondary_index_schema": [
      {
        "abstract_fields": [
          {}
        ],
        "index_name": "value",
        "provisioned_throughput": {
          "rcu": 1,
          "wcu": 1
        },
        "shard_key_fields": [
          {
            "name": "value",
            "order": true
          }
        ],
        "shard_mode": "value",
        "sort_key_fields": [
          {
            "name": "value",
            "order": true
          }
        ]
      }
    ],
    "local_secondary_index_schema": [
      {
        "abstract_fields": [
          {}
        ],
        "index_name": "value",
        "sort_key_fields": [
          {
            "name": "value",
            "order": true
          }
        ]
      }
    ],
    "pre_split_key_options": {
      "range_split_points": [
        {}
      ]
    },
    "primary_key_schema": {
      "shard_key_fields": [
        {
          "name": "value",
          "order": true
        }
      ],
      "shard_mode": "value",
      "sort_key_fields": [
        {
          "name": "value",
          "order": true
        }
      ]
    },
    "provisioned_throughput": {
      "rcu": 1,
      "wcu": 1
    },
    "sse_specification": {
      "cmk_id": "value",
      "enable": true,
      "sse_algorithm": "value",
      "sse_type": "value"
    },
    "table_name": "value",
    "ttl_specification": {
      "enable": true,
      "expire_after_seconds": 1,
      "field_name": "value"
    }
  },
  "query": {
    "store_name": "value"
  }
}
```

```bash
hcloud KVS CreateTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  table_name
    string    表名，仓内唯一。
  bill_mode
    string    计费模式，可为"provisioned"或"on_demand"
  provisioned_throughput.rcu
    integer    预置表级读请求单元数
  provisioned_throughput.wcu
    integer    预置表级写请求单元数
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
  pre_split_key_options.range_split_points.[N]
    array<string>    在range分区模式有效，最大10个。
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
  "table_name": "test_table"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "KVS.00000001",
  "error_msg": "系统遇到内部错误，请重试。"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "KVS.00000001",
  "error_msg": "系统遇到内部错误，请重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
