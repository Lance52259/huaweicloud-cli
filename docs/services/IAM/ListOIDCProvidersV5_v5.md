# ListOIDCProvidersV5

该接口可以用于查询所有 OpenID Connect (OIDC) 的身份提供商 (IdP) 列表。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/oidc-providers`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    每页显示的条目数量，范围为1到200条，默认为100条。
  --marker
    optional    string    query    分页标记，长度为4到400个字符，只包含字母、数字、"+"、"/"、"="、"-"和"_"的字符串。
```

## 请求示例

```bash
hcloud IAM ListOIDCProvidersV5/v5 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  oidc_providers
    array    **参数解释**：
    OIDC 提供商列表。
    
    **取值范围**：
    不涉及。
  oidc_providers.client_ids
    array    **参数解释**：
    客户端 ID 列表。
    
    **取值范围**：
    数组长度在 1 到 100 之间；数组元素为字符串，长度在 1 到 255 之间。
  oidc_providers.created_at
    string    **参数解释**：
    提供商创建时间。
    
    **取值范围**：
    不涉及。
  oidc_providers.description
    string    **参数解释**：
    身份提供商描述。
    
    **取值范围**：
    字符串长度不超过 255，并且不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\"、"$"、"^"和"*"。
  oidc_providers.name
    string    **参数解释**：
    OIDC 身份提供商的名称。
    
    **取值范围**：
    字符串长度在 1 到 64 之间，并且只能包含：字母、数字、下划线（_）、中划线（-）。
  oidc_providers.provider_id
    string    **参数解释**：
    OIDC 身份提供商的 ID。
    
    **取值范围**：
    字符串长度在 1 到 64 之间，并且只能包含：字母、数字、中划线（-）。
  oidc_providers.thumbprints
    array    **参数解释**：
    OIDC 身份提供商的服务器证书指纹列表。
    
    **取值范围**：
    数组长度在 1 到 5 之间；数组元素为长度为 64 的字符串，并且只能包含字母、数字。
  oidc_providers.url
    string    **参数解释**：
    OIDC 身份提供商的 URL。
    
    **取值范围**：
    字符串长度在 1 到 255 之间。
  oidc_providers.urn
    string    **参数解释**：
    统一资源名称。
    
    **取值范围**：
    字符串长度在 16 到 1500 之间，并且只能包含：字母、数字、字符"/"、"="、"_"、":"、"-"。
  page_info
    object    **参数解释**：
    分页信息。
    
    **取值范围**：
    不涉及。
  page_info.current_count
    integer    **参数解释**：
    本页返回条目数量。
    
    **取值范围**：
    不涉及。
  page_info.next_marker
    string    **参数解释**：
    如果存在，则表示还有后续的条目未显示在当前返回体中。请使用该值作为下一次请求的分页标记参数以获得下一页信息。请反复调用该接口直至该字段不存在。
    
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "oidc_providers": [
    {
      "client_ids": [
        "string"
      ],
      "created_at": "string",
      "description": "string",
      "name": "string",
      "provider_id": "string",
      "thumbprints": [
        "string"
      ],
      "url": "string",
      "urn": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
