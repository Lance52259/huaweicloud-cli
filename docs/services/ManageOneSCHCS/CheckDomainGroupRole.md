# CheckDomainGroupRole

该接口提供查询租户下用户组的权限的功能。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`HEAD /v3/domains/{{domain_id}}/groups/{{group_id}}/roles/{{role_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    用户组所属租户的ID
  --group_id
    required    string    path    用户组的ID
  --role_id
    required    string    path    角色ID
```

## 请求示例

```bash
hcloud ManageOneSCHCS CheckDomainGroupRole --cli-profile=profileName --domain_id=value --group_id=value --role_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
