# ListResourcesByTags

该接口用于使用标签过滤资源（通道等）。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/stream/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    操作标识(仅限于filter，count)
    
    - filter：分页查询
    - count：查询总条数，只需按照条件将总条数返回即可
  --limit
    optional    string    body    查询记录数(action为count时无此参数)如果action为filter默认为1000，limit最多为1000，不能为负数，最小值为1
  --matches
    optional    string    body    搜索字段，key为要匹配的字段，当前仅支持resource_name。value为匹配的值。此字段为固定字典值
  --not_tags.[N].key
    optional    string    body    键。
    
    - 不能为空。
    
    - 对于同一资源键值唯一。
    
    - 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --not_tags.[N].values.[N]
    optional    array<string>    body    标签值列表。
    
    如果values为空列表，则表示any_value。value之间为或的关系。
  --not_tags_any.[N].key
    optional    string    body    键。
    
    - 不能为空。
    
    - 对于同一资源键值唯一。
    
    - 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    标签值列表。
    
    如果values为空列表，则表示any_value。value之间为或的关系。
  --offset
    optional    string    body    索引位置, 从offset指定的下一条数据开始查询。 查询第一页数据时，不需要传入此参数，查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数(action为count时无此参数)如果action为filter默认为0，必须为数字，不能为负数
  --tags.[N].key
    optional    string    body    键。
    
    - 不能为空。
    
    - 对于同一资源键值唯一。
    
    - 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --tags.[N].values.[N]
    optional    array<string>    body    标签值列表。
    
    如果values为空列表，则表示any_value。value之间为或的关系。
  --tags_any.[N].key
    optional    string    body    键。
    
    - 不能为空。
    
    - 对于同一资源键值唯一。
    
    - 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  --tags_any.[N].values.[N]
    optional    array<string>    body    标签值列表。
    
    如果values为空列表，则表示any_value。value之间为或的关系。
```

## 请求示例

1. 执行 `hcloud DIS ListResourcesByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DIS ListResourcesByTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": "value",
    "matches": "value",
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
    "offset": "value",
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
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DIS ListResourcesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID。
  resources.[N].resource_name
    string    资源名称，没有默认为空字符串
  resources.[N].resource_detail.action
    string    标签列表，没有标签默认为空数组
  resources.[N].tags.[N].key
    string    键。
    
    - 不能为空。
    
    - 对于同一资源键值唯一。
    
    - 字符集：A-Z，a-z ， 0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  resources.[N].tags.[N].value
    string    值。
    
    - 长度不超过43个字符。
    
    - 字符集：A-Z，a-z ， 0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
    
    - 只能包含数字、字母、中划线“-”、下划线“_”。
  total_count
    integer    资源数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resouece1",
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
