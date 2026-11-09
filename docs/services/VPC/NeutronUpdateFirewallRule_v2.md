# NeutronUpdateFirewallRule

更新网络ACL规则。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v2.0/fwaas/firewall_rules/{{firewall_rule_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --firewall_rule_id
    required    string    path    网络ACL防火墙规则ID
  --firewall_rule.action
    optional    string    body    对通过网络ACL防火墙的流量执行的操作。
  --firewall_rule.description
    optional    string    body    网络ACL防火墙规则描述。
  --firewall_rule.destination_ip_address
    optional    string    body    目的地址或者CIDR。
  --firewall_rule.destination_port
    optional    string    body    目的端口号或者一段端口范围。
  --firewall_rule.enabled
    optional    boolean    body    是否使能网络ACL防火墙规则。
  --firewall_rule.ip_version
    optional    integer    body    IP协议版本。
  --firewall_rule.name
    optional    string    body    网络ACL防火墙规则名称。
  --firewall_rule.protocol
    optional    string    body    IP协议，支持TCP,UDP,ICMP, ICMPV6或者IP协议号（0-255）
  --firewall_rule.source_ip_address
    optional    string    body    源地址或者CIDR。
  --firewall_rule.source_port
    optional    string    body    源端口号或者一段端口范围。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC NeutronUpdateFirewallRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronUpdateFirewallRule/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "firewall_rule": {
      "action": "DENY",
      "description": "description-01",
      "destination_ip_address": "192.168.0.0/24",
      "destination_port": "20:50",
      "enabled": true,
      "ip_version": 4,
      "name": "name-01",
      "protocol": "TCP",
      "source_ip_address": "192.168.0.0/24",
      "source_port": "20:50"
    }
  },
  "path": {
    "firewall_rule_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC NeutronUpdateFirewallRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
    "action": "deny",
    "description": "",
    "destination_ip_address": null,
    "destination_port": "80",
    "enabled": true,
    "id": "b94acf06-efc2-485d-ba67-a61acf2a7e28",
    "ip_version": 4,
    "name": "ALLOW_HTTP",
    "protocol": "tcp",
    "public": false,
    "source_ip_address": null,
    "source_port": null,
    "tenant_id": "23c8a121505047b6869edf39f3062712"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
