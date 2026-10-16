# ListFirewall

This API is used to query firewalls. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v1/{{project_id}}/firewalls`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Value range: 0 to intmax
    Number of records displayed on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
```

## Examples

```bash
hcloud VPC ListFirewall/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  firewall.[N].admin_state_up
    boolean    Whether to enable the firewall. The value can be true (enabled) or false (disabled). The default value is true.
  firewall.[N].description
    string    Firewall description. The range can contain 0 to 1024 characters.
  firewall.[N].egress_firewall_policy.[N].name
    string    Firewall policy name.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].action
    string    Whether the policy is allowed.
    The value can be allow, deny, or reject.
    The default value is deny.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].description
    string    Firewall rule description
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].destination_ip_address
    string    Destination IPv4 address, IPv6 address, or CIDR block.
    This parameter is mutually exclusive with destination_address_group_id.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].destination_port
    string    Destination port range. The value is an integer, such as 80, or a range separated by colons (:), such as 80:90.
    This parameter is mutually exclusive with destination_multiport.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].enabled
    boolean    Whether to enable the firewall.
    The value can be true (enable) or false (disable).
    The default value is true.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].id
    string    Firewall rule ID.
    This parameter is mandatory when operate_type is set to delete or modify.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].name
    string    Firewall rule name.
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].protocol
    string    IP protocol
    The value can be icmp, tcp, udp, icmpv6, or null.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].source_ip_address
    string    Source IPv4 address, IPv6 address, or CIDR block.
    This parameter is mutually exclusive with source_address_group_id.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].source_port
    string    Source port range. The value is an integer, such as 80, or a range separated by colons (:), such as 80:90.
    This parameter is mutually exclusive with source_multiport.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].ip_version
    integer    IP protocol version. The value can be 4 or 6. The default value is 4.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].operate_type
    string    Operation.
    The value can be add, delete, or modify.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].source_multiport
    string    Source port or port range.
    The value can be a single port, a port range (1-10), or inconsecutive ports separated by commas (1,3,5).
    This parameter is mutually exclusive with source_port. If this parameter is used, the value of source_port will be overwritten.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].destination_multiport
    string    Destination port or port range.
    The value can be a single port, a port range (1-10), or inconsecutive ports separated by commas (1,3,5).
    This parameter is mutually exclusive with destination_port. If this parameter is used, the value of destination_port will be overwritten.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].source_address_group_id
    string    ID of the source address group.
    ID of the available address group
    This parameter is mutually exclusive with source_ip_address. If this parameter is used, the value of source_ip_address will be overwritten.
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].destination_address_group_id
    string    ID of the destination address group.
    ID of the available address group
    This parameter is mutually exclusive with destination_ip_address. If this parameter is used, the value of destination_ip_address will be overwritten.
  firewall.[N].egress_firewall_policy.[N].tenant_id
    string    Project ID
  firewall.[N].egress_firewall_policy.[N].description
    string    Firewall policy description.
  firewall.[N].egress_firewall_policy.[N].shared
    boolean    Whether the network is shared among all projects. Only administrators can use this parameter.
  firewall.[N].egress_firewall_policy.[N].audited
    boolean    Each time the firewall policy or its associated rule is changed, the API sets the value to false. To audit a policy, set this parameter value to true.
  firewall.[N].egress_firewall_policy.[N].id
    string    Firewall policy ID.
  firewall.[N].ingress_firewall_policy.[N].name
    string    Firewall policy name.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].action
    string    Whether the policy is allowed.
    The value can be allow, deny, or reject.
    The default value is deny.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].description
    string    Firewall rule description
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].destination_ip_address
    string    Destination IPv4 address, IPv6 address, or CIDR block.
    This parameter is mutually exclusive with destination_address_group_id.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].destination_port
    string    Destination port range. The value is an integer, such as 80, or a range separated by colons (:), such as 80:90.
    This parameter is mutually exclusive with destination_multiport.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].enabled
    boolean    Whether to enable the firewall.
    The value can be true (enable) or false (disable).
    The default value is true.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].id
    string    Firewall rule ID.
    This parameter is mandatory when operate_type is set to delete or modify.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].name
    string    Firewall rule name.
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].protocol
    string    IP protocol
    The value can be icmp, tcp, udp, icmpv6, or null.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].source_ip_address
    string    Source IPv4 address, IPv6 address, or CIDR block.
    This parameter is mutually exclusive with source_address_group_id.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].source_port
    string    Source port range. The value is an integer, such as 80, or a range separated by colons (:), such as 80:90.
    This parameter is mutually exclusive with source_multiport.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].ip_version
    integer    IP protocol version. The value can be 4 or 6. The default value is 4.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].operate_type
    string    Operation.
    The value can be add, delete, or modify.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].source_multiport
    string    Source port or port range.
    The value can be a single port, a port range (1-10), or inconsecutive ports separated by commas (1,3,5).
    This parameter is mutually exclusive with source_port. If this parameter is used, the value of source_port will be overwritten.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].destination_multiport
    string    Destination port or port range.
    The value can be a single port, a port range (1-10), or inconsecutive ports separated by commas (1,3,5).
    This parameter is mutually exclusive with destination_port. If this parameter is used, the value of destination_port will be overwritten.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].source_address_group_id
    string    ID of the source address group.
    ID of the available address group
    This parameter is mutually exclusive with source_ip_address. If this parameter is used, the value of source_ip_address will be overwritten.
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].destination_address_group_id
    string    ID of the destination address group.
    ID of the available address group
    This parameter is mutually exclusive with destination_ip_address. If this parameter is used, the value of destination_ip_address will be overwritten.
  firewall.[N].ingress_firewall_policy.[N].tenant_id
    string    Project ID
  firewall.[N].ingress_firewall_policy.[N].description
    string    Firewall policy description.
  firewall.[N].ingress_firewall_policy.[N].shared
    boolean    Whether the network is shared among all projects. Only administrators can use this parameter.
  firewall.[N].ingress_firewall_policy.[N].audited
    boolean    Each time the firewall policy or its associated rule is changed, the API sets the value to false. To audit a policy, set this parameter value to true.
  firewall.[N].ingress_firewall_policy.[N].id
    string    Firewall policy ID.
  firewall.[N].id
    string    Resource ID in UUID format.
  firewall.[N].name
    string    Firewall name. The value can contain no more than 255 characters, including digits, letters, underscores (_), hyphens (-), and periods (.).
  firewall.[N].status
    string    Firewall status. The value can be ACTIVE, INACTIVE, ERROR, PENDING_UPDATE, PENDING_DELETE, or PENDING_CREATE.
  firewall.[N].tenant_id
    string    Project ID. Only the administrator can specify tenant_id of other tenants.
  firewall.[N].subnets.[N].name
    string    Subnet name. The value can contain 1 to 64 characters, including digits, letters, underscores (_), hyphens (-), and periods (.).
  firewall.[N].subnets.[N].cidr
    string    The value must be within the VPC CIDR block. The value must be in CIDR format.
  firewall.[N].subnets.[N].gateway_ip
    string    The value must be an IP address in the subnet. The value must be in the IP address format.
  firewall.[N].subnets.[N].dhcp_enable
    boolean    Whether DHCP is enabled for the subnet. The value can be true (enable) or false (disable). If this parameter is left blank, the system automatically sets it to true by default.
  firewall.[N].subnets.[N].primary_dns
    string    IP address of DNS server 1 on the subnet. The value must be an IP address.
  firewall.[N].subnets.[N].secondary_dns
    string    IP address of DNS server 2 on the subnet. The value must be an IP address.
  firewall.[N].subnets.[N].availability_zone
    string    AZ that the subnet belongs to. The value must be an existing AZ in the system.
  firewall.[N].subnets.[N].vpc_id
    string    ID of the VPC that the subnet belongs to.
  firewall.[N].subnets.[N].status
    string    Subnet status. The value can be ACTIVE, DOWN, UNKNOWN, or ERROR.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewalls": [
    {
      "admin_state_up": true,
      "description": "",
      "egress_firewall_policy": {
        "id": "6acdd056-356c-4f23-8789-6f0903d14a2e"
      },
      "id": "2daad248-4ff8-4d19-9cdd-35c6de524374",
      "ingress_firewall_policy": {
        "id": "19e603ae-65a3-4fea-b48c-1fc5931d0a8c"
      },
      "name": "jp-fw-test",
      "status": "INACTIVE",
      "subnets": [],
      "tenant_id": "26ae5181a416420998eb2093aaed84d9"
    },
    {
      "admin_state_up": true,
      "description": "",
      "egress_firewall_policy": {
        "id": "04d3a78e-349c-40b4-bbfa-9f0f002646ad"
      },
      "id": "f33cbc5d-8512-4779-af4d-bffad8a0a052",
      "ingress_firewall_policy": {
        "id": "820477df-6033-4026-b3d2-d9271d66d36a"
      },
      "name": "fw-zwx",
      "status": "INACTIVE",
      "subnets": [],
      "tenant_id": "26ae5181a416420998eb2093aaed84d9"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
