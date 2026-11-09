# BatchGetKv

批量读请求，其中可以携带一或多个表的不同kv的查询操作。

- 云服务：KVS（KVS）
- 接口版本：v1
- 请求方式：`POST /v1/batch-get-kv`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --store_name
    optional    string    query    仓名
  --batch_get_kv_opers.[N].table_name
    required    string    body    表名，仓内唯一。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
  --batch_get_kv_opers.[N].get_kv_opers.[N].get_kv.oper_id
    optional    integer    body    请求内的操作编码，未成功的操作返回该标识。
  --batch_get_kv_opers.[N].get_kv_opers.[N].get_kv.primary_key
    optional    string    body    用户自定义的主键名及值。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KVS BatchGetKv --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KVS BatchGetKv --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "batch_get_kv_opers": [
      {
        "get_kv_opers": [
          {
            "get_kv": {
              "oper_id": 0,
              "primary_key": "string"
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
hcloud KVS BatchGetKv --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  exception_opers.[N].table_name
    string    表名，仓内唯一。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
  exception_opers.[N].unprocessed_opers.[N]
    array<integer>    未处理的操作列表。
    - 数组元素：未处理的操作标识。
  exception_opers.[N].failed_opers.[N].oper_id
    integer    失败的操作标识，1个或多个。
  exception_opers.[N].failed_opers.[N].status
    string    处理失败操作提示。
  returned_kv_items_of_all.[N].table_name
    string    表名，仓内唯一。
    - 长度：[3, 63]
    - 取值字符限制：[a-z0-9_-]+
  returned_kv_items_of_all.[N].returned_kv_items.[N].kv_doc
    string    对kv_doc有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "returned_kv_items_of_all": [
    {
      "returned_kv_items": {
        "blob_data": "binary_blob_data",
        "primary_key": {
          "filename": "test_file_3",
          "owner": "user_3"
        },
        "xattr": "binary_xattr_data"
      },
      "table_name": "test_table_1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
