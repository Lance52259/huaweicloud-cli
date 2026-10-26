# AssociateRoleToAgencyOnEnterpriseProject

该接口可以基于委托为企业项目授权

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-PERMISSION/subjects/agency/scopes/enterprise-project/role-assignments`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --role_assignments.[N].agency_id
    required    string    body    委托id
  --role_assignments.[N].enterprise_project_id
    required    string    body    企业项目id
  --role_assignments.[N].role_id
    required    string    body    策略id
```

## 请求示例

```bash
hcloud IAM AssociateRoleToAgencyOnEnterpriseProject/v3 --cli-profile=profileName --role_assignments.[N].agency_id=value --role_assignments.[N].enterprise_project_id=value --role_assignments.[N].role_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
