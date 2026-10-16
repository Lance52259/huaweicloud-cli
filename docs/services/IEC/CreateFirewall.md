# CreateFirewall

创建网络ACL。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/firewalls`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --firewall.name
    required    string    body    中文字符、字母、数字、中划线和下划线组成，长度为1~64个字符
  --firewall.description
    optional    string    body    网络ACL描述。
    
    取值范围：0-64
```

## 请求示例

```bash
hcloud IEC CreateFirewall --cli-profile=profileName --firewall.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall.id
    string    网络ACL ID
  firewall.name
    string    网络ACL名称。
  firewall.admin_state_up
    boolean    网络ACL使能开关。
    
    取值范围：true（开启），false（关闭）。默认为true
  firewall.status
    string    网络ACL状态。
    
    取值范围：INACTIVE
  firewall.description
    string    网络ACL描述。
  firewall.domain_id
    string    租户domainID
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
  firewall.egress_firewall_rule_count
    integer    出方向网络ACL规则个数。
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
  firewall.ingress_firewall_rule_count
    integer    入方向网络ACL规则个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall": {
    "admin_state_up": true,
    "description": "xx",
    "domain_id": "2b76febbe5d34eac85d26435c1f15809",
    "egress_firewall_policy": {
      "id": "b0ea29d4-6350-5e79-9605-89e3837480d7"
    },
    "egress_firewall_rule_count": 0,
    "id": "ce1ce0c8-d714-11ea-a863-fa16408859a1",
    "ingress_firewall_policy": {
      "id": "ff15fc0e-b80d-4d00-89d0-0c1fbb3d98b9"
    },
    "ingress_firewall_rule_count": 0,
    "name": "fw-nhsr",
    "status": "INACTIVE"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
