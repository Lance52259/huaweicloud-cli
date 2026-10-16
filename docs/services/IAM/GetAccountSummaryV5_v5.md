# GetAccountSummaryV5

该接口可以用于获取此账号中IAM实体使用情况和IAM配额的摘要信息。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/account-summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IAM GetAccountSummaryV5/v5 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agencies": 50,
  "agencies_quota": 50,
  "attached_policies_per_agency_quota": 10,
  "attached_policies_per_group_quota": 10,
  "attached_policies_per_user_quota": 10,
  "groups": 34,
  "groups_quota": 500,
  "oidc_provider": 10,
  "oidc_provider_quota": 100,
  "policies": 133,
  "policies_quota": 1500,
  "policy_size_quota": 6144,
  "root_user_mfa_enabled": 0,
  "saml_provider": 10,
  "saml_provider_quota": 100,
  "users": 135,
  "users_quota": 500,
  "versions_per_policy_quota": 5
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
