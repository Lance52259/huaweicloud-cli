# GetCallerIdentity

获取调用者（用户，委托等）身份信息。

- 云服务：STS（STS）
- 接口版本：v1
- 请求方式：`GET /v5/caller-identity`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    **参数解释**：
    临时安全凭证的security_token字段。
    
    **约束限制**：
    通过临时安全凭证调用接口时，需要提供“X-Security-Token”Http头。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud STS GetCallerIdentity --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  account_id
    string    **参数解释**：
    账号ID。
    
    **取值范围**：
    不涉及。
  principal_urn
    string    **参数解释**：
    主体URN。
    
    **取值范围**：
    不涉及。
  principal_id
    string    **参数解释**：
    主体ID。
    
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_id": "27680d67da6b47eb82d00a1a118be145",
  "principal_id": "user-id",
  "principal_urn": "iam::27680d67da6b47eb82d00a1a118be145:user:user-name"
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
