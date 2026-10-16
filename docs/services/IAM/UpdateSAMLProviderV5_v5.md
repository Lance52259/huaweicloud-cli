# UpdateSAMLProviderV5

该接口可以用于更新现有 SAML 提供商的元数据文档、SAML 加密设置以及私钥。要轮换私钥，请在单独的请求中先添加新的私钥，然后移除旧的私钥。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/saml-providers/{{provider_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --provider_id
    required    string    path    提供商ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  --add_private_key
    optional    string    body    **参数解释**：
    添加解密 SAML 断言的私钥，必须是一个 PEM 格式的 RSA 私钥。在接收到加密的 SAML 断言时，IAM 会基于 RSA-OAEP 算法使用该私钥解密得到用于加密 SAML 断言的对称密钥，然后再基于 AES-GCM 或 AES-CBC 加密算法使用对称密钥解密出 SAML 断言明文。
    
    **约束限制**：
    长度范围为[1,16384]。
    
    **取值范围**：
    字符串必须由 1 个或多个字符组成，这些字符可以是：空格、可见 ASCII 字符、Latin-1 扩展字符、Tab、换行、回车。
    
    **默认取值**：
    不涉及。
  --assertion_encryption_mode
    optional    string    body    **参数解释**：
    指定 SAML 提供商的加密设置。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    取值范围为[Required,Allowed]。
    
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
  --remove_private_key
    optional    string    body    **参数解释**：
    解密 SAML 断言私钥的 ID。
    
    **约束限制**：
    长度范围为[22,64]。
    
    **取值范围**：
    字符串只能包含大写字母和数字。
    
    **默认取值**：
    不涉及。
  --saml_metadata_document
    optional    string    body    **参数解释**：
    由支持 SAML 2.0 的身份提供商 (IdP) 生成的 XML 文档。该文档包含颁发者的名称、过期信息，以及可用于验证从 IdP 接收到的 SAML 身份验证响应（断言）的密钥。
    
    **约束限制**：
    长度范围为[1000,512000]。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud IAM UpdateSAMLProviderV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateSAMLProviderV5/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "add_private_key": "value",
    "assertion_encryption_mode": "value",
    "description": "value",
    "remove_private_key": "value",
    "saml_metadata_document": "value"
  },
  "path": {
    "provider_id": "value"
  }
}
```

```bash
hcloud IAM UpdateSAMLProviderV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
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
### 错误响应示例（HTTP 404）

```json
{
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
