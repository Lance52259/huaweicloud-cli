# ShowCoreSpaceNumsByTags

该接口用于根据标签过滤条件查询记忆库的资源数量。
**适用场景：**
根据标签条件查找对应的记忆库的资源数量。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/memory-space/resource-instances/count`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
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

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts ShowCoreSpaceNumsByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ShowCoreSpaceNumsByTags --skeleton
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
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts ShowCoreSpaceNumsByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：** 
    总记录数。
    **取值范围：** 
    1-20
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
