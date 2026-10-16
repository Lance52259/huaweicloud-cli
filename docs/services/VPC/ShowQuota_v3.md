# ShowQuota

您可以通过此接口查询VPC服务相关资源的配额，包括安全组配额、安全组规则配额等。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud VPC ShowQuota/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quota.acl_policy_contain_rules
    integer    **参数解释**：
    网络ACL单方向规则数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.address_group
    integer    **参数解释**：
    IP地址组数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.address_group_contain_ipset
    integer    **参数解释**：
    IP地址组包含的IP地址集数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.clouddcn_firewall_group
    integer    **参数解释**：
    CloudDCN场景的网络ACL数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.clouddcn_acl_policy_contain_rules
    integer    **参数解释**：
    CloudDCN场景的网络ACL单方向规则数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.edge_gateway
    integer    **参数解释**：
    边缘网关数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.eni_contain_secgroup
    integer    **参数解释**：
    弹性网卡关联的安全组数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.firewall_policy_contain_ipv4_composite_rules
    integer    **参数解释**：
    网络ACL中配置了IP地址组或不连续端口的IPv4规则数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.firewall_policy_contain_ipv6_composite_rules
    integer    **参数解释**：
    网络ACL中配置了IP地址组或不连续端口的IPv6规则数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.forward_policy
    integer    **参数解释**：
    云转发策略数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.forward_policy_contain_ports
    integer    **参数解释**：
    云转发策略关联端口数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.forward_rule
    integer    **参数解释**：
    云转发规则数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.peering
    integer    **参数解释**：
    对等连接数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.roce_cluster_contain_networks
    integer    **参数解释**：
    一个physical_network下支持创建的roce网络数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.rtb_allow_sys_cidr_routes
    integer    **参数解释**：
    路由表支持系统路由数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.shared_bandwidth
    integer    **参数解释**：
    共享带宽组数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.shared_bandwidth_contain_publicip
    integer    **参数解释**：
    单个共享带宽关联的弹性公网IP数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.secgroup_contain_rules
    integer    **参数解释**：
    单个安全组包含的规则数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.secgroup_referred_by_nic
    integer    **参数解释**：
    单个安全组关联的网卡数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.security_group
    integer    **参数解释**：
    安全组数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.security_group_contain_egress_ipv4_composite_rules
    integer    **参数解释**：
    安全组中配置了IP地址组、不连续端口或远端安全组的IPv4出方向规则数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.security_group_contain_egress_ipv6_composite_rules
    integer    **参数解释**：
    安全组中配置了IP地址组、不连续端口或远端安全组的IPv6出方向规则数配。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.security_group_contain_ingress_ipv4_composite_rules
    integer    **参数解释**：
    安全组中配置了IP地址组、不连续端口或远端安全组的IPv4入方向规则数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.security_group_contain_ingress_ipv6_composite_rules
    integer    **参数解释**：
    安全组中配置了IP地址组、不连续端口或远端安全组的IPv6入方向规则数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.security_group_rule
    integer    **参数解释**：
    安全组规则数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.subnet_contain_eni
    integer    **参数解释**：
    单个子网包含的弹性网卡数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.traffic_mirror_filter
    integer    **参数解释**：
    流量镜像筛选条件数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.traffic_mirror_filter_referred_by_session
    integer    **参数解释**：
    单个流量镜像筛选条件被镜像会话引用数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.traffic_mirror_filter_contain_rules_each_direction
    integer    **参数解释**：
    流量镜像筛选条件单方向规则数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.traffic_mirror_session
    integer    **参数解释**：
    流量镜像会话数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.traffic_mirror_session_contain_sources
    integer    **参数解释**：
    单个流量镜像会话关联的镜像源数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.traffic_mirror_source_referred_by_session
    integer    **参数解释**：
    单个镜像源被流量镜像会话引用次数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.traffic_mirror_target_elb_referred_by_session
    integer    **参数解释**：
    私网弹性负载均衡类型的镜像目的被会话引用次数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.traffic_mirror_target_eni_referred_by_session
    integer    **参数解释**：
    弹性网卡类型的镜像目的被会话引用次数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.vip
    integer    **参数解释**：
    虚拟IP数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.virsubnet
    integer    **参数解释**：
    子网数配额。
    **取值范围**：
    整数，-1表示此配额未上线，请通过[v1查询配额接口](vpc_quota_0001.xml)。
  quota.virsubnet_contain_ipv4_cidr_reservations
    integer    **参数解释**：
    单子网包含IPv4子网预留网段数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.virsubnet_contain_ipv6_cidr_reservations
    integer    **参数解释**：
    单子网包含IPv6子网预留网段数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.vpc
    integer    **参数解释**：
    VPC数配额。
    **取值范围**：
    整数，-1表示此配额未上线，请通过[v1查询配额接口](vpc_quota_0001.xml)。
  quota.vpc_contain_eni
    integer    **参数解释**：
    单个VPC包含弹性网卡数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.vpc_contain_vip
    integer    **参数解释**：
    单个VPC包含虚拟IP数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  quota.vpc_contain_virsubnet
    integer    **参数解释**：
    单个VPC包含子网数配额。
    **取值范围**：
    整数，-1表示此配额未上线。
  request_id
    string    **参数解释**：
    请求ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quota": {
    "acl_policy_contain_rules": 0,
    "address_group": 0,
    "address_group_contain_ipset": 0,
    "clouddcn_acl_policy_contain_rules": 0,
    "clouddcn_firewall_group": 0,
    "edge_gateway": 0,
    "eni_contain_secgroup": 0,
    "firewall_policy_contain_ipv4_composite_rules": 0,
    "firewall_policy_contain_ipv6_composite_rules": 0,
    "forward_policy": 0,
    "forward_policy_contain_ports": 0,
    "forward_rule": 0,
    "peering": 0,
    "roce_cluster_contain_networks": 0,
    "rtb_allow_sys_cidr_routes": 0,
    "secgroup_contain_rules": 0,
    "secgroup_referred_by_nic": 0,
    "security_group": 0,
    "security_group_contain_egress_ipv4_composite_rules": 0,
    "security_group_contain_egress_ipv6_composite_rules": 0,
    "security_group_contain_ingress_ipv4_composite_rules": 0,
    "security_group_contain_ingress_ipv6_composite_rules": 0,
    "security_group_rule": 0,
    "shared_bandwidth": 0,
    "shared_bandwidth_contain_publicip": 0,
    "subnet_contain_eni": 0,
    "traffic_mirror_filter": 0,
    "traffic_mirror_filter_contain_rules_each_direction": 0,
    "traffic_mirror_filter_referred_by_session": 0,
    "traffic_mirror_session": 0,
    "traffic_mirror_session_contain_sources": 0,
    "traffic_mirror_source_referred_by_session": 0,
    "traffic_mirror_target_elb_referred_by_session": 0,
    "traffic_mirror_target_eni_referred_by_session": 0,
    "vip": 0,
    "virsubnet": 0,
    "virsubnet_contain_ipv4_cidr_reservations": 0,
    "virsubnet_contain_ipv6_cidr_reservations": 0,
    "vpc": 0,
    "vpc_contain_eni": 0,
    "vpc_contain_vip": 0,
    "vpc_contain_virsubnet": 0
  },
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
