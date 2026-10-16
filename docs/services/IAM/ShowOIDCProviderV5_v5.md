# ShowOIDCProviderV5

该接口可以用于查询 OpenID Connect (OIDC) 的身份提供商 (IdP) 详情。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/oidc-providers/{{provider_id}}`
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
hcloud IAM ShowOIDCProviderV5/v5 --cli-profile=profileName --provider_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  oidc_provider
    object    **参数解释**：
    OIDC 提供商。
    
    **取值范围**：
    不涉及。
  oidc_provider.client_ids
    array    **参数解释**：
    客户端 ID 列表。
    
    **取值范围**：
    数组长度在 1 到 100 之间；数组元素为字符串，长度在 1 到 255 之间。
  oidc_provider.created_at
    string    **参数解释**：
    提供商创建时间。
    
    **取值范围**：
    不涉及
  oidc_provider.description
    string    **参数解释**：
    身份提供商描述。
    
    **取值范围**：
    字符串长度不超过 255，并且不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\"、"$"、"^"和"*"。
  oidc_provider.name
    string    **参数解释**：
    OIDC 身份提供商的名称。
    
    **取值范围**：
    字符串长度在 1 到 64 之间，并且只能包含：字母、数字、下划线（_）、中划线（-）。
  oidc_provider.provider_id
    string    **参数解释**：
    OIDC 身份提供商的 ID。
    
    **取值范围**：
    字符串长度在 1 到 64 之间，并且只能包含：字母、数字、中划线（-）。
  oidc_provider.tags
    array    **参数解释**：
    自定义标签列表。
    
    **取值范围**：
    数组长度不涉及。
  oidc_provider.tags.tag_key
    string    **参数解释**：
    标签键。
    
    **取值范围**：
    字符串长度在 1 到 64 之间，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号；首尾不能包含空格，且不能以"_sys_"开头。
  oidc_provider.tags.tag_value
    string    **参数解释**：
    标签值。
    
    **取值范围**：
    字符串长度在 0 到 128 之间，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号，可以为空字符串。
  oidc_provider.thumbprints
    array    **参数解释**：
    OIDC 身份提供商的服务器证书指纹列表。
    
    **取值范围**：
    数组长度在 1 到 5 之间；数组元素为长度为 64 的字符串，并且只能包含字母、数字。
  oidc_provider.url
    string    **参数解释**：
    OIDC 身份提供商的 URL。
    
    **取值范围**：
    字符串长度在 1 到 255 之间。
  oidc_provider.urn
    string    **参数解释**：
    统一资源名称。
    
    **取值范围**：
    字符串长度在 16 到 1500 之间，并且只能包含：字母、数字、字符"/"、"="、"_"、":"、"-"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "oidc_provider": {
    "client_ids": [
      "string"
    ],
    "created_at": "string",
    "description": "string",
    "name": "string",
    "provider_id": "string",
    "tags": [
      {
        "tag_key": "string",
        "tag_value": "string"
      }
    ],
    "thumbprints": [
      "string"
    ],
    "url": "string",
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
