# NeutronCreateSecurityGroupRule

This API is used to create a security group rule.

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v2.0/security-group-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --security_group_rule.direction
    required    string    body    Access control direction specified in the security group rule.
    The value can be ingress or egress.
  --security_group_rule.security_group_id
    required    string    body    Security group ID.
  --security_group_rule.description
    optional    string    body    Security group rule description.
    The value can contain no more than 255 characters.
  --security_group_rule.ethertype
    optional    string    body    Network type of the security group rule.
    The value can be IPv4 or IPv6.
  --security_group_rule.port_range_max
    optional    integer    body    Maximum port number. When ICMP is used, the value is the ICMP code.
  --security_group_rule.port_range_min
    optional    integer    body    function declaration: Minimum port number. When ICMP is used, the value is the ICMP type.
    constraint condition: When the TCP or UDP protocol is used, both port_range_max and port_range_min must be specified, and the port_range_max value must be greater than the port_range_min value. When the ICMP protocol is used, if you specify the ICMP code (port_range_max), you must also specify the ICMP type (port_range_min).
  --security_group_rule.protocol
    optional    string    body    TCP, UDP, ICMP, ICMPv6 or IP protocol number (0–255).
    When the protocol is ICMPv6, IP version should be IPv6. When the protocol is ICMP, IP version should be IPv4.
  --security_group_rule.remote_address_group_id
    optional    string    body    ID of the remote address group
    The value is exclusive with parameter remote_ip_prefix and remote_group_id.
  --security_group_rule.remote_group_id
    optional    string    body    ID of the destination security group.
  --security_group_rule.remote_ip_prefix
    optional    string    body    Destination IP address range.
    The value can be a CIDR block, for example, 10.10.0.0/16.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronCreateSecurityGroupRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronCreateSecurityGroupRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "security_group_rule": {
      "description": "string",
      "direction": "ingress",
      "ethertype": "IPv4",
      "port_range_max": 0,
      "port_range_min": 0,
      "protocol": "string",
      "remote_address_group_id": "string",
      "remote_group_id": "string",
      "remote_ip_prefix": "string",
      "security_group_id": "string"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronCreateSecurityGroupRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  security_group_rule.description
    string    Security group rule description
  security_group_rule.direction
    string    Access control direction.
    The value can be ingress or egress.
  security_group_rule.ethertype
    string    Network type.
    The value can be IPv4 or IPv6.
  security_group_rule.id
    string    Security group rule ID. This parameter is optional when you query security group rules.
  security_group_rule.port_range_max
    integer    Maximum port number.
    If the ICMP protocol is used, the value is the ICMP code.
  security_group_rule.port_range_min
    integer    Minimum port number.
    If the ICMP protocol is used, this parameter indicates the ICMP type. When the TCP or UDP protocol is used, both port_range_max and port_range_min must be specified, and the port_range_max value must be greater than the port_range_min value. When the ICMP protocol is used, if you specify the ICMP code (port_range_max), you must also specify the ICMP type (port_range_min).
  security_group_rule.protocol
    string    TCP, UDP, ICMP, ICMPv6 or IP protocol number (0–255).
    When the protocol is ICMPv6, IP version should be IPv6. When the protocol is ICMP, IP version should be IPv4.
  security_group_rule.remote_group_id
    string    Peer ID of the security group.
  security_group_rule.remote_ip_prefix
    string    Peer IP address range.
  security_group_rule.remote_address_group_id
    string    ID of the remote address group
    The value is exclusive with parameter remote_ip_prefix and remote_group_id.
  security_group_rule.security_group_id
    string    Security group ID.
  security_group_rule.tenant_id
    string    Project ID
  security_group_rule.project_id
    string    Project ID
  security_group_rule.created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  security_group_rule.updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "security_group_rule": {
    "created_at": "2018-09-20T02:15:34",
    "description": null,
    "direction": "egress",
    "ethertype": "IPv4",
    "id": "7c336b04-1603-4911-a6f4-f2af1d9a0488",
    "port_range_max": null,
    "port_range_min": null,
    "project_id": "6fbe9263116a4b68818cf1edce16bc4f",
    "protocol": "tcp",
    "remote_address_group_id": null,
    "remote_group_id": null,
    "remote_ip_prefix": "10.10.0.0/24",
    "security_group_id": "5cb9c1ee-00e0-4d0f-9623-55463cd26ff8",
    "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
    "updated_at": "2018-09-20T02:15:34"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
