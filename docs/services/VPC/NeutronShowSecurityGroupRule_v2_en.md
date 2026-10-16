# NeutronShowSecurityGroupRule

This API is used to query details about a security group rule. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/security-group-rules/{{security_group_rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --security_group_rule_id
    required    string    path    Security group rule ID
```

## Examples

```bash
hcloud VPC NeutronShowSecurityGroupRule/v2 --cli-profile=profileName --security_group_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "security_group_rule": {
    "created_at": "2018-09-20T02:15:34",
    "description": null,
    "direction": "egress",
    "ethertype": "IPv4",
    "id": "1755bc80-cf3a-4f57-8ae9-d9796482ddc0",
    "port_range_max": null,
    "port_range_min": null,
    "project_id": "6fbe9263116a4b68818cf1edce16bc4f",
    "protocol": null,
    "remote_address_group_id": null,
    "remote_group_id": null,
    "remote_ip_prefix": null,
    "security_group_id": "723bc02c-d7f7-49b5-b6ff-d08320f315e2",
    "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
    "updated_at": "2018-09-20T02:15:34"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
