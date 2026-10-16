# NeutronUpdateFirewallPolicy

更新网络ACL策略。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v2.0/fwaas/firewall_policies/{{firewall_policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --firewall_policy_id
    required    string    path    网络ACL防火墙策略ID
  --firewall_policy.audited
    optional    boolean    body    审计标记。
  --firewall_policy.description
    optional    string    body    功能说明：网络ACL防火墙策略描述
    取值范围：最长255个字符
  --firewall_policy.firewall_rules.[N]
    optional    array<string>    body    功能说明：网络ACL策略关联的规则列表
  --firewall_policy.name
    optional    string    body    功能说明：网络ACL防火墙策略名称
    取值范围：最长255个字符
```

## 请求示例

1. 执行 `hcloud VPC NeutronUpdateFirewallPolicy/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronUpdateFirewallPolicy/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "firewall_policy": {
      "audited": true,
      "description": "value",
      "firewall_rules": [
        {}
      ],
      "name": "value"
    }
  },
  "path": {
    "firewall_policy_id": "value"
  }
}
```

```bash
hcloud VPC NeutronUpdateFirewallPolicy/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
      "0f82b221-8cd6-44bd-9dfc-0e118fa7b6b1"
    ],
    "id": "2fb0e81f-9f63-44b2-9894-c13a3284594a",
    "name": "test-policy",
    "public": false,
    "tenant_id": "23c8a121505047b6869edf39f3062712"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
