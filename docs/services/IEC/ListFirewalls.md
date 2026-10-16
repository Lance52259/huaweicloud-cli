# ListFirewalls

查询网络ACL列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/firewalls`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    optional    string    query    通过ID过滤网络ACL。
  --limit
    optional    integer    query    每页返回的个数
    
    取值范围：0~1000
  --name
    optional    string    query    通过name模糊匹配网络ACL。
  --offset
    optional    integer    query    查询的偏移量。
```

## 请求示例

1. 执行 `hcloud IEC ListFirewalls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListFirewalls --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud IEC ListFirewalls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    网络ACL数量。
  firewalls.[N].id
    string    网络ACL ID
  firewalls.[N].name
    string    网络ACL名称。
  firewalls.[N].admin_state_up
    boolean    网络ACL使能开关。
    
    取值范围：true（开启），false（关闭）。默认为true
  firewalls.[N].status
    string    网络ACL状态。
    
    取值范围：INACTIVE
  firewalls.[N].description
    string    网络ACL描述。
  firewalls.[N].domain_id
    string    租户domainID
  firewalls.[N].egress_firewall_policy.id
    string    网络ACL策略ID。
  firewalls.[N].egress_firewall_policy.name
    string    网络ACL策略名称。
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].action
    string    策略是否允许
    
    取值范围：allow，deny，reject
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].description
    string    网络ACL规则描述。
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].destination_ip_address
    string    目的地IP地址，IPv4或IPv6的CIDR格式
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].destination_port
    string    目的地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].enabled
    boolean    网络ACL规则使能开关。
    
    取值范围：true，false
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].id
    string    网络ACL规则ID。
    
    进行更新规则时，如果operate_type为add，则该值为空。
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].ip_version
    integer    IP协议版本
    
    取值范围：4、6
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].name
    string    网络ACL规则名称。
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].operate_type
    string    网络ACL规则操作状态，作为请求时取值为"add"/"modify"/"delete"，作为返回值时为"normal"。
    当请求更新规则时，本参数值为delete时，除id之外，本请求体其他参数均可为空。
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].protocol
    string    IP协议，为any时代表所有协议
    
    取值范围：icmp，tcp，udp，[icmpv6，](tag:hide)any
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].source_ip_address
    string    源IP地址，IPv4或IPv6的CIDR格式
  firewalls.[N].egress_firewall_policy.firewall_rules.[N].source_port
    string    源地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  firewalls.[N].egress_firewall_policy.insert_after
    string    ACL规则ID，表示在此ACL规则之后添加ACL规则
  firewalls.[N].egress_firewall_policy.insert_before
    string    ACL规则ID，表示在此ACL规则之前添加ACL规则
  firewalls.[N].egress_firewall_rule_count
    integer    出方向网络ACL规则个数。
  firewalls.[N].ingress_firewall_policy.id
    string    网络ACL策略ID。
  firewalls.[N].ingress_firewall_policy.name
    string    网络ACL策略名称。
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].action
    string    策略是否允许
    
    取值范围：allow，deny，reject
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].description
    string    网络ACL规则描述。
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].destination_ip_address
    string    目的地IP地址，IPv4或IPv6的CIDR格式
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].destination_port
    string    目的地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].enabled
    boolean    网络ACL规则使能开关。
    
    取值范围：true，false
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].id
    string    网络ACL规则ID。
    
    进行更新规则时，如果operate_type为add，则该值为空。
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].ip_version
    integer    IP协议版本
    
    取值范围：4、6
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].name
    string    网络ACL规则名称。
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].operate_type
    string    网络ACL规则操作状态，作为请求时取值为"add"/"modify"/"delete"，作为返回值时为"normal"。
    当请求更新规则时，本参数值为delete时，除id之外，本请求体其他参数均可为空。
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].protocol
    string    IP协议，为any时代表所有协议
    
    取值范围：icmp，tcp，udp，[icmpv6，](tag:hide)any
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].source_ip_address
    string    源IP地址，IPv4或IPv6的CIDR格式
  firewalls.[N].ingress_firewall_policy.firewall_rules.[N].source_port
    string    源地端口范围
    
    取值范围：整数，比如80，或者以"-"隔开的范围，比如80-90
  firewalls.[N].ingress_firewall_policy.insert_after
    string    ACL规则ID，表示在此ACL规则之后添加ACL规则
  firewalls.[N].ingress_firewall_policy.insert_before
    string    ACL规则ID，表示在此ACL规则之前添加ACL规则
  firewalls.[N].ingress_firewall_rule_count
    integer    入方向网络ACL规则个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "firewalls": [
    {
      "admin_state_up": true,
      "description": "test",
      "domain_id": "2b76febbe5d34eac85d26435c1f15809",
      "egress_firewall_policy": {
        "id": "cc3f3145-6628-5d1b-81e4-449b2eac251e"
      },
      "egress_firewall_rule_count": 0,
      "id": "abbd0eb8-6821-11ea-bf82-00e04c9bd2a3",
      "ingress_firewall_policy": {
        "id": "6bb6515e-516a-4ec8-9120-b1775de6cc0e"
      },
      "ingress_firewall_rule_count": 0,
      "name": "test",
      "status": "INACTIVE"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
