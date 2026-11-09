# StartResourceScan

立即开始扫描应用于指定资源的策略。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/analyzers/{{analyzer_id}}/scan`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IAMAccessAnalyzer StartResourceScan --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAMAccessAnalyzer StartResourceScan --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "finding_type": "external_access",
    "resource_id": "string",
    "resource_owner_account": "string",
    "resource_project_id": "string",
    "resource_urn": "string"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAMAccessAnalyzer StartResourceScan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
