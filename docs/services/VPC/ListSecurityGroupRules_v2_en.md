# ListSecurityGroupRules

This API is used to query security group rules.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v1/{{project_id}}/security-group-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --remote_ip_prefix
    optional    string    query    Remote IP address.
    The value is a CIDR block.
  --security_group_id
    optional    string    query    Security group ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListSecurityGroupRules/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListSecurityGroupRules/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "remote_ip_prefix": "value",
    "security_group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListSecurityGroupRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  security_group_rules.[N].id
    string    Security group rule ID
  security_group_rules.[N].description
    string    Security group rule description.
    The value is a string of no more than 255 characters that can contain letters and digits.
  security_group_rules.[N].security_group_id
    string    Security group ID
  security_group_rules.[N].direction
    string    Direction of access control.
    The value can be:
    - egress: outbound
    - ingress: inbound
  security_group_rules.[N].ethertype
    string    IP protocol version.
    The value can be IPv4 or IPv6.
  security_group_rules.[N].protocol
    string    Protocol type.
    The value can be tcp, udp, icmp or an IP protocol number (0 to 255).
    If the parameter is left blank, all protocols are supported.
  security_group_rules.[N].port_range_min
    integer    Start port number.
    The value ranges from 1 to 65535.
    The value cannot be greater than the port_range_max value. An empty value indicates all ports. If the protocol is icmp, the value range is shown in the [ICMP-Port Range Relationship Table.](https://support.huaweicloud.com/en-us/api-vpc/vpc_api_0009.html).
  security_group_rules.[N].port_range_max
    integer    End port number.
    The value ranges from 1 to 65535.
    The value cannot be smaller than the port_range_min value. An empty value indicates all ports. If the protocol is icmp, the value range is shown in the [ICMP-Port Range Relationship Table.](https://support.huaweicloud.com/en-us/api-vpc/vpc_api_0009.html).
  security_group_rules.[N].remote_ip_prefix
    string    Remote IP address. If direction is set to egress, the parameter specifies the source IP address. If direction is set to ingress, the parameter specifies the destination IP address.
    The value is an IP address or a CIDR block.
    The parameter is exclusive with parameter remote_group_id and remote_address_group_id.
  security_group_rules.[N].remote_group_id
    string    ID of the peer security group.
    The value is exclusive with parameter remote_ip_prefix and remote_address_group_id.
  security_group_rules.[N].remote_address_group_id
    string    ID of the remote address group
    The value is exclusive with parameter remote_ip_prefix and remote_group_id.
  security_group_rules.[N].tenant_id
    string    ID of the project that the security group belongs to.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_group_rules": [
    {
      "description": "",
      "direction": "egress",
      "ethertype": "IPv6",
      "id": "3c0e45ff-adaf-4124-b083-bf390e5482ff",
      "port_range_max": null,
      "port_range_min": null,
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": null,
      "remote_ip_prefix": null,
      "security_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "tenant_id": "e4f50856753b4dc6afee5fa6b9b6c550"
    },
    {
      "description": "",
      "direction": "egress",
      "ethertype": "IPv4",
      "id": "93aa42e5-80db-4581-9391-3a608bd0e448",
      "port_range_max": null,
      "port_range_min": null,
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": null,
      "remote_ip_prefix": null,
      "security_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "tenant_id": "e4f50856753b4dc6afee5fa6b9b6c550"
    },
    {
      "description": "",
      "direction": "ingress",
      "ethertype": "IPv6",
      "id": "c0b09f00-1d49-4e64-a0a7-8a186d928138",
      "port_range_max": null,
      "port_range_min": null,
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "remote_ip_prefix": null,
      "security_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "tenant_id": "e4f50856753b4dc6afee5fa6b9b6c550"
    },
    {
      "description": "",
      "direction": "ingress",
      "ethertype": "IPv4",
      "id": "f7d45c89-008e-4bab-88ad-d6811724c51c",
      "port_range_max": null,
      "port_range_min": null,
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "remote_ip_prefix": null,
      "security_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "tenant_id": "e4f50856753b4dc6afee5fa6b9b6c550"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
