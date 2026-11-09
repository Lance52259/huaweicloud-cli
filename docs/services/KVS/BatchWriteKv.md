# BatchWriteKv

批量写请求，其中可以携带一或多个表的不同kv的写操作，上传kv/删除kv。

- 云服务：KVS（KVS）
- 接口版本：v1
- 请求方式：`POST /v1/batch-write-kv`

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
  --table_opers.[N].table_name
    required    string    body    表名，仓内唯一。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
  --table_opers.[N].kv_opers.[N].delete_kv.oper_id
    optional    integer    body    请求内的操作编码，未成功的操作返回该标识。
  --table_opers.[N].kv_opers.[N].delete_kv.primary_key
    optional    string    body    用户自定义的主键名及值。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].field
    optional    string    body    条件字段。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.composed_expression.expressions.[N].multi_field_expression.logic
    optional    string    body    多字段条件，多个相同优先级的单字段条件。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.composed_expression.expressions.[N].single_field_expression.field
    optional    string    body    条件字段。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.composed_expression.expressions.[N].single_field_expression.func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.composed_expression.expressions.[N].single_field_expression.value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.composed_expression.expressions.[N].single_field_expression.value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.composed_expression.logic
    optional    string    body    逻辑关系，取值如"$and", "$or", "$nor"。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.multi_field_expression.expressions.[N].field
    optional    string    body    条件字段。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.multi_field_expression.expressions.[N].func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.multi_field_expression.expressions.[N].value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.multi_field_expression.expressions.[N].value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.multi_field_expression.logic
    optional    string    body    多字段条件，多个相同优先级的单字段条件。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.single_field_expression.field
    optional    string    body    条件字段。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.single_field_expression.func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.single_field_expression.value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.single_field_expression.value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --table_opers.[N].kv_opers.[N].put_kv.condition_expression.single_kv_expression.func
    optional    string    body    取值："is_doc", "is_blob", "is_exist", "not_exist"。
  --table_opers.[N].kv_opers.[N].put_kv.kv_blob.primary_key
    optional    string    body    用户自定义的主键名及值。
    > 内容字段：主键字段名和值，组合索引多个元素。
  --table_opers.[N].kv_opers.[N].put_kv.kv_blob.xattr
    optional    string    body    非结构化数据内容。
  --table_opers.[N].kv_opers.[N].put_kv.kv_blob.xblob
    optional    string    body    属性信息，最大2kb。
  --table_opers.[N].kv_opers.[N].put_kv.kv_doc
    optional    string    body    用户文档。
  --table_opers.[N].kv_opers.[N].put_kv.oper_id
    optional    integer    body    请求内的操作编码，未成功的操作返回该标识。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].field
    optional    string    body    条件字段。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.composed_expression.expressions.[N].multi_field_expression.expressions.[N].value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.composed_expression.expressions.[N].multi_field_expression.logic
    optional    string    body    多字段条件，多个相同优先级的单字段条件。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.composed_expression.expressions.[N].single_field_expression.field
    optional    string    body    条件字段。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.composed_expression.expressions.[N].single_field_expression.func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.composed_expression.expressions.[N].single_field_expression.value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.composed_expression.expressions.[N].single_field_expression.value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.composed_expression.logic
    optional    string    body    逻辑关系，取值如"$and", "$or", "$nor"。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.multi_field_expression.expressions.[N].field
    optional    string    body    条件字段。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.multi_field_expression.expressions.[N].func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.multi_field_expression.expressions.[N].value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.multi_field_expression.expressions.[N].value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.multi_field_expression.logic
    optional    string    body    多字段条件，多个相同优先级的单字段条件。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.single_field_expression.field
    optional    string    body    条件字段。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.single_field_expression.func
    optional    string    body    条件函数，取值如"$gt", $lt","$gte", $lte" "$eq", "$ne", "$prefix", "$exists"。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.single_field_expression.value
    optional    string    body    value和value_array二选一。
    - value条件值，适用于除"$in", "$nin"外的func。
    - 字段名无意义，可以传空，也可以传字段名。
    - $exists值为true/false。
    > $prefix操作只适用于string和binary类型。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.single_field_expression.value_array.[N]
    optional    array<string>    body    "value"和"value_array"二选一。
    - "value_array" 条件值列表, 值用于"$in", "$nin"。
  --table_opers.[N].kv_opers.[N].update_kv.condition_expression.single_kv_expression.func
    optional    string    body    取值："is_doc", "is_blob", "is_exist", "not_exist"。
  --table_opers.[N].kv_opers.[N].update_kv.oper_id
    optional    integer    body    请求内的操作编码，未成功的操作返回该标识。
  --table_opers.[N].kv_opers.[N].update_kv.primary_key
    optional    string    body    用户自定义的主键名及值。
  --table_opers.[N].kv_opers.[N].update_kv.update_fields.add
    optional    string    body    对1个或多个字段做加法运算，并更新为运算后的值。
  --table_opers.[N].kv_opers.[N].update_kv.update_fields.delete
    optional    string    body    从数组中删除某个元素
    > 非数组返回失败。
  --table_opers.[N].kv_opers.[N].update_kv.update_fields.insert
    optional    string    body    插入元素到数组中
    > 非数组返回失败。
  --table_opers.[N].kv_opers.[N].update_kv.update_fields.rmv.[N]
    optional    array<string>    body    删除1个或多个字段。
    - 数组元素为待删除字段名。
  --table_opers.[N].kv_opers.[N].update_kv.update_fields.set
    optional    string    body    新增或覆盖更新1个或多个字段的值。
    > 禁止修改sortkey的字段。
  --table_opers.[N].kv_opers.[N].update_kv.update_fields.update_blob.blob_data
    optional    string    body    二进制内容。
  --table_opers.[N].kv_opers.[N].update_kv.update_fields.update_blob.len
    optional    integer    body    更新内容长度。
  --table_opers.[N].kv_opers.[N].update_kv.update_fields.update_blob.offset
    optional    integer    body    value部分的偏移位置。
    > - 超过value当前size无效
    > - "offset"与"len"与"blob_data" 要么都带，要么都不带。
  --table_opers.[N].kv_opers.[N].update_kv.update_fields.update_blob.xattr
    optional    string    body    属性信息。
  --table_opers.[N].kv_opers.[N].update_kv.update_fields.upsert
    optional    string    body    文档不存在时，插入该完整文档。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KVS BatchWriteKv --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KVS BatchWriteKv --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "table_opers": [
      {
        "kv_opers": [
          {
            "delete_kv": {
              "oper_id": 0,
              "primary_key": "string"
            },
            "put_kv": {
              "condition_expression": {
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
              "kv_blob": {
                "primary_key": "string",
                "xattr": "string",
                "xblob": "string"
              },
              "kv_doc": "string",
              "oper_id": 0
            },
            "update_kv": {
              "condition_expression": {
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
              "oper_id": 0,
              "primary_key": "string",
              "update_fields": {
                "add": "string",
                "delete": "string",
                "insert": "string",
                "rmv": [
                  {}
                ],
                "set": "string",
                "update_blob": {
                  "blob_data": "string",
                  "len": 0,
                  "offset": 0,
                  "xattr": "string"
                },
                "upsert": "string"
              }
            }
          }
        ],
        "table_name": "string"
      }
    ]
  },
  "query": {
    "store_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KVS BatchWriteKv --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  unprocessed_opers.[N].table_name
    string    表名，仓内唯一。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
  unprocessed_opers.[N].kv_oper_ids.put_kv_ids.[N]
    array<integer>    上传kv操作, "oper_id"数组。
    - 数组元素：请求内的操作编码，未成功的操作返回该标识。
  unprocessed_opers.[N].kv_oper_ids.delete_kv_ids.[N]
    array<integer>    请求内的操作编码，未成功的操作返回该标识。 - 数组元素：请求内的操作编码，未成功的操作返回该标识。
  unprocessed_opers.[N].kv_oper_ids.update_kv_ids.[N]
    array<integer>    请求内的操作编码，未成功的操作返回该标识。 - 数组元素：请求内的操作编码，未成功的操作返回该标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "unprocessed_opers": [
    {
      "kv_oper_ids": {
        "delete_kv_ids": [
          0
        ],
        "put_kv_ids": [
          0
        ],
        "update_kv_ids": [
          0
        ]
      },
      "table_name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
