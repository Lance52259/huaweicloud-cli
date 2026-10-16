# StartResourceScan

立即开始扫描应用于指定资源的策略。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/analyzers/{{analyzer_id}}/scan`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --analyzer_id
    required    string    path    分析器的唯一标识符。
  --resource_owner_account
    required    string    body    拥有资源的账号ID。
  --resource_urn
    required    string    body    资源的唯一资源标识符。
  --finding_type
    optional    string    body    访问分析结果类型。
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
  --resource_id
    optional    string    body    资源的唯一标识符。
  --resource_project_id
    optional    string    body    资源所属的项目标识符
```

## 请求示例

1. 执行 `hcloud IAMAccessAnalyzer StartResourceScan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAMAccessAnalyzer StartResourceScan --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "finding_type": "value",
    "resource_id": "value",
    "resource_owner_account": "value",
    "resource_project_id": "value",
    "resource_urn": "value"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

```bash
hcloud IAMAccessAnalyzer StartResourceScan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
