# CreateSecurityGroupRule

This API is used to create a security group rule. 

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v1/{{project_id}}/security-group-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --security_group_rule.direction
    required    string    body    Direction of access control.
    The value can be:
    - egress: outbound
    - ingress: inbound
  --security_group_rule.security_group_id
    required    string    body    Security group ID
  --security_group_rule.description
    optional    string    body    Security group rule description.
    The value is a string of no more than 255 characters that can contain letters and digits.
  --security_group_rule.ethertype
    optional    string    body    IP protocol version.
    The value can be IPv4 or IPv6.
    The default value is IPv4.
  --security_group_rule.port_range_max
    optional    integer    body    End port number.
    The value ranges from 1 to 65535.
    If the protocol is not icmp, the value cannot be smaller than the port_range_min value. An empty value indicates all ports. If the protocol is icmp, the value range is shown in the [ICMP-Port Range Relationship Table.](https://support.huaweicloud.com/en-us/api-vpc/vpc_api_0009.html).
  --security_group_rule.port_range_min
    optional    integer    body    Start port number.
    The value ranges from 1 to 65535.
    The value cannot be greater than the port_range_max value. An empty value indicates all ports. If the protocol is icmp, the value range is shown in the [ICMP-Port Range Relationship Table.](https://support.huaweicloud.com/en-us/api-vpc/vpc_api_0009.html).
  --security_group_rule.protocol
    optional    string    body    Protocol type.
    The value can be tcp, udp, icmp or an IP protocol number (0 to 255).
    If the parameter is left blank, all protocols are supported.
  --security_group_rule.remote_address_group_id
    optional    string    body    ID of the remote address group.
    The value is exclusive with parameter remote_ip_prefix and remote_group_id.
  --security_group_rule.remote_group_id
    optional    string    body    ID of the peer security group.
    The value is exclusive with parameter remote_ip_prefix and remote_address_group_id.
  --security_group_rule.remote_ip_prefix
    optional    string    body    Remote IP address. If direction is set to egress, the parameter specifies the source IP address. If direction is set to ingress, the parameter specifies the destination IP address.
    The value is an IP address or a CIDR block.
    The parameter is exclusive with parameter remote_group_id and remote_address_group_id.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC CreateSecurityGroupRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreateSecurityGroupRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "security_group_rule": {
      "description": "string",
      "direction": "string",
      "ethertype": "string",
      "port_range_max": 0,
      "port_range_min": 0,
      "protocol": "string",
      "remote_address_group_id": "string",
      "remote_group_id": "string",
      "remote_ip_prefix": "string",
      "security_group_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC CreateSecurityGroupRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  security_group_rule.id
    string    Security group rule ID
  security_group_rule.description
    string    Security group rule description.
    The value is a string of no more than 255 characters that can contain letters and digits.
  security_group_rule.security_group_id
    string    Security group ID
  security_group_rule.direction
    string    Direction of access control.
    The value can be:
    - egress: outbound
    - ingress: inbound
  security_group_rule.ethertype
    string    IP protocol version.
    The value can be IPv4 or IPv6.
  security_group_rule.protocol
    string    Protocol type.
    The value can be tcp, udp, icmp or an IP protocol number (0 to 255).
    If the parameter is left blank, all protocols are supported.
  security_group_rule.port_range_min
    integer    Start port number.
    The value ranges from 1 to 65535.
    The value cannot be greater than the port_range_max value. An empty value indicates all ports. If the protocol is icmp, the value range is shown in the [ICMP-Port Range Relationship Table.](https://support.huaweicloud.com/en-us/api-vpc/vpc_api_0009.html).
  security_group_rule.port_range_max
    integer    End port number.
    The value ranges from 1 to 65535.
    The value cannot be smaller than the port_range_min value. An empty value indicates all ports. If the protocol is icmp, the value range is shown in the [ICMP-Port Range Relationship Table.](https://support.huaweicloud.com/en-us/api-vpc/vpc_api_0009.html).
  security_group_rule.remote_ip_prefix
    string    Remote IP address. If direction is set to egress, the parameter specifies the source IP address. If direction is set to ingress, the parameter specifies the destination IP address.
    The value is an IP address or a CIDR block.
    The parameter is exclusive with parameter remote_group_id and remote_address_group_id.
  security_group_rule.remote_group_id
    string    ID of the peer security group.
    The value is exclusive with parameter remote_ip_prefix and remote_address_group_id.
  security_group_rule.remote_address_group_id
    string    ID of the remote address group
    The value is exclusive with parameter remote_ip_prefix and remote_group_id.
  security_group_rule.tenant_id
    string    ID of the project that the security group belongs to.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "security_group_rule": {
    "description": "",
    "direction": "ingress",
    "ethertype": "IPv4",
    "id": "2bc0accf-312e-429a-956e-e4407625eb62",
    "port_range_max": 80,
    "port_range_min": 80,
    "protocol": "tcp",
    "remote_address_group_id": null,
    "remote_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
    "remote_ip_prefix": null,
    "security_group_id": "a7734e61-b545-452d-a3cd-0189cbd9747a",
    "tenant_id": "e4f50856753b4dc6afee5fa6b9b6c550"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
