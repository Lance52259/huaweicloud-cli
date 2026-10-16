# RevokeRoleFromAgencyOnEnterpriseProject

该接口可以删除企业项目委托上的授权

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`DELETE /v3.0/OS-PERMISSION/subjects/agency/scopes/enterprise-project/role-assignments`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
hcloud IAM RevokeRoleFromAgencyOnEnterpriseProject/v3 --cli-profile=profileName --role_assignments.[N].agency_id=value --role_assignments.[N].enterprise_project_id=value --role_assignments.[N].role_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
