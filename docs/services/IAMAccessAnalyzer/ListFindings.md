# ListFindings

检索指定分析器生成的访问分析结果列表。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/analyzers/{{analyzer_id}}/findings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --analyzer_id
    required    string    path    分析器的唯一标识符。
  --filters.[N].criterion.contains.[N]
    optional    array<string>    body    要匹配筛选器的“包含”运算符。
  --filters.[N].criterion.eq.[N]
    optional    array<string>    body    要匹配筛选器的“等于”运算符。
  --filters.[N].criterion.exists
    optional    boolean    body    要匹配筛选器的“存在”运算符。
  --filters.[N].criterion.neq.[N]
    optional    array<string>    body    要匹配筛选器的“不等于”运算符。
  --filters.[N].key
    optional    string    body    过滤键。
    - resource：资源URN
    - resource_type：资源类型
    - resource_owner_account：资源所有者账号
    - is_public：公共访问权限
    - id：分析结果ID
    - status：分析结果类型
    - principal_type：主体类型
    - principal_identifier：主体Identifier
    - change_type：分析结果状态的变化
    - existing_finding_id：已有分析结果ID
    - existing_finding_status：已有分析结果状态
    - condition.g:PrincipalUrn：主体URN
    - condition.g:PrincipalId：主体ID
    - condition.g:PrincipalAccount：主体账号
    - condition.g:PrincipalOrgId：主体OrgID
    - condition.g:PrincipalOrgPath：主体组织路径
    - condition.g:PrincipalOrgManagementAccountId：主体组织管理账号ID
    - condition.g:SourceIp：源IP
    - condition.g:SourceVpc：源VPC
    - condition.g:SourceVpce：源VPCE
    - finding_type：分析结果类型
  --limit
    optional    integer    body    单页最大结果数。
  --marker
    optional    string    body    页面标记。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAMAccessAnalyzer ListFindings --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAMAccessAnalyzer ListFindings --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "filters": [
      {
        "criterion": {
          "contains": [
            {}
          ],
          "eq": [
            {}
          ],
          "exists": true,
          "neq": [
            {}
          ]
        },
        "key": "resource"
      }
    ],
    "limit": 0,
    "marker": "string"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAMAccessAnalyzer ListFindings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  findings.[N].action.[N]
    array<string>    允许外部主体使用的操作。
  findings.[N].analyzed_at
    string    分析资源的时间。
  findings.[N].condition.[N].key
    string    条件"键"的标识符或名称。
  findings.[N].condition.[N].value
    string    条件"键"对应的"值"。
  findings.[N].created_at
    string    生成访问分析结果的时间。
  findings.[N].finding_type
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
  findings.[N].id
    string    访问分析结果的唯一标识符。
  findings.[N].is_public
    boolean    表示生成访问分析结果的策略是否允许公共访问资源。
  findings.[N].principal
    string    访问信任区内资源的外部主体。
  findings.[N].principal.identifier
    string    主体身份的标识符。
  findings.[N].principal.type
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
  findings.[N].resource
    string    资源的唯一资源标识符。
  findings.[N].resource_id
    string    资源的唯一标识符。
  findings.[N].resource_owner_account
    string    拥有资源的账号ID。
  findings.[N].resource_project_id
    string    资源所属的项目标识符
  findings.[N].resource_type
    string    资源的类型。
    - iam:agency：IAM委托
    - iam:user：IAM用户
    - kms:cmk：DEW共享密钥
    - obs:bucket：OBS桶
    - swr:repo：SWR镜像仓库
    - cbr:backup：CBR备份
    - ims:image：IMS镜像
  findings.[N].sources.[N]
    array<string>    访问分析结果的来源。
    - bucket_acl：桶ACL
    - bucket_policy：桶策略
  findings.[N].status
    string    访问分析结果当前状态。
    - active：活跃
    - archived：已归档
    - resolved：已解决
  findings.[N].updated_at
    string    更新访问分析结果的时间。
  page_info.current_count
    integer    当前页中的项数。
  page_info.next_marker
    string    如果存在更多可用的输出，那么该值表示可用输出比当前响应中包含的更多。在后续调用此操作时，您可以在标记请求参数中使用此值，以获取输出的下一部分。您应该重复这个过程，直到next_marker返回为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "findings": [
    {
      "action": [
        "sts:agencies:assume"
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
      "resource": "iam::{domain_id}:agency:{agency_name}",
      "resource_id": "{agency_id}",
      "resource_owner_account": "{domain_id}",
      "resource_type": "iam:agency",
      "status": "active",
      "updated_at": "2023-09-07T08:04:41.698Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
