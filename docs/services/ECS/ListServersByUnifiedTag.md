# ListServersByUnifiedTag

使用标签过滤弹性云服务器，并返回云服务器使用的所有标签。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/servers/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    操作标识，包括filter和count两种。
    
    - filter：表示按标签过滤弹性云服务器，返回符合条件的云服务器列表。此时，为分页查询。
    - count：表示按标签搜索弹性云服务器，返回符合条件的云服务器个数。
  --limit
    optional    string    body    查询返回的云服务器数量限制，最多为1000，不能为负数。
    
    - 如果action的值为count，此参数无效。
    - 如果action的值为filter，limit默认为1000。
  --matches.[N].key
    optional    string    body    键，表示要匹配的字段。
    
    当前key的参数值只能取“resource_name”，此时value的参数值为云服务器名称。
    
    - key不能重复，value为匹配的值。
    
    - 此字段为固定字典值。
    
    - 不允许为空字符串。
  --matches.[N].value
    optional    string    body    值。
    
    当前key的参数值只能取“resource_name”，此时value的参数值为云服务器名称。
    
    - 每个值最大长度255个unicode字符。
    
    - 不可以为空。
  --not_tags.[N].key
    optional    string    body    键。
    
    - 最大长度127个unicode字符。
    
    - key不能为空。
  --not_tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    - 最多10个value。
    
    - value不允许重复。
    
    - 每个值最大长度255个unicode字符。
    
    - 如果values为空则表示any_value。
    
    - value之间为或的关系。
  --offset
    optional    string    body    索引位置，从offset指定的下一条数据开始查询。必须为数字，不能为负数。
    
    查询第一页数据时，不需要传入此参数。查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数。
    
    - 如果action的值为count，此参数无效。
    - 如果action的值为filter，offset默认为0。
  --tags.[N].key
    optional    string    body    键。
    
    - 最大长度127个unicode字符。
    
    - key不能为空。
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。
    
    - 最多10个value。
    
    - value不允许重复。
    
    - 每个值最大长度255个unicode字符。
    
    - 如果values为空则表示any_value。
    
    - value之间为或的关系。
```

## 请求示例

1. 执行 `hcloud ECS ListServersByUnifiedTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ListServersByUnifiedTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": "value",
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
    "offset": "value",
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ECS ListServersByUnifiedTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    云服务器ID。
  resources.[N].resource_detail
    string    云服务器详情，对象。
  resources.[N].tags.[N].key
    string    键。
    
    - 不能为空。
    
    - 对于同一资源键值唯一。
    
    - 长度不超过36个字符。
    
    - 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  resources.[N].tags.[N].value
    string    值。
    
    - 长度不超过43个字符。
    
    - 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
    
    - 只能包含数字、字母、中划线“-”、下划线“_”。
  resources.[N].resource_name
    string    资源名称，即弹性云服务器名称。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "ecs_test",
      "tags": [
        {
          "key": "key1",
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
