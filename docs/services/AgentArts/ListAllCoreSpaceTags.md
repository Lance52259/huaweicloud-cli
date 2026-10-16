# ListAllCoreSpaceTags

该接口用于查询本账号下所有记忆库资源的标签列表。
**适用场景：**
查询账号下所有记忆库资源的标签列表。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/memory-space/tags`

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
```

## 请求示例

```bash
hcloud AgentArts ListAllCoreSpaceTags --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：**
    总记录数。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-20
    **默认取值：**
    不涉及。
  tags.[N].key
    string    **参数解释：** 
    标签键。
    **约束限制：**
    不涉及。
    **取值范围：** 
    长度1-128字符。
    每个值最大长度255个unicode字符。最大长度128个unicode字符。key不能为空。key不能为空或者空字符串，不能为空格。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
  tags.[N].values.[N]
    array<string>    **参数解释：** 
    标签值。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-20个。
    每个值最大长度255个unicode字符。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "string",
      "values": [
        "string"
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
