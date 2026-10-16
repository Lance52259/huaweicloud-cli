# ListGcbResourceByTag

查询账户全域互联带宽资源实例列表

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/gcb/resource-instances/filter`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CC ListGcbResourceByTag/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListGcbResourceByTag/v3 --skeleton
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
    "request_id": "value",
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
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CC ListGcbResourceByTag/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
