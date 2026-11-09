# ListSubNetworkInterfacesByTags

使用标签过滤，查询辅助弹性网卡实例列表。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/sub-network-interfaces/resource-instances/filter`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    **参数解释**：
    查询记录数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1-1000
    **默认取值**：
    1000
  --offset
    optional    integer    query    **参数解释**：
    索引位置，从第一条数据偏移offset条数据后开始查询。
    **约束限制**：
    必须为数字，不能为负数。
    **取值范围**：
    不涉及。
    **默认取值**：
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
  --matches.[N].key
    optional    string    body    键。当前仅限定为resource_name
  --matches.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符.
  --not_tags.[N].key
    optional    string    body    功能说明：标签键
    约束：key不能为空
  --not_tags.[N].values.[N]
    optional    array<string>    body    功能描述：标签值列表。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  --not_tags_any.[N].key
    optional    string    body    功能说明：标签键
    约束：key不能为空
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    功能描述：标签值列表。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  --sys_tags.[N].key
    optional    string    body    功能说明：标签键
    约束：key不能为空
  --sys_tags.[N].values.[N]
    optional    array<string>    body    功能描述：标签值列表。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  --tags.[N].key
    optional    string    body    功能说明：标签键
    约束：key不能为空
  --tags.[N].values.[N]
    optional    array<string>    body    功能描述：标签值列表。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  --tags_any.[N].key
    optional    string    body    功能说明：标签键
    约束：key不能为空
  --tags_any.[N].values.[N]
    optional    array<string>    body    功能描述：标签值列表。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，
    该字段为true时查询所有不带标签的资源，此时忽略 “tags”、“tags_any”、“not_tags”、“not_tags_any”字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC ListSubNetworkInterfacesByTags/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListSubNetworkInterfacesByTags/v3 --skeleton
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
    "sys_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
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
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC ListSubNetworkInterfacesByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID
  resources.[N].resource_detail
    string    资源详情。 资源对象，用于扩展。默认为空
  resources.[N].resource_name
    string    资源名称，资源没有名称时默认为空字符串.
  resources.[N].tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  resources.[N].tags.[N].value
    string    功能说明：标签值
  resources.[N].sys_tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  resources.[N].sys_tags.[N].value
    string    功能说明：标签值
  total_count
    integer    资源数量
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "d31cb32ca06f3c1a294fa24e6cbc5a56",
  "resources": [
    {
      "resource_detail": "",
      "resource_id": "41b70477-917b-5a1d-1e96-5f10d430bb31",
      "resource_name": "",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
