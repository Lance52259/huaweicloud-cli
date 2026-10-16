# ListCoreSpaceByTags

该接口用于根据标签过滤条件查询智能体记忆库的资源列表。
**适用场景：**
根据标签条件查找对应的智能体记忆库资源。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/memory-space/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    查询记录数。
    **约束限制：**
    必须为正整数。
    **取值范围：**
    1-100。
    **默认取值：**
    100。
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
  --matches.[N].key
    optional    string    body    **参数解释：** 
    标签键。
    **约束限制：**
    不涉及。
    **取值范围：**
    最大长度128个unicode字符。key不能为空。（搜索时不对此参数做字符集校验），key不能为空或者空字符串，不能为空格。
    **默认取值：**
    不涉及。
  --matches.[N].value
    optional    string    body    **参数解释：** 
    标签值。
    **约束限制：**
    不涉及。
    **取值范围：**
    每个值最大长度255个unicode字符。
    **默认取值：**
    不涉及。
  --not_tags.[N].key
    optional    string    body    **参数解释：** 
    标签键。
    **约束限制：**
    不涉及。
    **取值范围：** 
    长度1-128字符。
    每个值最大长度255个unicode字符。最大长度128个unicode字符。key不能为空。key不能为空或者空字符串，不能为空格。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
  --not_tags.[N].values.[N]
    optional    array<string>    body    **参数解释：** 
    标签值。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-20个。
    每个值最大长度255个unicode字符。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
  --not_tags_any.[N].key
    optional    string    body    **参数解释：** 
    标签键。
    **约束限制：**
    不涉及。
    **取值范围：** 
    长度1-128字符。
    每个值最大长度255个unicode字符。最大长度128个unicode字符。key不能为空。key不能为空或者空字符串，不能为空格。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    **参数解释：** 
    标签值。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-20个。
    每个值最大长度255个unicode字符。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释：** 
    标签键。
    **约束限制：**
    不涉及。
    **取值范围：** 
    长度1-128字符。
    每个值最大长度255个unicode字符。最大长度128个unicode字符。key不能为空。key不能为空或者空字符串，不能为空格。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
  --tags.[N].values.[N]
    optional    array<string>    body    **参数解释：** 
    标签值。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-20个。
    每个值最大长度255个unicode字符。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
  --tags_any.[N].key
    optional    string    body    **参数解释：** 
    标签键。
    **约束限制：**
    不涉及。
    **取值范围：** 
    长度1-128字符。
    每个值最大长度255个unicode字符。最大长度128个unicode字符。key不能为空。key不能为空或者空字符串，不能为空格。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
  --tags_any.[N].values.[N]
    optional    array<string>    body    **参数解释：** 
    标签值。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-20个。
    每个值最大长度255个unicode字符。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
  --without_any_tag
    optional    boolean    body    **参数解释：**
    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略 "tags"、"tags_any"、"not_tags"、"not_tags_any"字段。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true
    - false
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListCoreSpaceByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListCoreSpaceByTags --skeleton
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
hcloud AgentArts ListCoreSpaceByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：** 
    总记录数。
    **取值范围：**
    1-20。。
  resources.[N].resource_id
    string    **参数解释：**
    资源实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度1-64字符。
    **默认取值：**
    不涉及。
  resources.[N].resource_name
    string    **参数解释：**
    资源实例名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度1-128字符。
    **默认取值：**
    不涉及。
  resources.[N].tags.[N].key
    string    **参数解释：** 
    标签键。
    **约束限制：**
    不涉及。
    **取值范围：**
    最大长度128个unicode字符。key不能为空。（搜索时不对此参数做字符集校验），key不能为空或者空字符串，不能为空格。
    **默认取值：**
    不涉及。
  resources.[N].tags.[N].value
    string    **参数解释：** 
    标签值。
    **约束限制：**
    不涉及。
    **取值范围：**
    每个值最大长度255个unicode字符。
    **默认取值：**
    不涉及。
  resources.[N].resource_detail
    string    **参数解释：**
    资源详细信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度0-255字符。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": "string",
      "resource_id": "string",
      "resource_name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  ],
  "total_count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
