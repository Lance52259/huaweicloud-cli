# CreateSecurityGroup

This API is used to create a security group. 

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v1/{{project_id}}/security-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --security_group.name
    required    string    body    Security group name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --security_group.enterprise_project_id
    optional    string    body    Enterprise project ID. When creating a security group, associate the enterprise project ID with the security group.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
    Default value: 0
  --security_group.vpc_id
    optional    string    body    ID of the VPC that is associated with the security group.
```

## Examples

```bash
hcloud VPC CreateSecurityGroup/v2 --cli-profile=profileName --project_id=value --security_group.name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  security_group.name
    string    Security group name
  security_group.description
    string    Security group description
  security_group.id
    string    Security group ID, which uniquely identifies the security group.
  security_group.vpc_id
    string    ID of the VPC that is associated with the security group.
  security_group.enterprise_project_id
    string    Enterprise project ID.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  security_group.security_group_rules.[N].id
    string    Security group rule ID
  security_group.security_group_rules.[N].description
    string    Security group rule description.
    The value is a string of no more than 255 characters that can contain letters and digits.
  security_group.security_group_rules.[N].security_group_id
    string    Security group ID
  security_group.security_group_rules.[N].direction
    string    Direction of access control.
    The value can be:
    - egress: outbound
    - ingress: inbound
  security_group.security_group_rules.[N].ethertype
    string    IP protocol version.
    The value can be IPv4 or IPv6.
  security_group.security_group_rules.[N].protocol
    string    Protocol type.
    The value can be tcp, udp, icmp or an IP protocol number (0 to 255).
    If the parameter is left blank, all protocols are supported.
  security_group.security_group_rules.[N].port_range_min
    integer    Start port number.
    The value ranges from 1 to 65535.
    The value cannot be greater than the port_range_max value. An empty value indicates all ports. If the protocol is icmp, the value range is shown in the [ICMP-Port Range Relationship Table.](https://support.huaweicloud.com/en-us/api-vpc/vpc_api_0009.html).
  security_group.security_group_rules.[N].port_range_max
    integer    End port number.
    The value ranges from 1 to 65535.
    The value cannot be smaller than the port_range_min value. An empty value indicates all ports. If the protocol is icmp, the value range is shown in the [ICMP-Port Range Relationship Table.](https://support.huaweicloud.com/en-us/api-vpc/vpc_api_0009.html).
  security_group.security_group_rules.[N].remote_ip_prefix
    string    Remote IP address. If direction is set to egress, the parameter specifies the source IP address. If direction is set to ingress, the parameter specifies the destination IP address.
    The value is an IP address or a CIDR block.
    The parameter is exclusive with parameter remote_group_id and remote_address_group_id.
  security_group.security_group_rules.[N].remote_group_id
    string    ID of the peer security group.
    The value is exclusive with parameter remote_ip_prefix and remote_address_group_id.
  security_group.security_group_rules.[N].remote_address_group_id
    string    ID of the remote address group
    The value is exclusive with parameter remote_ip_prefix and remote_group_id.
  security_group.security_group_rules.[N].tenant_id
    string    ID of the project that the security group belongs to.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_group": {
    "description": "",
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "id": "16b6e77a-08fa-42c7-aa8b-106c048884e6",
    "name": "sg-01",
    "security_group_rules": [
      {
        "description": "",
        "direction": "egress",
        "ethertype": "IPv4",
        "id": "369e6499-b2cb-4126-972a-97e589692c62",
        "security_group_id": "16b6e77a-08fa-42c7-aa8b-106c048884e6"
      },
      {
        "description": "",
        "direction": "ingress",
        "ethertype": "IPv4",
        "id": "0222556c-6556-40ad-8aac-9fd5d3c06171",
        "remote_group_id": "16b6e77a-08fa-42c7-aa8b-106c048884e6",
        "security_group_id": "16b6e77a-08fa-42c7-aa8b-106c048884e6"
      }
    ],
    "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
