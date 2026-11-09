# ShowFinding

检索有关指定结果的信息。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`GET /v5/analyzers/{{analyzer_id}}/findings/{{finding_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --analyzer_id
    required    string    path    分析器的唯一标识符。
  --finding_id
    required    string    path    访问分析结果的唯一标识符。
```

## 请求示例

```bash
hcloud IAMAccessAnalyzer ShowFinding --cli-profile=profileName --analyzer_id=value --finding_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  finding.action.[N]
    array<string>    允许外部主体使用的操作。
  finding.analyzed_at
    string    分析资源的时间。
  finding.condition.[N].key
    string    条件"键"的标识符或名称。
  finding.condition.[N].value
    string    条件"键"对应的"值"。
  finding.created_at
    string    生成访问分析结果的时间。
  finding.finding_details.[N].external_access_details.action.[N]
    array<string>    允许外部主体使用的操作。
  finding.finding_details.[N].external_access_details.condition.[N].key
    string    条件"键"的标识符或名称。
  finding.finding_details.[N].external_access_details.condition.[N].value
    string    条件"键"对应的"值"。
  finding.finding_details.[N].external_access_details.is_public
    boolean    表示生成访问分析结果的策略是否允许公共访问资源。
  finding.finding_details.[N].external_access_details.principal
    string    访问信任区内资源的外部主体。
  finding.finding_details.[N].external_access_details.principal.identifier
    string    主体身份的标识符。
  finding.finding_details.[N].external_access_details.principal.type
    string    主体身份的类型。
    - all_principal：所有主体
    - account：账号
    - all_user_in_account： 账号下所有用户
    - all_agency_in_account： 账号下所有委托
    - all_identity_provider_in_account：账号下所有身份提供商
    - specific_user：特定用户
    - specific_agency：特定委托
    - specific_group：特定用户组
    - specific_identity_provider：特定身份提供商
  finding.finding_details.[N].external_access_details.sources.[N]
    array<string>    访问分析结果的来源。
    - bucket_acl：桶ACL
    - bucket_policy：桶策略
  finding.finding_details.[N].privilege_escalation_details.actions.[N]
    array<string>    指定的待分析操作集合。
  finding.finding_details.[N].privilege_escalation_details.resource
    string    资源的唯一资源标识符。
  finding.finding_details.[N].privilege_escalation_details.principal
    string    访问信任区域内资源的主体。
  finding.finding_details.[N].privilege_escalation_details.principal.identifier
    string    主体身份的标识符。
  finding.finding_details.[N].privilege_escalation_details.principal.type
    string    主体身份的类型。
    - all_principal：所有主体
    - account：账号
    - all_user_in_account： 账号下所有用户
    - all_agency_in_account： 账号下所有委托
    - all_identity_provider_in_account：账号下所有身份提供商
    - specific_user：特定用户
    - specific_agency：特定委托
    - specific_group：特定用户组
    - specific_identity_provider：特定身份提供商
  finding.finding_details.[N].privilege_escalation_details.active_action
    string    能够通过提权访问路径触发的操作代表。
  finding.finding_details.[N].privilege_escalation_details.path.[N].principal
    string    访问信任区域内资源的主体。
  finding.finding_details.[N].privilege_escalation_details.path.[N].principal.identifier
    string    主体身份的标识符。
  finding.finding_details.[N].privilege_escalation_details.path.[N].principal.type
    string    主体身份的类型。
    - all_principal：所有主体
    - account：账号
    - all_user_in_account： 账号下所有用户
    - all_agency_in_account： 账号下所有委托
    - all_identity_provider_in_account：账号下所有身份提供商
    - specific_user：特定用户
    - specific_agency：特定委托
    - specific_group：特定用户组
    - specific_identity_provider：特定身份提供商
  finding.finding_details.[N].privilege_escalation_details.path.[N].resources.[N]
    array<string>    资源的唯一资源标识符。
  finding.finding_details.[N].privilege_escalation_details.path.[N].action
    string    本步骤涉及到的操作。
  finding.finding_details.[N].unused_iam_user_access_key_details.access_key_id
    string    用户访问密钥唯一标识符（ID）。
  finding.finding_details.[N].unused_iam_user_access_key_details.last_accessed
    string    用户访问密钥的最后访问时间。
  finding.finding_details.[N].unused_iam_user_password_details.last_accessed
    string    用户密码的最后访问时间。
  finding.finding_details.[N].unused_permission_details.service
    string    权限对应的云服务名称。
  finding.finding_details.[N].unused_permission_details.last_accessed
    string    用户使用云服务的最后访问时间。
  finding.finding_details.[N].unused_permission_details.actions.[N].action
    string    授权项名称。
  finding.finding_details.[N].unused_permission_details.actions.[N].last_accessed
    string    用户使用授权项的最后访问时间。
  finding.finding_details.[N].unused_permission_details.actions.[N].role_sources.[N]
    array<string>    通过该操作访问的角色来源列表。
  finding.finding_details.[N].unused_permission_details.actions.[N].identity_policy_sources.[N]
    array<string>    通过该操作访问的身份策略来源列表。
  finding.finding_details.[N].unused_iam_agency_details.last_accessed
    string    用户使用委托的最后访问时间。
  finding.finding_details.[N].iam_bp_root_user_has_access_key_details.access_key_id
    string    用户访问密钥唯一标识符（ID）。
  finding.finding_details.[N].iam_bp_root_user_has_access_key_details.last_accessed
    string    用户访问密钥的最后访问时间。
  finding.finding_details.[N].iam_bp_root_user_has_access_key_details.created_at
    string    用户访问密钥的创建时间。
  finding.finding_details.[N].iam_bp_access_api_with_password_details.user_id
    string    用户的唯一标识符（ID）。
  finding.finding_details.[N].iam_bp_access_api_with_password_details.last_access_api_with_pwd_at
    string    用户使用密码访问API的最后时间。
  finding.finding_details.[N].iam_bp_access_api_with_password_details.user_created_at
    string    用户的创建时间。
  finding.finding_details.[N].iam_bp_login_protection_disabled_details.user_id
    string    用户的唯一标识符（ID）。
  finding.finding_details.[N].iam_bp_login_protection_disabled_details.user_created_at
    string    用户的创建时间。
  finding.finding_details.[N].iam_bp_mfa_unconfigured_details.user_id
    string    用户的唯一标识符（ID）。
  finding.finding_details.[N].iam_bp_mfa_unconfigured_details.user_created_at
    string    用户的创建时间。
  finding.finding_details.[N].iam_bp_assign_high_risk_sys_policy_or_role_to_user_details.user_id
    string    用户的唯一标识符（ID）。
  finding.finding_details.[N].iam_bp_assign_high_risk_sys_policy_or_role_to_user_details.permission_name
    string    权限名称。
  finding.finding_details.[N].iam_bp_attach_high_risk_sys_identity_policy_to_user_details.user_id
    string    用户的唯一标识符（ID）。
  finding.finding_details.[N].iam_bp_attach_high_risk_sys_identity_policy_to_user_details.policy_name
    string    策略名称。
  finding.finding_details.[N].iam_bp_assign_high_risk_sys_policy_or_role_to_agency_details.agency_id
    string    委托的唯一标识符（ID）。
  finding.finding_details.[N].iam_bp_assign_high_risk_sys_policy_or_role_to_agency_details.permission_name
    string    权限名称。
  finding.finding_details.[N].iam_bp_attach_high_risk_sys_identity_policy_to_agency_details.agency_id
    string    委托的唯一标识符（ID）。
  finding.finding_details.[N].iam_bp_attach_high_risk_sys_identity_policy_to_agency_details.policy_name
    string    策略名称。
  finding.finding_type
    string    访问分析结果类型。
    - external_access：外部访问
    - privilege_escalation：提权访问
    - unused_iam_user_access_key：未使用访问密钥
    - unused_iam_user_password：未使用密码
    - unused_permission：未使用权限
    - unused_iam_agency：未使用委托
    - iam_bp_root_user_has_access_key：为根用户绑定AK/SK
    - iam_bp_access_api_with_password：使用密码访问API
    - iam_bp_login_protection_disabled：未开启登录保护
    - iam_bp_mfa_unconfigured：未绑定MFA
    - iam_bp_assign_high_risk_sys_policy_or_role_to_user：为用户授予高风险系统策略或角色
    - iam_bp_attach_high_risk_sys_identity_policy_to_user：为用户授予高风险系统身份策略
    - iam_bp_assign_high_risk_sys_policy_or_role_to_agency：为委托授予高风险系统策略或角色
    - iam_bp_attach_high_risk_sys_identity_policy_to_agency：为委托授予高风险系统身份策略
  finding.id
    string    访问分析结果的唯一标识符。
  finding.is_public
    boolean    表示生成访问分析结果的策略是否允许公共访问资源。
  finding.principal
    string    访问信任区内资源的外部主体。
  finding.principal.identifier
    string    主体身份的标识符。
  finding.principal.type
    string    主体身份的类型。
    - all_principal：所有主体
    - account：账号
    - all_user_in_account： 账号下所有用户
    - all_agency_in_account： 账号下所有委托
    - all_identity_provider_in_account：账号下所有身份提供商
    - specific_user：特定用户
    - specific_agency：特定委托
    - specific_group：特定用户组
    - specific_identity_provider：特定身份提供商
  finding.resource
    string    资源的唯一资源标识符。
  finding.resource_id
    string    资源的唯一标识符。
  finding.resource_owner_account
    string    拥有资源的账号ID。
  finding.resource_project_id
    string    资源所属的项目标识符
  finding.resource_type
    string    资源的类型。
    - iam:agency：IAM委托
    - iam:user：IAM用户
    - kms:cmk：DEW共享密钥
    - obs:bucket：OBS桶
    - swr:repo：SWR镜像仓库
    - cbr:backup：CBR备份
    - ims:image：IMS镜像
  finding.sources.[N]
    array<string>    访问分析结果的来源。
    - bucket_acl：桶ACL
    - bucket_policy：桶策略
  finding.status
    string    访问分析结果当前状态。
    - active：活跃
    - archived：已归档
    - resolved：已解决
  finding.updated_at
    string    更新访问分析结果的时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "finding": {
    "action": [
      "obs:bucket:listBucket"
    ],
    "analyzed_at": "2023-09-07T08:04:41.698Z",
    "condition": [
      {
        "key": "g:PrincipalOrgId",
        "value": "org_id"
      }
    ],
    "created_at": "2023-09-07T08:04:41.698Z",
    "id": "{finding_id}",
    "is_public": false,
    "principal": {
      "identifier": "{domain_id}",
      "type": "account"
    },
    "resource": "obs:{region_id}::bucket:{bucket_name}",
    "resource_owner_account": "{domain_id}",
    "resource_type": "obs:bucket",
    "sources": [
      "bucket_policy"
    ],
    "status": "active",
    "updated_at": "2023-09-07T08:04:41.698Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
