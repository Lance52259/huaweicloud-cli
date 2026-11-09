# UpdateFirewallRule

更新网络ACL规则。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`PUT /v1/firewalls/{{firewall_id}}/firewall-rules`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --firewall_id
    required    string    path    网络ACL ID
  --firewall.egress_firewall_policy.firewall_rules.[N].action
    optional    string    body    策略是否允许
    
    取值范围：allow，deny，reject
  --firewall.egress_firewall_policy.firewall_rules.[N].description
    optional    string    body    网络ACL规则描述。
  --firewall.egress_firewall_policy.firewall_rules.[N].destination_ip_address
    optional    string    body    目的地IP地址，IPv4或IPv6的CIDR格式
  --firewall.egress_firewall_policy.firewall_rules.[N].destination_port
    optional    string    body    目的地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  --firewall.egress_firewall_policy.firewall_rules.[N].enabled
    optional    boolean    body    网络ACL规则使能开关。
    
    取值范围：true，false
  --firewall.egress_firewall_policy.firewall_rules.[N].id
    optional    string    body    网络ACL规则ID。
    
    进行更新规则时，如果operate_type为add，则该值为空。
  --firewall.egress_firewall_policy.firewall_rules.[N].ip_version
    optional    integer    body    IP协议版本
    
    取值范围：4、6
  --firewall.egress_firewall_policy.firewall_rules.[N].name
    optional    string    body    网络ACL规则名称。
  --firewall.egress_firewall_policy.firewall_rules.[N].operate_type
    optional    string    body    网络ACL规则操作状态，作为请求时取值为"add"/"modify"/"delete"，作为返回值时为"normal"。
    当请求更新规则时，本参数值为delete时，除id之外，本请求体其他参数均可为空。
  --firewall.egress_firewall_policy.firewall_rules.[N].protocol
    optional    string    body    IP协议，为any时代表所有协议
    
    取值范围：icmp，tcp，udp，[icmpv6，](tag:hide)any
  --firewall.egress_firewall_policy.firewall_rules.[N].source_ip_address
    optional    string    body    源IP地址，IPv4或IPv6的CIDR格式
  --firewall.egress_firewall_policy.firewall_rules.[N].source_port
    optional    string    body    源地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  --firewall.egress_firewall_policy.id
    optional    string    body    网络ACL策略ID。
  --firewall.egress_firewall_policy.insert_after
    optional    string    body    ACL规则ID，表示在此ACL规则之后添加ACL规则
  --firewall.egress_firewall_policy.insert_before
    optional    string    body    ACL规则ID，表示在此ACL规则之前添加ACL规则
  --firewall.egress_firewall_policy.name
    optional    string    body    网络ACL策略名称。
  --firewall.ingress_firewall_policy.firewall_rules.[N].action
    optional    string    body    策略是否允许
    
    取值范围：allow，deny，reject
  --firewall.ingress_firewall_policy.firewall_rules.[N].description
    optional    string    body    网络ACL规则描述。
  --firewall.ingress_firewall_policy.firewall_rules.[N].destination_ip_address
    optional    string    body    目的地IP地址，IPv4或IPv6的CIDR格式
  --firewall.ingress_firewall_policy.firewall_rules.[N].destination_port
    optional    string    body    目的地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  --firewall.ingress_firewall_policy.firewall_rules.[N].enabled
    optional    boolean    body    网络ACL规则使能开关。
    
    取值范围：true，false
  --firewall.ingress_firewall_policy.firewall_rules.[N].id
    optional    string    body    网络ACL规则ID。
    
    进行更新规则时，如果operate_type为add，则该值为空。
  --firewall.ingress_firewall_policy.firewall_rules.[N].ip_version
    optional    integer    body    IP协议版本
    
    取值范围：4、6
  --firewall.ingress_firewall_policy.firewall_rules.[N].name
    optional    string    body    网络ACL规则名称。
  --firewall.ingress_firewall_policy.firewall_rules.[N].operate_type
    optional    string    body    网络ACL规则操作状态，作为请求时取值为"add"/"modify"/"delete"，作为返回值时为"normal"。
    当请求更新规则时，本参数值为delete时，除id之外，本请求体其他参数均可为空。
  --firewall.ingress_firewall_policy.firewall_rules.[N].protocol
    optional    string    body    IP协议，为any时代表所有协议
    
    取值范围：icmp，tcp，udp，[icmpv6，](tag:hide)any
  --firewall.ingress_firewall_policy.firewall_rules.[N].source_ip_address
    optional    string    body    源IP地址，IPv4或IPv6的CIDR格式
  --firewall.ingress_firewall_policy.firewall_rules.[N].source_port
    optional    string    body    源地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  --firewall.ingress_firewall_policy.id
    optional    string    body    网络ACL策略ID。
  --firewall.ingress_firewall_policy.insert_after
    optional    string    body    ACL规则ID，表示在此ACL规则之后添加ACL规则
  --firewall.ingress_firewall_policy.insert_before
    optional    string    body    ACL规则ID，表示在此ACL规则之前添加ACL规则
  --firewall.ingress_firewall_policy.name
    optional    string    body    网络ACL策略名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEC UpdateFirewallRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC UpdateFirewallRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "firewall": {
      "egress_firewall_policy": {
        "firewall_rules": [
          {
            "action": "allow",
            "description": "testt",
            "destination_ip_address": "0.0.0.0/12",
            "destination_port": "string",
            "enabled": true,
            "id": "5cb41787-6804-11ea-a41a-00e04c9bd2a3",
            "ip_version": 4,
            "name": "testt",
            "operate_type": "normal",
            "protocol": "tcp",
            "source_ip_address": "0.0.0.0/24",
            "source_port": "string"
          }
        ],
        "id": "string",
        "insert_after": "string",
        "insert_before": "string",
        "name": "string"
      },
      "ingress_firewall_policy": {
        "firewall_rules": [
          {
            "action": "allow",
            "description": "testt",
            "destination_ip_address": "0.0.0.0/12",
            "destination_port": "string",
            "enabled": true,
            "id": "5cb41787-6804-11ea-a41a-00e04c9bd2a3",
            "ip_version": 4,
            "name": "testt",
            "operate_type": "normal",
            "protocol": "tcp",
            "source_ip_address": "0.0.0.0/24",
            "source_port": "string"
          }
        ],
        "id": "string",
        "insert_after": "string",
        "insert_before": "string",
        "name": "string"
      }
    }
  },
  "path": {
    "firewall_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC UpdateFirewallRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall.id
    string    网络ACL ID
  firewall.status
    string    网络ACL状态。
  firewall.egress_firewall_policy.id
    string    网络ACL策略ID。
  firewall.egress_firewall_policy.name
    string    网络ACL策略名称。
  firewall.egress_firewall_policy.firewall_rules.[N].action
    string    策略是否允许
    
    取值范围：allow，deny，reject
  firewall.egress_firewall_policy.firewall_rules.[N].description
    string    网络ACL规则描述。
  firewall.egress_firewall_policy.firewall_rules.[N].destination_ip_address
    string    目的地IP地址，IPv4或IPv6的CIDR格式
  firewall.egress_firewall_policy.firewall_rules.[N].destination_port
    string    目的地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  firewall.egress_firewall_policy.firewall_rules.[N].enabled
    boolean    网络ACL规则使能开关。
    
    取值范围：true，false
  firewall.egress_firewall_policy.firewall_rules.[N].id
    string    网络ACL规则ID。
    
    进行更新规则时，如果operate_type为add，则该值为空。
  firewall.egress_firewall_policy.firewall_rules.[N].ip_version
    integer    IP协议版本
    
    取值范围：4、6
  firewall.egress_firewall_policy.firewall_rules.[N].name
    string    网络ACL规则名称。
  firewall.egress_firewall_policy.firewall_rules.[N].operate_type
    string    网络ACL规则操作状态，作为请求时取值为"add"/"modify"/"delete"，作为返回值时为"normal"。
    当请求更新规则时，本参数值为delete时，除id之外，本请求体其他参数均可为空。
  firewall.egress_firewall_policy.firewall_rules.[N].protocol
    string    IP协议，为any时代表所有协议
    
    取值范围：icmp，tcp，udp，[icmpv6，](tag:hide)any
  firewall.egress_firewall_policy.firewall_rules.[N].source_ip_address
    string    源IP地址，IPv4或IPv6的CIDR格式
  firewall.egress_firewall_policy.firewall_rules.[N].source_port
    string    源地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  firewall.egress_firewall_policy.insert_after
    string    ACL规则ID，表示在此ACL规则之后添加ACL规则
  firewall.egress_firewall_policy.insert_before
    string    ACL规则ID，表示在此ACL规则之前添加ACL规则
  firewall.ingress_firewall_policy.id
    string    网络ACL策略ID。
  firewall.ingress_firewall_policy.name
    string    网络ACL策略名称。
  firewall.ingress_firewall_policy.firewall_rules.[N].action
    string    策略是否允许
    
    取值范围：allow，deny，reject
  firewall.ingress_firewall_policy.firewall_rules.[N].description
    string    网络ACL规则描述。
  firewall.ingress_firewall_policy.firewall_rules.[N].destination_ip_address
    string    目的地IP地址，IPv4或IPv6的CIDR格式
  firewall.ingress_firewall_policy.firewall_rules.[N].destination_port
    string    目的地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  firewall.ingress_firewall_policy.firewall_rules.[N].enabled
    boolean    网络ACL规则使能开关。
    
    取值范围：true，false
  firewall.ingress_firewall_policy.firewall_rules.[N].id
    string    网络ACL规则ID。
    
    进行更新规则时，如果operate_type为add，则该值为空。
  firewall.ingress_firewall_policy.firewall_rules.[N].ip_version
    integer    IP协议版本
    
    取值范围：4、6
  firewall.ingress_firewall_policy.firewall_rules.[N].name
    string    网络ACL规则名称。
  firewall.ingress_firewall_policy.firewall_rules.[N].operate_type
    string    网络ACL规则操作状态，作为请求时取值为"add"/"modify"/"delete"，作为返回值时为"normal"。
    当请求更新规则时，本参数值为delete时，除id之外，本请求体其他参数均可为空。
  firewall.ingress_firewall_policy.firewall_rules.[N].protocol
    string    IP协议，为any时代表所有协议
    
    取值范围：icmp，tcp，udp，[icmpv6，](tag:hide)any
  firewall.ingress_firewall_policy.firewall_rules.[N].source_ip_address
    string    源IP地址，IPv4或IPv6的CIDR格式
  firewall.ingress_firewall_policy.firewall_rules.[N].source_port
    string    源地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  firewall.ingress_firewall_policy.insert_after
    string    ACL规则ID，表示在此ACL规则之后添加ACL规则
  firewall.ingress_firewall_policy.insert_before
    string    ACL规则ID，表示在此ACL规则之前添加ACL规则
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall": {
    "egress_firewall_policy": {},
    "id": "c2c5234b-67ff-11ea-a41a-00e04c9bd2a3",
    "ingress_firewall_policy": {
      "firewall_rules": [
        {
          "action": "allow",
          "description": "test",
          "destination_ip_address": "0.0.0.0/12",
          "destination_port": "443",
          "enabled": true,
          "id": "438b8821-69a9-11ea-bec0-00e04c9bd2a3",
          "ip_version": 4,
          "name": "test",
          "protocol": "tcp",
          "source_ip_address": "0.0.0.0/24",
          "source_port": "35"
        }
      ],
      "id": "dd1b46d8-bff8-41d5-b79d-b96c300371d7"
    },
    "status": "INACTIVE"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
