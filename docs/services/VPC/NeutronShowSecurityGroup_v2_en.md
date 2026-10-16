# NeutronShowSecurityGroup

This API is used to query details about a security group.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/security-groups/{{security_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --security_group_id
    required    string    path    Security group ID
```

## Examples

```bash
hcloud VPC NeutronShowSecurityGroup/v2 --cli-profile=profileName --security_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  security_group.description
    string    Security group description.
    The value can contain no more than 255 characters.
  security_group.id
    string    Security group ID
  security_group.name
    string    Security group name.
    The value can contain no more than 255 characters.
  security_group.security_group_rules.[N].description
    string    Security group rule description
  security_group.security_group_rules.[N].direction
    string    Access control direction.
    The value can be ingress or egress.
  security_group.security_group_rules.[N].ethertype
    string    Network type.
    The value can be IPv4 or IPv6.
  security_group.security_group_rules.[N].id
    string    Security group rule ID. This parameter is optional when you query security group rules.
  security_group.security_group_rules.[N].port_range_max
    integer    Maximum port number.
    If the ICMP protocol is used, the value is the ICMP code.
  security_group.security_group_rules.[N].port_range_min
    integer    Minimum port number.
    If the ICMP protocol is used, this parameter indicates the ICMP type. When the TCP or UDP protocol is used, both port_range_max and port_range_min must be specified, and the port_range_max value must be greater than the port_range_min value. When the ICMP protocol is used, if you specify the ICMP code (port_range_max), you must also specify the ICMP type (port_range_min).
  security_group.security_group_rules.[N].protocol
    string    TCP, UDP, ICMP, ICMPv6 or IP protocol number (0–255).
    When the protocol is ICMPv6, IP version should be IPv6. When the protocol is ICMP, IP version should be IPv4.
  security_group.security_group_rules.[N].remote_group_id
    string    Peer ID of the security group.
  security_group.security_group_rules.[N].remote_ip_prefix
    string    Peer IP address range.
  security_group.security_group_rules.[N].remote_address_group_id
    string    ID of the remote address group
    The value is exclusive with parameter remote_ip_prefix and remote_group_id.
  security_group.security_group_rules.[N].security_group_id
    string    Security group ID.
  security_group.security_group_rules.[N].tenant_id
    string    Project ID
  security_group.security_group_rules.[N].project_id
    string    Project ID
  security_group.security_group_rules.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  security_group.security_group_rules.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  security_group.tenant_id
    string    Project ID
  security_group.project_id
    string    Project ID
  security_group.created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  security_group.updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_group": {
    "created_at": "2018-09-12T08:24:14",
    "description": "",
    "id": "0431c9c5-1660-42e0-8a00-134bec7f03e2",
    "name": "sg-ad3f",
    "project_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
    "security_group_rules": [
      {
        "description": null,
        "direction": "ingress",
        "ethertype": "IPv4",
        "id": "d90e55ba-23bd-4d97-b722-8cb6fb485d69",
        "port_range_max": null,
        "port_range_min": null,
        "protocol": null,
        "remote_group_id": "0431c9c5-1660-42e0-8a00-134bec7f03e2",
        "remote_ip_prefix": null,
        "security_group_id": "0431c9c5-1660-42e0-8a00-134bec7f03e2",
        "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
      },
      {
        "description": null,
        "direction": "egress",
        "ethertype": "IPv4",
        "id": "aecff4d4-9ce9-489c-86a3-803aedec65f7",
        "port_range_max": null,
        "port_range_min": null,
        "protocol": null,
        "remote_group_id": null,
        "remote_ip_prefix": null,
        "security_group_id": "0431c9c5-1660-42e0-8a00-134bec7f03e2",
        "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
      }
    ],
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
    "updated_at": "2018-09-12T08:24:14"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
