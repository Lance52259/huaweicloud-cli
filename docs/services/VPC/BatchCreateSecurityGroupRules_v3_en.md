# BatchCreateSecurityGroupRules

This API is used to batch create security group rules in a specified security group

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/vpc/security-groups/{{security_group_id}}/security-group-rules/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --security_group_id
    required    string    path    Security Group ID
  --security_group_rules.[N].direction
    required    string    body    Inbound or outbound direction of a security group rule.
    The value can be ingress (inbound direction) or egress (outbound direction).
  --dry_run
    optional    boolean    body    Whether to only check the request.
    The value can be:
    -true: A check request will be sent and no security group rule will be created. Check items include mandatory parameters, request format, and constraints. If the check fails, an error will be returned. If the check succeeds, response code 202 will be returned.
    -false (default value): A request will be sent and a security group rule will be created.
  --ignore_duplicate
    optional    boolean    body    Whether to ignore duplicate security group rules during creation.
    The default value is false.
  --security_group_rules.[N].action
    optional    string    body    Action of the security group rule.
    The value can be allow or deny.
    The default value is allow.
  --security_group_rules.[N].description
    optional    string    body    Provides supplementary information about the security group.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --security_group_rules.[N].enabled
    optional    boolean    body    Whether to enable a security group rule.
    Value range: true or false.
    Default value: true.
  --security_group_rules.[N].ethertype
    optional    string    body    IP protocol version.
    The value can be IPv4 or IPv6.
    If you do not set this parameter, IPv4 is used by default.
  --security_group_rules.[N].multiport
    optional    string    body    Port or port range.
    The value can be a single port (80), a port range (1-30), or inconsecutive ports separated by commas (22,3389,80).
    The port is from 1 to 65535.
  --security_group_rules.[N].priority
    optional    integer    body    Rule priority in a security group.
    The value is from 1 to 100. The value 1 indicates the highest priority.
    The default value is 100.
  --security_group_rules.[N].protocol
    optional    string    body    Protocol type.
    The value can be icmp, tcp, udp, icmpv6 or an IP protocol number (0 to 255).
    If the parameter is left blank, all protocols are supported. When the protocol is icmpv6, IP version should be IPv6. When the protocol is icmp, IP version should be IPv4.
  --security_group_rules.[N].remote_address_group_id
    optional    string    body    ID of the remote IP address group.
    Value range: ID of an existing IP address group.
    The parameter is exclusive with parameters remote_ip_prefix and remote_group_id.
  --security_group_rules.[N].remote_group_id
    optional    string    body    ID of the remote security group.
    Value range: ID of an existing security group.
    The parameter is exclusive with parameters remote_ip_prefix and remote_address_group_id.
  --security_group_rules.[N].remote_ip_prefix
    optional    string    body    Remote IP address. If direction is set to egress, the parameter specifies the source IP address. If direction is set to ingress, the parameter specifies the destination IP address.
    The value is an IP address or a CIDR block.
    The parameter is exclusive with parameters remote_group_id and remote_address_group_id.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC BatchCreateSecurityGroupRules/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC BatchCreateSecurityGroupRules/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "ignore_duplicate": true,
    "security_group_rules": [
      {
        "action": "string",
        "description": "string",
        "direction": "string",
        "enabled": true,
        "ethertype": "string",
        "multiport": "string",
        "priority": 0,
        "protocol": "string",
        "remote_address_group_id": "string",
        "remote_group_id": "string",
        "remote_ip_prefix": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "security_group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC BatchCreateSecurityGroupRules/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  security_group_rules.[N].id
    string    Security group rule ID, which uniquely identifies the security group rule.
    The value is in UUID format with hyphens (-).
  security_group_rules.[N].description
    string    Provides supplementary information about the security group.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  security_group_rules.[N].security_group_id
    string    ID of the security group to which the security group rule belongs.
  security_group_rules.[N].direction
    string    Inbound or outbound direction of a security group rule.
    The value can be ingress (inbound direction) or egress (outbound direction).
  security_group_rules.[N].protocol
    string    Protocol type.
    The value can be icmp, tcp, udp, icmpv6 or an IP protocol number.
    If the parameter is left blank, all protocols are supported. When the protocol is icmpv6, IP version should be IPv6. When the protocol is icmp, IP version should be IPv4.
  security_group_rules.[N].ethertype
    string    IP protocol version.
    The value can be IPv4 or IPv6.
    If you do not set this parameter, IPv4 is used by default.
  security_group_rules.[N].multiport
    string    Port or port range.
    The value can be a single port (80), a port range (1-30), or inconsecutive ports separated by commas (22,3389,80).
  security_group_rules.[N].action
    string    Action of the security group rule.
    The value can be allow or deny.
    The default value is deny.
  security_group_rules.[N].priority
    integer    Rule priority.
    The value is from 1 to 100. The value 1 indicates the highest priority.
  security_group_rules.[N].remote_group_id
    string    ID of the remote security group.
    Value range: ID of an existing security group.
    The parameter is exclusive with parameters remote_ip_prefix and remote_address_group_id.
  security_group_rules.[N].remote_ip_prefix
    string    Remote IP address. If direction is set to egress, the parameter specifies the source IP address. If direction is set to ingress, the parameter specifies the destination IP address.
    The value is an IP address or a CIDR block.
    The parameter is exclusive with parameters remote_group_id and remote_address_group_id.
  security_group_rules.[N].remote_address_group_id
    string    ID of the remote IP address group.
    Value range: ID of an existing IP address group.
    The parameter is exclusive with parameters remote_ip_prefix and remote_group_id.
  security_group_rules.[N].created_at
    string    Time when the security group rule is created.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_group_rules.[N].updated_at
    string    Time when the security group rule is updated.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_group_rules.[N].project_id
    string    ID of the project to which the security group rule belongs.
  security_group_rules.[N].enabled
    boolean    Whether to enable a security group rule.
    Value range: true or false.
    Default value: true.
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "f1ae2c6f9e94babf077cd3b3e1570c81",
  "security_group_rules": [
    {
      "action": "allow",
      "created_at": "2023-04-28T04:08:52Z",
      "description": "",
      "direction": "ingress",
      "enabled": true,
      "ethertype": "IPv4",
      "id": "abef369b-d646-4b8a-9f44-fcd248a6c421",
      "multiport": "22",
      "priority": 1,
      "project_id": "5f6387106c2048b589b369d96c2f23a2",
      "protocol": "tcp",
      "remote_address_group_id": null,
      "remote_group_id": null,
      "remote_ip_prefix": "117.78.12.122/32",
      "security_group_id": "15457509-18f9-4387-bae6-d4ed1898b301",
      "updated_at": "2023-04-28T04:08:52Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
