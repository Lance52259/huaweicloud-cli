# UpdateFirewall

This API is used to update a firewall. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/firewalls/{{firewall_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --firewall_id
    required    string    path    Firewall ID
  --firewall.name
    required    string    body    Firewall name. The value can contain no more than 255 characters, including digits, letters, underscores (_), hyphens (-), and periods (.).
  --firewall.admin_state_up
    optional    boolean    body    Whether to enable the firewall. The value can be true or false. The default value is true.
  --firewall.description
    optional    string    body    Firewall description. The range can contain 0 to 1024 characters.
  --firewall.subnets.id
    optional    string    body    Subnet ID, which uniquely identifies the subnet.
  --firewall.subnets.vpc_id
    optional    string    body    ID of the VPC that the subnet belongs to.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC UpdateFirewall/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC UpdateFirewall/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "firewall": {
      "admin_state_up": true,
      "description": "string",
      "name": "string",
      "subnets": {
        "id": "string",
        "vpc_id": "string"
      }
    }
  },
  "path": {
    "firewall_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC UpdateFirewall/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  firewall.admin_state_up
    boolean    Whether to enable the firewall. The value can be true (enabled) or false (disabled). The default value is true.
  firewall.description
    string    Firewall description. The range can contain 0 to 1024 characters.
  firewall.egress_firewall_policy.[N].name
    string    Firewall policy name.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].action
    string    Whether the policy is allowed.
    The value can be allow, deny, or reject.
    The default value is deny.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].description
    string    Firewall rule description
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  firewall.egress_firewall_policy.[N].firewall_rules.[N].destination_ip_address
    string    Destination IPv4 address, IPv6 address, or CIDR block.
    This parameter is mutually exclusive with destination_address_group_id.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].destination_port
    string    Destination port range. The value is an integer, such as 80, or a range separated by colons (:), such as 80:90.
    This parameter is mutually exclusive with destination_multiport.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].enabled
    boolean    Whether to enable the firewall.
    The value can be true (enable) or false (disable).
    The default value is true.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].id
    string    Firewall rule ID.
    This parameter is mandatory when operate_type is set to delete or modify.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].name
    string    Firewall rule name.
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  firewall.egress_firewall_policy.[N].firewall_rules.[N].protocol
    string    IP protocol
    The value can be icmp, tcp, udp, icmpv6, or null.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].source_ip_address
    string    Source IPv4 address, IPv6 address, or CIDR block.
    This parameter is mutually exclusive with source_address_group_id.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].source_port
    string    Source port range. The value is an integer, such as 80, or a range separated by colons (:), such as 80:90.
    This parameter is mutually exclusive with source_multiport.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].ip_version
    integer    IP protocol version. The value can be 4 or 6. The default value is 4.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].operate_type
    string    Operation.
    The value can be add, delete, or modify.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].source_multiport
    string    Source port or port range.
    The value can be a single port, a port range (1-10), or inconsecutive ports separated by commas (1,3,5).
    This parameter is mutually exclusive with source_port. If this parameter is used, the value of source_port will be overwritten.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].destination_multiport
    string    Destination port or port range.
    The value can be a single port, a port range (1-10), or inconsecutive ports separated by commas (1,3,5).
    This parameter is mutually exclusive with destination_port. If this parameter is used, the value of destination_port will be overwritten.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].source_address_group_id
    string    ID of the source address group.
    ID of the available address group
    This parameter is mutually exclusive with source_ip_address. If this parameter is used, the value of source_ip_address will be overwritten.
  firewall.egress_firewall_policy.[N].firewall_rules.[N].destination_address_group_id
    string    ID of the destination address group.
    ID of the available address group
    This parameter is mutually exclusive with destination_ip_address. If this parameter is used, the value of destination_ip_address will be overwritten.
  firewall.egress_firewall_policy.[N].tenant_id
    string    Project ID
  firewall.egress_firewall_policy.[N].description
    string    Firewall policy description.
  firewall.egress_firewall_policy.[N].shared
    boolean    Whether the network is shared among all projects. Only administrators can use this parameter.
  firewall.egress_firewall_policy.[N].audited
    boolean    Each time the firewall policy or its associated rule is changed, the API sets the value to false. To audit a policy, set this parameter value to true.
  firewall.egress_firewall_policy.[N].id
    string    Firewall policy ID.
  firewall.ingress_firewall_policy.[N].name
    string    Firewall policy name.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].action
    string    Whether the policy is allowed.
    The value can be allow, deny, or reject.
    The default value is deny.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].description
    string    Firewall rule description
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].destination_ip_address
    string    Destination IPv4 address, IPv6 address, or CIDR block.
    This parameter is mutually exclusive with destination_address_group_id.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].destination_port
    string    Destination port range. The value is an integer, such as 80, or a range separated by colons (:), such as 80:90.
    This parameter is mutually exclusive with destination_multiport.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].enabled
    boolean    Whether to enable the firewall.
    The value can be true (enable) or false (disable).
    The default value is true.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].id
    string    Firewall rule ID.
    This parameter is mandatory when operate_type is set to delete or modify.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].name
    string    Firewall rule name.
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].protocol
    string    IP protocol
    The value can be icmp, tcp, udp, icmpv6, or null.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].source_ip_address
    string    Source IPv4 address, IPv6 address, or CIDR block.
    This parameter is mutually exclusive with source_address_group_id.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].source_port
    string    Source port range. The value is an integer, such as 80, or a range separated by colons (:), such as 80:90.
    This parameter is mutually exclusive with source_multiport.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].ip_version
    integer    IP protocol version. The value can be 4 or 6. The default value is 4.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].operate_type
    string    Operation.
    The value can be add, delete, or modify.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].source_multiport
    string    Source port or port range.
    The value can be a single port, a port range (1-10), or inconsecutive ports separated by commas (1,3,5).
    This parameter is mutually exclusive with source_port. If this parameter is used, the value of source_port will be overwritten.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].destination_multiport
    string    Destination port or port range.
    The value can be a single port, a port range (1-10), or inconsecutive ports separated by commas (1,3,5).
    This parameter is mutually exclusive with destination_port. If this parameter is used, the value of destination_port will be overwritten.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].source_address_group_id
    string    ID of the source address group.
    ID of the available address group
    This parameter is mutually exclusive with source_ip_address. If this parameter is used, the value of source_ip_address will be overwritten.
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].destination_address_group_id
    string    ID of the destination address group.
    ID of the available address group
    This parameter is mutually exclusive with destination_ip_address. If this parameter is used, the value of destination_ip_address will be overwritten.
  firewall.ingress_firewall_policy.[N].tenant_id
    string    Project ID
  firewall.ingress_firewall_policy.[N].description
    string    Firewall policy description.
  firewall.ingress_firewall_policy.[N].shared
    boolean    Whether the network is shared among all projects. Only administrators can use this parameter.
  firewall.ingress_firewall_policy.[N].audited
    boolean    Each time the firewall policy or its associated rule is changed, the API sets the value to false. To audit a policy, set this parameter value to true.
  firewall.ingress_firewall_policy.[N].id
    string    Firewall policy ID.
  firewall.id
    string    Resource ID in UUID format.
  firewall.name
    string    Firewall name. The value can contain no more than 255 characters, including digits, letters, underscores (_), hyphens (-), and periods (.).
  firewall.status
    string    Firewall status. The value can be ACTIVE, INACTIVE, ERROR, PENDING_UPDATE, PENDING_DELETE, or PENDING_CREATE.
  firewall.tenant_id
    string    Project ID. Only the administrator can specify tenant_id of other tenants.
  firewall.subnets.[N].name
    string    Subnet name. The value can contain 1 to 64 characters, including digits, letters, underscores (_), hyphens (-), and periods (.).
  firewall.subnets.[N].cidr
    string    The value must be within the VPC CIDR block. The value must be in CIDR format.
  firewall.subnets.[N].gateway_ip
    string    The value must be an IP address in the subnet. The value must be in the IP address format.
  firewall.subnets.[N].dhcp_enable
    boolean    Whether DHCP is enabled for the subnet. The value can be true (enable) or false (disable). If this parameter is left blank, the system automatically sets it to true by default.
  firewall.subnets.[N].primary_dns
    string    IP address of DNS server 1 on the subnet. The value must be an IP address.
  firewall.subnets.[N].secondary_dns
    string    IP address of DNS server 2 on the subnet. The value must be an IP address.
  firewall.subnets.[N].availability_zone
    string    AZ that the subnet belongs to. The value must be an existing AZ in the system.
  firewall.subnets.[N].vpc_id
    string    ID of the VPC that the subnet belongs to.
  firewall.subnets.[N].status
    string    Subnet status. The value can be ACTIVE, DOWN, UNKNOWN, or ERROR.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewall": {
    "admin_state_up": "true",
    "description": "test fw1",
    "egress_firewall_policy": [
      {
        "audited": "false",
        "description": "",
        "firewall_rules": [
          {
            "action": "allow",
            "destination_ip_address": "4.xx.xx.4/32",
            "destination_port": "30-100",
            "enabled": "true",
            "protocol": "tcp",
            "source_ip_address": " 2.xx.xx.3/32",
            "source_port": "1-100"
          }
        ],
        "id": "c69933c1-b472-44f9-8226-30dc4ffd454c",
        "name": "test-policy",
        "public": "false",
        "tenant_id": "45977fa2dbd7482098dd68d0d8970117"
      }
    ],
    "enabled": "true",
    "id": "3b0ef8f4-82c7-44d4-a4fb-6177f9a21977",
    "ingress_firewall_policy": [],
    "name": "FW1",
    "ports": [
      "650bfd2f-7766-4a0d-839f-218f33e16998"
    ],
    "public": "true",
    "status": "PENDING_CREATE",
    "subnets": [
      {
        "availability_zone": "aa-bb-cc",
        "cidr": "192.168.20.0/24",
        "dhcp_enable": "true",
        "gateway_ip": "192.168.20.1",
        "name": "subnet",
        "primary_dns": "114.xx.xx.114",
        "secondary_dns": "114.xx.xx.115",
        "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
      }
    ],
    "tenant_id": "45977fa2dbd7482098dd68d0d8970117"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
