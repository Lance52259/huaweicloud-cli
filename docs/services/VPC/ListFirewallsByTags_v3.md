# ListFirewallsByTags

使用标签过滤查询ACL实例。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/firewalls/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    功能说明：查询记录数
    取值范围：1-1000
    约束：默认为1000
  --offset
    optional    integer    query    功能说明：索引位置， 从第一条数据偏移offset条数据后开始查询
    约束：默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数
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

1. 执行 `hcloud VPC ListFirewallsByTags/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListFirewallsByTags/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "not_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "value",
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
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud VPC ListFirewallsByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
  "request_id": "2d9cef8c-4e17-40bc-9111-f3fc97b97294",
  "resources": [
    {
      "resource_detail": "",
      "resource_id": "55046c0b-f38e-4bc4-988a-06529b34a7db",
      "resource_name": "network_aclv3_test",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value2"
        }
      ]
    },
    {
      "resource_detail": "",
      "resource_id": "1828c600-793d-4570-987b-ac59f3ef0734",
      "resource_name": "network_aclv3_test",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key5",
          "value": "value5"
        }
      ]
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
