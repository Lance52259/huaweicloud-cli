# NeutronShowFirewallRule

查询特定网络ACL规则。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/fwaas/firewall_rules/{{firewall_rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --firewall_rule_id
    required    string    path    网络ACL规则ID
```

## 请求示例

```bash
hcloud VPC NeutronShowFirewallRule/v2 --cli-profile=profileName --firewall_rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall_rule.id
    string    功能说明：网络ACL规则的uuid标识。
  firewall_rule.name
    string    功能说明：网络ACL规则名称。
    取值范围：0-255个字符
  firewall_rule.description
    string    功能说明：网络ACL规则描述
    取值范围：0-255个字符长度
  firewall_rule.action
    string    功能说明：对通过网络ACL的流量执行的操作。
    取值范围：DENY（拒绝）/ALLOW（允许）
  firewall_rule.protocol
    string    功能说明：IP协议
    取值范围：支持TCP,UDP,ICMP, ICMPV6或者IP协议号（0-255）
  firewall_rule.ip_version
    integer    功能说明：IP协议版本
    取值范围：Ipv4/Ipv6
  firewall_rule.enabled
    boolean    功能说明：是否使能网络ACL规则。
    取值范围：true/false
  firewall_rule.public
    boolean    功能说明：是否支持跨租户共享
    取值范围：true/false
  firewall_rule.destination_ip_address
    string    功能说明：目的地址或者CIDR。
  firewall_rule.destination_port
    string    功能说明：目的端口号或者一段端口范围。
  firewall_rule.source_ip_address
    string    功能说明：源地址或者CIDR。
  firewall_rule.source_port
    string    功能说明：源端口号或者一段端口范围。
  firewall_rule.tenant_id
    string    功能说明：项目ID
  firewall_rule.project_id
    string    功能说明：项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall_rule": {
    "action": "allow",
    "description": "",
    "destination_ip_address": null,
    "destination_port": null,
    "enabled": true,
    "firewall_policy_id": null,
    "id": "514e6776-162a-4b5d-ab8b-aa36b86655ef",
    "ip_version": 4,
    "mode": "normal",
    "name": "bobby_rule",
    "position": null,
    "protocol": "tcp",
    "rule_profile": "",
    "shared": false,
    "source_ip_address": null,
    "source_port": null,
    "tenant_id": "4490a89232ce46d4ae4bfb227ef1a40a"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
