# ScanKv

指定表，扫描表下所有kv；允许指定过滤条件。

- 云服务：KVS（KVS）
- 接口版本：v1
- 请求方式：`POST /v1/scan-kv`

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
    required    string    body    表名，仓内唯一。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
  --end_key
    optional    string    body    终止主键或索引键值。
    - 默认空，表示直到最后，右开。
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
    optional    string    body    create_table时指定的索引名，默认空表示主索引。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
  --limit
    optional    integer    body    数据量不超过1MB时，返回的文档个数，最大100个，默认1MB或者100个文档。
  --projection_fields.[N]
    optional    array<string>    body    对kv_doc有效，返回指定字段列表，默认全部。
  --return_count_only
    optional    boolean    body    返回查询条件对应的KV总数.
    - 当KV总数小于limit条件时，返回KV查询结果和KV总数。
    - 当KV总数多于limit条件时，只返回KV总数。
  --sample_segments_count
    optional    integer    body    对表进行采样，尽最大努力保证返回的段列表均分整张表。举例：sample_segments_count=4，返回的段列表[MinKey, KV1)、[KV1,KV2)、[KV2,KV3)和[KV3,MaxKey)。用户可以使用scan-kv对这四个分区执行并发扫描，提高遍历效率。
    - 范围: [1, 10000]。默认值：不执行采样。
    - sample_segments_count仅能和table_name、start_key和end_key字段配合使用。Range分区模式下支持全表采样和范围采样；Hash分区模式仅支持全表扫描。
    - 仅支持对Primary key进行采样，不支持本地/全局二级索引。
    - 返回的段列表仅包含主键，不包含键值；且段列表是编码后的数据 ，不可修改。
  --start_key
    optional    string    body    起始主键或索引键值。
    - 默认空，表示从头遍历，左闭。
    > 分页返回时，该值使用上次响应返回的cursor_key。
```

## 请求示例

1. 执行 `hcloud KVS ScanKv --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KVS ScanKv --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_key": "value",
    "filter_expression": {
      "composed_expression": {
        "expressions": [
          {
            "multi_field_expression": {
              "expressions": [
                {
                  "field": "value",
                  "func": "value",
                  "value": "value",
                  "value_array": [
                    {}
                  ]
                }
              ],
              "logic": "value"
            },
            "single_field_expression": {
              "field": "value",
              "func": "value",
              "value": "value",
              "value_array": [
                {}
              ]
            }
          }
        ],
        "logic": "value"
      },
      "multi_field_expression": {
        "expressions": [
          {
            "field": "value",
            "func": "value",
            "value": "value",
            "value_array": [
              {}
            ]
          }
        ],
        "logic": "value"
      },
      "single_field_expression": {
        "field": "value",
        "func": "value",
        "value": "value",
        "value_array": [
          {}
        ]
      },
      "single_kv_expression": {
        "func": "value"
      }
    },
    "hint_index_name": "value",
    "limit": 1,
    "projection_fields": [
      {}
    ],
    "return_count_only": true,
    "sample_segments_count": 1,
    "start_key": "value",
    "table_name": "value"
  },
  "query": {
    "store_name": "value"
  }
}
```

```bash
hcloud KVS ScanKv --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  returned_count
    integer    返回的文档数量，为0不表示结束。
    > 如果filtered_count超过500仍无匹配，则返回0。
  filtered_count
    integer    被过滤掉的文档数量。
  cursor_key
    string    下次请求时的start_key，该值为空时，表示指定范围或者指定filter条件所有kv已经返回。
  returned_kv_items.[N].kv_doc
    string    对kv_doc有效。
  returned_segment_items.[N].segment_min_key
    string    采样段区间起始值。
  returned_segment_items.[N].segment_max_key
    string    采样段区间终止值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "filtered_count": 0,
  "returned_count": 1,
  "returned_kv_items": [
    {
      "kv_doc": {
        "filename": "test_file_2",
        "otherKey": "otherValue",
        "owner": "user_2"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
