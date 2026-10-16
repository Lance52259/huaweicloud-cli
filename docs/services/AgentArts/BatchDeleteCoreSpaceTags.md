# BatchDeleteCoreSpaceTags

该接口用于批量删除记忆库的资源标签。
**适用场景：**
为记忆库资源批量删除标签。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/memory-space/{{space_id}}/tags/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --space_id
    required    string    path    **参数解释：** 
    记忆库 ID，唯一标识一个记忆库，可以通过AgentArts智能体记忆库控制台或者记忆库查询接口获取。
    **约束限制：**
    仅支持字母、数字和中划线。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释：** 
    标签键。
    **约束限制**:
    不涉及。
    **取值范围：** 
    长度1-128字符。
    每个值最大长度255个unicode字符。最大长度128个unicode字符。key不能为空。key不能为空或者空字符串，不能为空格。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
  --tags.[N].value
    optional    string    body    **参数解释：** 
    标签值。
    **约束限制**:
    不涉及。
    **取值范围：** 
    长度0-255字符。
    每个值最大长度255个unicode字符。可用 UTF-8 格式表示的字母（包含中文、西班牙语、葡语等）、数字和空格，以及以下字符： _ . : / = + - @。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts BatchDeleteCoreSpaceTags --cli-profile=profileName --space_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
