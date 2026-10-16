# ListOrganizationPolicyDetail

查询组织策略在每个账号下的策略部署状态列表

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/organization-policies/{{organization_policy_id}}/policy-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --organization_policy_id
    required    string    path    组织策略ID
```

## 请求示例

```bash
hcloud CBR ListOrganizationPolicyDetail --cli-profile=profileName --project_id=value --organization_policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N].policy_id
    string    策略ID
  policies.[N].domain_id
    string    账号ID
  policies.[N].project_id
    string    项目ID
  policies.[N].status
    string    状态
  count
    integer    组织策略状态成员数量
  limit
    integer    每页显示的条目数量
  offset
    integer    偏移量，表示从此偏移量开始查询
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "limit": 1000,
  "offset": 0,
  "policies": [
    {
      "domain_id": "0ab4d110dc00d5ba0f5ac0103d5ebf60",
      "policy_id": "680032b4-493f-4486-81ab-1d068c92da6b",
      "project_id": "ab994a04599c4c46a1e946c328b55ee2",
      "status": "available"
    },
    {
      "domain_id": "0ab4d110dc00d5ba0f5ac0103d5ebf60",
      "policy_id": "556d25b7-f3c7-4f61-a096-be74bb797056",
      "project_id": "c5a1f68f1c664c9189c2cc2956138b9a",
      "status": "available"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
