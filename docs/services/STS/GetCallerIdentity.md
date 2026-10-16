# GetCallerIdentity

获取调用者（用户，委托等）身份信息。

- 云服务：STS（STS）
- 接口版本：v1
- 请求方式：`GET /v5/caller-identity`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
