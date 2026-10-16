# DeleteOrganizationPolicyAssignment

删除组织合规规则。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`DELETE /v1/resource-manager/organizations/{{organization_id}}/policy-assignments/{{organization_policy_assignment_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --organization_id
    required    string    path    组织ID。
  --organization_policy_assignment_id
    required    string    path    组织合规规则ID。
```

## 请求示例

```bash
hcloud Config DeleteOrganizationPolicyAssignment --cli-profile=profileName --organization_id=value --organization_policy_assignment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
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
