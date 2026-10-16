# CreateOIDCProviderV5

该接口可以用于创建一个支持 OpenID Connect (OIDC) 的身份提供商 (IdP)。
您通过此操作创建的 OIDC 提供商可用作信任委托的信任策略中的主体 (Principal)，用于在华为云和 OIDC 提供商之间建立信任关系。
您可以直接使用您的身份提供商去创建新的信任委托，要了解更多信息，请参阅 IAM 用户指南中的**身份提供商**章节。

当您创建 IAM OIDC 提供商时，您需要指定以下内容：
- 要信任的 OIDC 身份提供商的 URL。
- 客户端 ID 列表（也称为受众 Audiences），用于识别允许使用该 OIDC 提供商进行身份验证的应用程序。
- 附加到指定 IAM OIDC 提供商的标签列表。
- OIDC 身份提供商使用的一个或多个服务器证书的指纹列表。

**注意：**
IAM 使用我们的信任根证书颁发机构 (CAs) 库来验证 JSON Web Key Set (JWKS) 端点的 TLS 证书，从而确保与 OIDC 身份提供商 (IdPs) 的通信安全。如果您的 OIDC IdP 依赖于不是由这些受信任 CA 之一签名的证书，那么我们才会使用 IdP 配置中设置的指纹来确保通信安全。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`POST /v5/oidc-providers`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --client_ids.[N]
    required    array<string>    body    **参数解释**：
    客户端 ID 列表，客户端 ID 也称为受众 (Audiences)。您可以使用同一个提供商注册多个客户端 ID。
    
    **约束限制**：
    列表元素数量取值范围为[1,100]个，每个元素字符串长度取值范围为[1,255]。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --name
    required    string    body    **参数解释**：
    OIDC 提供商的名称。
    
    **约束限制**：
    字符串长度在 1 到 64 之间，并且只能包含：字母、数字、下划线（_）、中划线（-）。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --url
    required    string    body    **参数解释**：
    身份提供商的 URL。该 URL 必须以 https:// 开头，并且应与提供商的 OpenID Connect ID 令牌中的 iss (issuer) 声明相对应。根据 OIDC 标准，URL 允许包含路径组件，但不允许包含查询参数。通常，该 URL 仅由一个主机名组成，不包含端口号，例如 https://www.oidc.com 或 https://oidc.com。
    
    **约束限制**：
    长度范围为[1,255]。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    身份提供商描述。
    
    **约束限制**：
    长度范围为[0,255]。
    
    **取值范围**：
    不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\"、"$"、"^"和"*"的字符串。
    
    **默认取值**：
    不涉及。
  --thumbprints.[N]
    optional    array<string>    body    **参数解释**：
    OIDC 身份提供商的服务器证书指纹列表，列表中的指纹是 X.509 证书的十六进制编码的 SHA-1 哈希值，它始终是一个 64 个字符的字符串。通常，此列表只包含一个指纹，然而 IAM 允许您为一个 OIDC 提供商设置最多五个指纹，这使得您可以对身份提供商的证书进行安全轮转。此参数是可选的，如果未包含此参数，IAM 将检索并使用 OIDC 身份提供商服务器证书的顶层中间证书颁发机构 (CA) 指纹。有关获取 OIDC 提供商指纹的更多信息，请参阅 IAM 用户指南中的**获取 OIDC 提供商的指纹**。
    
    **约束限制**：
    列表元素数量取值范围为[0,5]个，每个元素字符串长度为64。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud IAM CreateOIDCProviderV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM CreateOIDCProviderV5/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "client_ids": [
      {}
    ],
    "description": "value",
    "name": "value",
    "thumbprints": [
      {}
    ],
    "url": "value"
  }
}
```

```bash
hcloud IAM CreateOIDCProviderV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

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
    "thumbprints": [
      "string"
    ],
    "url": "string",
    "urn": "string"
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
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
