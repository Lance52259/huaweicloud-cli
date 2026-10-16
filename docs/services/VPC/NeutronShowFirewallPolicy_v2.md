# NeutronShowFirewallPolicy

查询特定网络ACL策略详情。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/fwaas/firewall_policies/{{firewall_policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --firewall_policy_id
    required    string    path    网络ACL防火墙策略ID
```

## 请求示例

```bash
hcloud VPC NeutronShowFirewallPolicy/v2 --cli-profile=profileName --firewall_policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall_policy.audited
    boolean    审计标记。
  firewall_policy.description
    string    网络ACL防火墙策略描述。
  firewall_policy.firewall_rules.[N]
    array<string>    策略引用的网络ACL防火墙规则链。
  firewall_policy.id
    string    网络ACL防火墙策略uuid标识。
  firewall_policy.name
    string    网络ACL防火墙策略名称。
  firewall_policy.public
    boolean    是否支持跨租户共享。
  firewall_policy.tenant_id
    string    项目ID
  firewall_policy.project_id
    string    项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall_policy": {
    "audited": false,
    "description": "",
    "firewall_rules": [
      "3c0e6267-73df-4d9a-87a6-e226f2db2036"
    ],
    "id": "fed2d88f-d0e7-4cc5-bd7e-c495f67037b6",
    "name": "bobby_fwp1",
    "public": false,
    "tenant_id": "23c8a121505047b6869edf39f3062712"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
