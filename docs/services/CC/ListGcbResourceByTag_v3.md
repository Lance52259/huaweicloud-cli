# ListGcbResourceByTag

查询账户全域互联带宽资源实例列表

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/gcb/resource-instances/filter`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    查询记录数。
  --offset
    optional    integer    query    索引位置，偏移量。
  --matches.[N].key
    optional    string    body    键。第一期限定为resource_name,后续扩展。
  --matches.[N].value
    optional    string    body    值。
  --not_tags.[N].key
    optional    string    body    键。
  --not_tags.[N].values.[N]
    optional    array<string>    body    值列表。
  --not_tags_any.[N].key
    optional    string    body    键。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
  --request_id
    optional    string    body    请求ID。
  --tags.[N].key
    optional    string    body    键。
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。
  --tags_any.[N].key
    optional    string    body    键。
  --tags_any.[N].values.[N]
    optional    array<string>    body    值列表。
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略 “tags”、“tags_any”、“not_tags”、“not_tags_any”字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListGcbResourceByTag/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListGcbResourceByTag/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "not_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "request_id": "d6bf8eeb1f2b6e503e88f3dc3024c7e7",
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListGcbResourceByTag/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID。
  resources.[N].tags.[N].key
    string    标签键，最大长度128个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  resources.[N].tags.[N].value
    string    标签值，最大长度255个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  resources.[N].resource_name
    string    资源名称，资源没有名称时默认为空字符串。
  total_count
    integer    总记录数。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "e3371202-7e85-4c16-bb4b-4e3c092734f7",
  "resources": [
    {
      "resource_id": "cb9d7ead-834a-4275-93e1-217f79df9dc1",
      "resource_name": "test",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
