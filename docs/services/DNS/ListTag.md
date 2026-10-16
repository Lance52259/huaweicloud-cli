# ListTag

使用标签查询资源实例

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{resource_type}}/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    **参数解释：**
    资源的类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - DNS-public_zone：公网域名
    - DNS-private_zone：内网域名
    - DNS-public_recordset：公网记录集
    - DNS-private_recordset：内网记录集
    - DNS-ptr_record：反向解析
    
    **默认取值：**
    不涉及。
  --action
    required    string    body    操作标识（区分大小写）。  取值范围：  filter：分页过滤查询 count：查询总条数
  --limit
    optional    integer    body    分页查询时配置每页返回的资源个数。  取值范围：1~1000  参数取值说明：  如果action为filter时，默认为1000。 如果action为count时，无此参数。
  --matches.[N].key
    optional    string    body    键。当前值限定为resource_name。
  --matches.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。
  --not_tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做校验)
  --not_tags.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符。&ast;为系统保留字符。如果里面的value是以&ast;开头时，表示按照&ast;后面的值全模糊匹配。如果values缺失，则表示匹配任意值。value之间为或的关系。
  --not_tags_any.[N].key
    optional    string    body    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做校验)
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符。&ast;为系统保留字符。如果里面的value是以&ast;开头时，表示按照&ast;后面的值全模糊匹配。如果values缺失，则表示匹配任意值。value之间为或的关系。
  --offset
    optional    integer    body    分页查询起始偏移量，表示从偏移量的下一个资源开始查询。  取值范围：0~2147483647  默认值为0。  参数取值说明： 查询第一页数据时，不需要传入此参数。 查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数。 如果action为filter时，默认为0，必须为数字，不能为负数。 如果action为count时，无此参数。
  --tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做校验)
  --tags.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符。&ast;为系统保留字符。如果里面的value是以&ast;开头时，表示按照&ast;后面的值全模糊匹配。如果values缺失，则表示匹配任意值。value之间为或的关系。
  --tags_any.[N].key
    optional    string    body    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做校验)
  --tags_any.[N].values.[N]
    optional    array<string>    body    值列表。每个值最大长度255个unicode字符。&ast;为系统保留字符。如果里面的value是以&ast;开头时，表示按照&ast;后面的值全模糊匹配。如果values缺失，则表示匹配任意值。value之间为或的关系。
```

## 请求示例

1. 执行 `hcloud DNS ListTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS ListTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": 1,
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
    "offset": 1,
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
    "project_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud DNS ListTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID
  resources.[N].resource_detail
    object    资源详情。资源对象，用于扩展，默认为空。
  resources.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    - 不能为空。
    - 对于同一资源键的取值唯一。
    - 长度不超过128个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
  resources.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    - 可以为空。
    - 长度不超过255个字符。
    - 取值可以包含任意语种字母、数字、空格，以及_ . : / = + - @特殊字符。
  resources.[N].resource_name
    string    资源名称，没有默认为空字符串
  total_count
    integer    资源总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "cdfs_cefs_wesas_12_dsad",
      "resource_name": "resource1",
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
