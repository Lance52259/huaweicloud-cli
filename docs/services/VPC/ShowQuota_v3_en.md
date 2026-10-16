# ShowQuota

This API is used to query the quotas of VPC resources, including security group quotas and security group rule quotas.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud VPC ShowQuota/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quota.acl_policy_contain_rules
    integer    **Definition**:
    Quota of network ACL rules in one direction.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.address_group
    integer    **Definition**:
    Quota of IP address groups.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.address_group_contain_ipset
    integer    **Definition**:
    Quota of IP address sets in an IP address group.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.clouddcn_firewall_group
    integer    **Definition**:
    Quota of network ACLs in the CloudDCN scenario.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.clouddcn_acl_policy_contain_rules
    integer    **Definition**:
    Quota of network ACL rules in one direction in the CloudDCN scenario.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.edge_gateway
    integer    **Definition**:
    Quota of edge gateways.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.eni_contain_secgroup
    integer    **Definition**:
    Quota of security groups that can be associated with an elastic network interface.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.firewall_policy_contain_ipv4_composite_rules
    integer    **Definition**:
    Quota of IPv4 rules configured with IP address groups or non-consecutive ports in a network ACL.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.firewall_policy_contain_ipv6_composite_rules
    integer    **Definition**:
    Quota of IPv6 rules configured with IP address groups or non-consecutive ports in a network ACL.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.forward_policy
    integer    **Definition**:
    Quota of cloud forwarding policies.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.forward_policy_contain_ports
    integer    **Definition**:
    Quota of ports that can be associated with a cloud forwarding policy.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.forward_rule
    integer    **Definition**:
    Quota of cloud forwarding rules.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.peering
    integer    **Definition**:
    Quota of VPC peering connections.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.roce_cluster_contain_networks
    integer    **Definition**:
    Quota of RoCE networks that can be created under a physical network.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.rtb_allow_sys_cidr_routes
    integer    **Definition**:
    Quota of system routes supported by a route table.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.shared_bandwidth
    integer    **Definition**:
    Quota of shared bandwidths.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.shared_bandwidth_contain_publicip
    integer    **Definition**:
    Quota of EIPs that can be added to a shared bandwidth.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.secgroup_contain_rules
    integer    **Definition**:
    Quota of rules in a security group.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.secgroup_referred_by_nic
    integer    **Definition**:
    Quota of network interfaces that can be associated with a security group.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.security_group
    integer    **Definition**:
    Quota of security groups.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.security_group_contain_egress_ipv4_composite_rules
    integer    **Definition**:
    Quota of IPv4 outbound rules configured with IP address groups, non-consecutive ports, or remote security groups in a security group.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.security_group_contain_egress_ipv6_composite_rules
    integer    **Definition**:
    Quota of IPv6 outbound rules configured with IP address groups, non-consecutive ports, or remote security groups in a security group.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.security_group_contain_ingress_ipv4_composite_rules
    integer    **Definition**:
    Quota of IPv4 inbound rules configured with IP address groups, non-consecutive ports, or remote security groups in a security group.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.security_group_contain_ingress_ipv6_composite_rules
    integer    **Definition**:
    Quota of IPv6 inbound rules configured with IP address groups, non-consecutive ports, or remote security groups in a security group.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.security_group_rule
    integer    **Definition**:
    Quota of security group rules.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.subnet_contain_eni
    integer    **Definition**:
    Quota of elastic network interfaces in a subnet.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.traffic_mirror_filter
    integer    **Definition**:
    Quota of traffic mirror filters.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.traffic_mirror_filter_referred_by_session
    integer    **Definition**:
    Quota of mirror sessions that can be associated with a traffic mirror filter.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.traffic_mirror_filter_contain_rules_each_direction
    integer    **Definition**:
    Quota of traffic mirror filter rules in a direction.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.traffic_mirror_session
    integer    **Definition**:
    Quota of traffic mirror sessions.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.traffic_mirror_session_contain_sources
    integer    **Definition**:
    Quota of mirror sources that can be associated with a traffic mirror session.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.traffic_mirror_source_referred_by_session
    integer    **Definition**:
    Quota of traffic mirror sessions that can be associated with a mirror source.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.traffic_mirror_target_elb_referred_by_session
    integer    **Definition**:
    Quota of traffic mirror sessions that can be associated with a mirror target of the private network load balancer type.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.traffic_mirror_target_eni_referred_by_session
    integer    **Definition**:
    Quota of traffic mirror sessions that can be associated with a mirror target of the elastic network interface type.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.vip
    integer    **Definition**:
    Quota of virtual IP addresses.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.virsubnet
    integer    **Definition**:
    Quota of subnets.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online. You can query quotas using the [API v1 for querying quotas](vpc_quota_0001.xml).
  quota.virsubnet_contain_ipv4_cidr_reservations
    integer    **Definition**:
    Quota of IPv4 CIDR reservations in a subnet.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.virsubnet_contain_ipv6_cidr_reservations
    integer    **Definition**:
    Quota of IPv6 CIDR reservations in a subnet.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.vpc
    integer    **Definition**:
    Quota of VPCs.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online. You can query quotas using the [API v1 for querying quotas](vpc_quota_0001.xml).
  quota.vpc_contain_eni
    integer    **Definition**:
    Quota of elastic network interfaces in a VPC.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.vpc_contain_vip
    integer    **Definition**:
    Quota of virtual IP addresses in a VPC.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  quota.vpc_contain_virsubnet
    integer    **Definition**:
    Quota of subnets in a VPC.
    **Range**:
    The value is an integer. The value **-1** indicates that the quota is not brought online.
  request_id
    string    **Definition**:
    Request ID.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
