# ShowSAMLProviderV5

该接口可以用于查询 SAML 2.0 的身份提供商 (IdP) 详情。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/saml-providers/{{provider_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --provider_id
    required    string    path    提供商ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
```

## 请求示例

```bash
hcloud IAM ShowSAMLProviderV5/v5 --cli-profile=profileName --provider_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  saml_provider
    object    **参数解释**：
    SAML 提供商。
    
    **取值范围**：
    不涉及。
  saml_provider.assertion_encryption_mode
    string    **参数解释**：
    指定 SAML 身份提供商的加密设置。
    
    **取值范围**：
    取值范围为[Required,Allowed]。
  saml_provider.created_at
    string    **参数解释**：
    SAML 身份提供商创建时间。
    
    **取值范围**：
    不涉及。
  saml_provider.description
    string    **参数解释**：
    身份提供商描述。
    
    **取值范围**：
    字符串长度在 0 到 255 之间，不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\"、"$"、"^"和"*"的字符串。
  saml_provider.expires_at
    string    **参数解释**：
    SAML 身份提供商过期时间。
    
    **取值范围**：
    不涉及。
  saml_provider.name
    string    **参数解释**：
    SAML 身份提供商的名称。
    
    **取值范围**：
    字符串长度在 1 到 64 之间，并且只能包含：字母、数字、下划线（_）、中划线（-）。
  saml_provider.private_keys
    array    **参数解释**：
    解密 SAML 断言的私钥。
    
    **取值范围**：
    不涉及。
  saml_provider.private_keys.key_id
    string    **参数解释**：
    解密 SAML 断言私钥的 ID。
    
    **取值范围**：
    不涉及。
  saml_provider.private_keys.timestamp
    string    **参数解释**：
    上传解密 SAML 断言私钥的时间，符合 ISO 8601 格式。
    
    **取值范围**：
    不涉及。
  saml_provider.provider_id
    string    **参数解释**：
    SAML 身份提供商的ID。
    
    **取值范围**：
    字符串长度在 1 到 64 之间，并且只能包含：字母、数字、中划线（-）。
  saml_provider.saml_metadata_document
    string    **参数解释**：
    支持 SAML 2.0 的身份提供商 (IdP) 的 XML 文档。
    
    **取值范围**：
    长度范围为[1000,512000]。
  saml_provider.tags
    array    **参数解释**：
    自定义标签列表。
    
    **取值范围**：
    数组长度不涉及。
  saml_provider.tags.tag_key
    string    **参数解释**：
    标签键。
    
    **取值范围**：
    字符串长度在 1 到 64 之间，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号；首尾不能包含空格，且不能以"_sys_"开头。
  saml_provider.tags.tag_value
    string    **参数解释**：
    标签值。
    
    **取值范围**：
    字符串长度在 0 到 128 之间，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号，可以为空字符串。
  saml_provider.urn
    string    **参数解释**：
    统一资源名称。
    
    **取值范围**：
    字符串长度在 16 到 1500 之间，可以包含：字母、数字、斜杠（/）、等号（=）、下划线（_）、冒号（:）、中划线（-）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "saml_provider": {
    "assertion_encryption_mode": "Required",
    "created_at": "string",
    "description": "string",
    "expires_at": "string",
    "name": "string",
    "private_keys": [
      {
        "key_id": "string",
        "timestamp": "string"
      }
    ],
    "provider_id": "string",
    "saml_metadata_document": "string",
    "tags": [
      {
        "tag_key": "string",
        "tag_value": "string"
      }
    ],
    "urn": "string"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
