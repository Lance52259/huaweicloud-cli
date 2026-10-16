# NeutronRemoveFirewallRule

从某一网络ACL策略中移除一条网络ACL规则。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v2.0/fwaas/firewall_policies/{{firewall_policy_id}}/remove_rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --firewall_policy_id
    required    string    path    网络ACL防火墙策略ID
  --firewall_rule_id
    required    string    body    功能说明：待移除的ACL规则ID
```

## 请求示例

```bash
hcloud VPC NeutronRemoveFirewallRule/v2 --cli-profile=profileName --firewall_policy_id=value --firewall_rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    功能说明：网络ACL策略ID
  name
    string    功能说明：网络ACL策略名称
  description
    string    功能说明：网络ACL策略的描述信息
    取值范围：0-255个字符
  firewall_rules.[N]
    array<string>    功能说明：网络ACL策略关联的规则的ID列表
  audited
    boolean    功能说明：每次policy或者它相关的rule有变动，该参数将会被置为False
  public
    boolean    功能说明：网络ACL策略是否对其他网络ACL策略可见
    取值范围：true(可见)、false(不可见)
  tenant_id
    string    功能说明：网络ACL策略所属项目ID
  project_id
    string    功能说明：网络ACL策略所属项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audited": false,
  "description": "",
  "firewall_rules": [
    "b8243448-cb3c-496e-851c-dadade4c161b"
  ],
  "id": "afc52ce9-5305-4ec9-9feb-44feb8330341",
  "name": "test-policy",
  "project_id": "23c8a121505047b6869edf39f3062712",
  "public": false,
  "tenant_id": "23c8a121505047b6869edf39f3062712"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
