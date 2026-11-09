# GetAccountSummaryV5

该接口可以用于获取此账号中IAM实体使用情况和IAM配额的摘要信息。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/account-summary`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud IAM GetAccountSummaryV5/v5 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attached_policies_per_agency_quota
    integer    附加到委托或信任委托上的身份策略的最大数量。
  attached_policies_per_group_quota
    integer    附加到用户组上的身份策略的最大数量。
  attached_policies_per_user_quota
    integer    附加到IAM用户上的身份策略的最大数量。
  policies_quota
    integer    自定义身份策略的最大数量。
  policy_size_quota
    integer    身份策略及信任策略的策略文档的最大字符数，不包括空格。
  versions_per_policy_quota
    integer    自定义身份策略同一时刻保留的最大版本数量。
  policies
    integer    此账号中当前创建的自定义身份策略数量。
  agencies
    integer    此账号中当前创建的委托及信任委托的总数量。
  agencies_quota
    integer    此账号能够创建的委托及信任委托的总数上限。
  users
    integer    此账号当前创建的IAM用户数量，包括根用户。
  users_quota
    integer    此账号能够创建的IAM用户数上限，包括根用户。
  groups
    integer    此账号当前创建的用户组数量。
  groups_quota
    integer    此账号能够创建的用户组数上限。
  root_user_mfa_enabled
    integer    根用户绑定的已启用MFA的数量。
  oidc_provider
    integer    此账号当前创建的OIDC身份提供商数量。
  oidc_provider_quota
    integer    此账号当前创建的OIDC身份提供商数量上限。
  saml_provider
    integer    此账号当前创建的SAML身份提供商数量。
  saml_provider_quota
    integer    此账号当前创建的SAML身份提供商数量上限。
```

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
