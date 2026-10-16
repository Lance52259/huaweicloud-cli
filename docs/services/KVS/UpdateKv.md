# UpdateKv

指定表，指定主键，指定更新文档的部分内容，如果是自描述文档，指定字段名；如果是二进制文档，指定偏移位置和长度；允许指定条件执行。

- 云服务：KVS（KVS）
- 接口版本：v1
- 请求方式：`POST /v1/update-kv`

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
  --primary_key
    required    string    body    用户自定义的主键名及值。
    > 内容字段：主键字段名和值，组合索引多个元素。
  --table_name
    required    string    body    表名，仓内唯一。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
  --condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].field
    optional    string    body    条件字段。
  --condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --condition_expression.composed_expression.expressions.[N].multi_field_expression.logic
    optional    string    body    多字段条件，多个相同优先级的单字段条件。
  --condition_expression.composed_expression.expressions.[N].single_field_expression.field
    optional    string    body    条件字段。
  --condition_expression.composed_expression.expressions.[N].single_field_expression.func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --condition_expression.composed_expression.expressions.[N].single_field_expression.value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --condition_expression.composed_expression.expressions.[N].single_field_expression.value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --condition_expression.composed_expression.logic
    optional    string    body    逻辑关系，取值如"$and", "$or", "$nor"。
  --condition_expression.multi_field_expression.expressions.[N].field
    optional    string    body    条件字段。
  --condition_expression.multi_field_expression.expressions.[N].func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --condition_expression.multi_field_expression.expressions.[N].value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --condition_expression.multi_field_expression.expressions.[N].value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --condition_expression.multi_field_expression.logic
    optional    string    body    多字段条件，多个相同优先级的单字段条件。
  --condition_expression.single_field_expression.field
    optional    string    body    条件字段。
  --condition_expression.single_field_expression.func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --condition_expression.single_field_expression.value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --condition_expression.single_field_expression.value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --condition_expression.single_kv_expression.func
    optional    string    body    取值："is_doc", "is_blob", "is_exist", "not_exist"。
  --update_fields.add
    optional    string    body    对1个或多个字段做加法运算，并更新为运算后的值。
  --update_fields.delete
    optional    string    body    从数组中删除某个元素
    > 非数组返回失败。
  --update_fields.insert
    optional    string    body    插入元素到数组中
    > 非数组返回失败。
  --update_fields.rmv.[N]
    optional    array<string>    body    删除1个或多个字段。
    - 数组元素为待删除字段名。
  --update_fields.set
    optional    string    body    新增或覆盖更新1个或多个字段的值。
    > 禁止修改sortkey的字段。
  --update_fields.update_blob.blob_data
    optional    string    body    二进制内容。
  --update_fields.update_blob.len
    optional    integer    body    更新内容长度。
  --update_fields.update_blob.offset
    optional    integer    body    value部分的偏移位置。
    > - 超过value当前size无效
    > - "offset"与"len"与"blob_data" 要么都带，要么都不带。
  --update_fields.update_blob.xattr
    optional    string    body    属性信息。
  --update_fields.upsert
    optional    string    body    文档不存在时，插入该完整文档。
```

## 请求示例

1. 执行 `hcloud KVS UpdateKv --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KVS UpdateKv --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "condition_expression": {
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
    "primary_key": "value",
    "table_name": "value",
    "update_fields": {
      "add": "value",
      "delete": "value",
      "insert": "value",
      "rmv": [
        {}
      ],
      "set": "value",
      "update_blob": {
        "blob_data": "value",
        "len": 1,
        "offset": 1,
        "xattr": "value"
      },
      "upsert": "value"
    }
  },
  "query": {
    "store_name": "value"
  }
}
```

```bash
hcloud KVS UpdateKv --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "KVS.00000001",
  "error_msg": "系统遇到内部错误，请重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
