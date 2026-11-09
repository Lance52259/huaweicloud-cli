# CreateModelProxy

创建模型代理。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/core/model-proxy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agency_name
    required    string    body    **参数解释：**
    委托名称，用于指定模型代理使用的委托身份。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 1-64 个字符。
    **默认取值：**
    不涉及。
  --custom_model_provider_id
    required    string    body    **参数解释：**
    模型提供商ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --inbound_authorizer_type
    required    string    body    **参数解释：**
    入站认证类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `iam`: 使用 IAM 认证
    - `api_key`: 使用 API 密钥认证（必须携带 authorizer_configuration）
    **默认取值：**
    不涉及。
  --name
    required    string    body    **参数解释：**
    模型代理名称。
    **约束限制：**
    账户下模型代理名称唯一（不区分大小写）。
    **取值范围：**
    长度为 2-40 个字符，匹配以小写字母开头、以小写字母或数字结尾、中间可包含0到38个小写字母、数字或连字符的字符串，符合正则条件^[a-z][a-z0-9-]{0,38}[a-z0-9]$。
    **默认取值：**
    不涉及。
  --agent_gateway_id
    optional    string    body    **参数解释：**
    AgentGateway ID，关联底层 AgentGateway 实例。
    **约束限制：**
    不涉及。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    模型代理的详细描述。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为 0-1000 个字符。
    **默认取值：**
    不涉及。
  --inbound_authorizer_configuration.key_auth.api_keys.[N].api_key
    optional    string    body    API 密钥值。
  --inbound_authorizer_configuration.key_auth.api_keys.[N].api_key_name
    optional    string    body    API 密钥的资源名称。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键。
    **约束限制：**
    key不能为空或者空字符串，不能为空格。
    **取值范围：**
    最大长度128个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
    **默认取值：**
    不涉及。
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签值。
    **约束限制：**
    value可以为空字符串。
    **取值范围：**
    最大长度255个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts CreateModelProxy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateModelProxy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "my-agency",
    "agent_gateway_id": "b2fc0463-8b28-46c5-87ba-6267295ffc57",
    "custom_model_provider_id": "b2fc0463-8b28-46c5-87ba-6267295ffc57",
    "description": "string",
    "inbound_authorizer_configuration": {
      "key_auth": {
        "api_keys": [
          {
            "api_key": "string",
            "api_key_name": "string"
          }
        ]
      }
    },
    "inbound_authorizer_type": "iam",
    "name": "my-model-proxy",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts CreateModelProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  gateway_id
    string    **参数解释：**
    模型代理的唯一标识符。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  name
    string    **参数解释：**
    网关名称。
    **取值范围：**
    长度为 2-40 个字符，匹配以小写字母开头、以小写字母或数字结尾、中间可包含0到38个小写字母、数字或连字符的字符串，符合正则条件^[a-z][a-z0-9-]{0,38}[a-z0-9]$。
  description
    string    **参数解释：**
    网关的详细描述。
    **取值范围：**
    长度为 0-1000 个字符。
  endpoint_url
    string    **参数解释：**
    访问模型代理的 URL 端点。
    **取值范围：**
    长度为 1-512 个字符。
    - 示例：https://gateway-fo2ao8pg-beta1-gw-gu2geoldgz.cn-southwest-301.huaweicloud-agentarts.com
  inbound_authorizer_type
    string    **参数解释：**
    入站认证类型。
    **取值范围：**
    - `iam`: 使用 IAM 认证
    - `api_key`: 使用 API 密钥认证
  tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    最大长度128个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    最大长度255个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  created_at
    string    **参数解释：**
    模型代理创建时间戳。
    **取值范围：**
    遵循ISO 8601标准格式，例如：2022-11-09 16:37:24。
  updated_at
    string    **参数解释：**
    模型代理最后更新时间戳。
    **取值范围：**
    遵循ISO 8601标准格式，例如：2022-11-09 16:37:24。
  custom_model_provider_id
    string    **参数解释：**
    模型提供商ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": "2022-11-09 16:37:24",
  "custom_model_provider_id": "bbbc0463-8b28-46c5-87ba-6267295ffc57",
  "description": "我的模型代理",
  "endpoint_url": "https//example.com",
  "gateway_id": "aaac0463-8b28-46c5-87ba-6267295ffc57",
  "inbound_authorizer_type": "iam",
  "name": "my-gateway",
  "updated_at": "2022-11-09 16:37:24"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.02000001",
  "error_msg": "请求参数错误",
  "error_reason": "请求参数错误",
  "error_suggestion": "根据接口返回的具体原因修改请求参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.02000300",
  "error_msg": "认证信息无法识别",
  "error_reason": "认证信息无法识别",
  "error_suggestion": "使用正确的认证信息访问"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "IAM.0082",
      "error_msg": "权限不足，拒绝访问"
    }
  ],
  "encoded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "error_code": "AgentArts.02000200",
  "error_msg": "没有权限执行该操作",
  "error_reason": "没有权限执行该操作",
  "error_suggestion": "请检查权限是否配置正确"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "AgentArts.02000601",
  "error_msg": "模型代理名称重复",
  "error_reason": "模型代理名称重复",
  "error_suggestion": "请更换名称"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.02000400",
  "error_msg": "请求过于频繁，请稍后重试",
  "error_reason": "请求过于频繁，请稍后重试",
  "error_suggestion": "稍后重试"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.02000500",
  "error_msg": "服务连接超时",
  "error_reason": "服务连接超时",
  "error_suggestion": "请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
