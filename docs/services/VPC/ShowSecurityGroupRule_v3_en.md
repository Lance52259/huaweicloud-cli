# ShowSecurityGroupRule

This API is used to query details about a security group rule.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/security-group-rules/{{security_group_rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --security_group_rule_id
    required    string    path    Security group rule ID
```

## Examples

```bash
hcloud VPC ShowSecurityGroupRule/v3 --cli-profile=profileName --project_id=value --security_group_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID
  security_group_rule.id
    string    Security group rule ID, which uniquely identifies the security group rule.
    The value is in UUID format with hyphens (-).
  security_group_rule.description
    string    Provides supplementary information about the security group.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  security_group_rule.security_group_id
    string    ID of the security group to which the security group rule belongs.
  security_group_rule.direction
    string    Inbound or outbound direction of a security group rule.
    The value can be ingress (inbound direction) or egress (outbound direction).
  security_group_rule.protocol
    string    Protocol type.
    The value can be icmp, tcp, udp, icmpv6 or an IP protocol number.
    If the parameter is left blank, all protocols are supported. When the protocol is icmpv6, IP version should be IPv6. When the protocol is icmp, IP version should be IPv4.
  security_group_rule.ethertype
    string    IP protocol version.
    The value can be IPv4 or IPv6.
    If you do not set this parameter, IPv4 is used by default.
  security_group_rule.multiport
    string    Port or port range.
    The value can be a single port (80), a port range (1-30), or inconsecutive ports separated by commas (22,3389,80).
  security_group_rule.action
    string    Action of the security group rule.
    The value can be allow or deny.
    The default value is deny.
  security_group_rule.priority
    integer    Rule priority.
    The value is from 1 to 100. The value 1 indicates the highest priority.
  security_group_rule.remote_group_id
    string    ID of the remote security group.
    Value range: ID of an existing security group.
    The parameter is exclusive with parameters remote_ip_prefix and remote_address_group_id.
  security_group_rule.remote_ip_prefix
    string    Remote IP address. If direction is set to egress, the parameter specifies the source IP address. If direction is set to ingress, the parameter specifies the destination IP address.
    The value is an IP address or a CIDR block.
    The parameter is exclusive with parameters remote_group_id and remote_address_group_id.
  security_group_rule.remote_address_group_id
    string    ID of the remote IP address group.
    Value range: ID of an existing IP address group.
    The parameter is exclusive with parameters remote_ip_prefix and remote_group_id.
  security_group_rule.created_at
    string    Time when the security group rule is created.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_group_rule.updated_at
    string    Time when the security group rule is updated.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_group_rule.project_id
    string    ID of the project to which the security group rule belongs.
  security_group_rule.enabled
    boolean    Whether to enable a security group rule.
    Value range: true or false.
    Default value: true.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "034c4840bde0b1263a4b2e66fbd74d5f",
  "security_group_rule": {
    "action": "allow",
    "created_at": "2020-08-13T07:12:36Z",
    "description": "security group rule description",
    "direction": "ingress",
    "enabled": true,
    "ethertype": "IPv4",
    "id": "f626eb24-d8bd-4d26-ae0b-c16bb65730cb",
    "multiport": "333",
    "priority": 1,
    "project_id": "060576782980d5762f9ec014dd2f1148",
    "protocol": "tcp",
    "remote_address_group_id": null,
    "remote_group_id": null,
    "remote_ip_prefix": "10.10.0.0/16",
    "security_group_id": "0552091e-b83a-49dd-88a7-4a5c86fd9ec3",
    "updated_at": "2020-08-13T07:12:36Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
