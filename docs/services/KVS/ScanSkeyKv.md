# ScanSkeyKv

指定表及分区键，携带条件查询kv；允许指定过滤条件。

- 云服务：KVS（KVS）
- 接口版本：v1
- 请求方式：`POST /v1/scan-skey-kv`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --store_name
    optional    string    query    仓名，全域唯一，不同租户的仓名不能相同。 
    - 格式：${prefix}-${region-code}-${account-id}，其中prefix为自定义前缀，region-code为kvs集群所在的区域代码，account-id为用户的账户id
    - 取值字符限制：[a-z0-9-]+
    - 长度：[16,52]
    > "-"不能出现在名字头部或尾部
  --shard_key
    required    string    body    要遍历的指定分区键下的kv。
  --table_name
    required    string    body    表名，仓内唯一。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
  --end_sort_key
    optional    string    body    终止主键或索引键值，默认空表示直到最后，右开。
  --filter_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].field
    optional    string    body    条件字段。
  --filter_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --filter_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --filter_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --filter_expression.composed_expression.expressions.[N].multi_field_expression.logic
    optional    string    body    多字段条件，多个相同优先级的单字段条件。
  --filter_expression.composed_expression.expressions.[N].single_field_expression.field
    optional    string    body    条件字段。
  --filter_expression.composed_expression.expressions.[N].single_field_expression.func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --filter_expression.composed_expression.expressions.[N].single_field_expression.value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --filter_expression.composed_expression.expressions.[N].single_field_expression.value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --filter_expression.composed_expression.logic
    optional    string    body    逻辑关系，取值如"$and", "$or", "$nor"。
  --filter_expression.multi_field_expression.expressions.[N].field
    optional    string    body    条件字段。
  --filter_expression.multi_field_expression.expressions.[N].func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --filter_expression.multi_field_expression.expressions.[N].value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --filter_expression.multi_field_expression.expressions.[N].value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --filter_expression.multi_field_expression.logic
    optional    string    body    多字段条件，多个相同优先级的单字段条件。
  --filter_expression.single_field_expression.field
    optional    string    body    条件字段。
  --filter_expression.single_field_expression.func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --filter_expression.single_field_expression.value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --filter_expression.single_field_expression.value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --filter_expression.single_kv_expression.func
    optional    string    body    取值："is_doc", "is_blob", "is_exist", "not_exist"。
  --hint_index_name
    optional    string    body    create_table时指定的索引名。
  --limit
    optional    integer    body    数据量不超过1MB时，返回的文档个数，最大100个，默认1MB或者100个文档。
  --return_count_only
    optional    boolean    body    返回查询条件对应的KV总数.
    - 当KV总数小于limit条件时，返回KV查询结果和KV总数。
    - 当KV总数多于limit条件时，只返回KV总数。
  --start_sort_key
    optional    string    body    起始排序键值，默认空表示从头遍历，左闭。
    > 分页返回时，该值使用上次响应返回的cursor_sort_key
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KVS ScanSkeyKv --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KVS ScanSkeyKv --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_sort_key": "string",
    "filter_expression": {
      "composed_expression": {
        "expressions": [
          {
            "multi_field_expression": {
              "expressions": [
                {
                  "field": "string",
                  "func": "string",
                  "value": "string",
                  "value_array": [
                    {}
                  ]
                }
              ],
              "logic": "string"
            },
            "single_field_expression": {
              "field": "string",
              "func": "string",
              "value": "string",
              "value_array": [
                {}
              ]
            }
          }
        ],
        "logic": "string"
      },
      "multi_field_expression": {
        "expressions": [
          {
            "field": "string",
            "func": "string",
            "value": "string",
            "value_array": [
              {}
            ]
          }
        ],
        "logic": "string"
      },
      "single_field_expression": {
        "field": "string",
        "func": "string",
        "value": "string",
        "value_array": [
          {}
        ]
      },
      "single_kv_expression": {
        "func": "string"
      }
    },
    "hint_index_name": "string",
    "limit": 0,
    "return_count_only": true,
    "shard_key": "string",
    "start_sort_key": "string",
    "table_name": "string"
  },
  "query": {
    "store_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KVS ScanSkeyKv --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  returned_count
    integer    返回的文档数量，为0不表示结束。
    - 如果filtered_count超过500仍无匹配，则返回0。
    -  长度：4
  filtered_count
    integer    被过滤掉的文档数量。
    - 长度：4
  cursor_sort_key
    string    下次请求时的start_key。
    > 该值为空时，表示指定范围或者指定filter条件所有kv已经返回。
  returned_kv_items.[N].kv_doc
    string    对kv_doc有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "filtered_count": 0,
  "kv_array": [
    {
      "returned_kv_items": {
        "kv_doc": {
          "filename": "test_file_1",
          "otherKey": "otherValue",
          "owner": "user_1"
        }
      }
    }
  ],
  "returned_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
