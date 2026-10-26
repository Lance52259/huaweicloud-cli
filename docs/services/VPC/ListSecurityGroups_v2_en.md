# ListSecurityGroups

This API is used to query security groups.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v1/{{project_id}}/security-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID. This field can be used to filter the security groups associated with an enterprise project.
    
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project. To obtain the security groups bound to all enterprise projects of the user or to display the security group list for enterprise project member accounts, set all_granted_eps.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --vpc_id
    optional    string    query    Filter by VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListSecurityGroups/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListSecurityGroups/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "marker": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListSecurityGroups/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  security_groups.[N].name
    string    Security group name
  security_groups.[N].description
    string    Security group description
  security_groups.[N].id
    string    Security group ID, which uniquely identifies the security group.
  security_groups.[N].vpc_id
    string    ID of the VPC that is associated with the security group.
  security_groups.[N].enterprise_project_id
    string    Enterprise project ID.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  security_groups.[N].security_group_rules.[N].id
    string    Security group rule ID
  security_groups.[N].security_group_rules.[N].description
    string    Security group rule description.
    The value is a string of no more than 255 characters that can contain letters and digits.
  security_groups.[N].security_group_rules.[N].security_group_id
    string    Security group ID
  security_groups.[N].security_group_rules.[N].direction
    string    Direction of access control.
    The value can be:
    - egress: outbound
    - ingress: inbound
  security_groups.[N].security_group_rules.[N].ethertype
    string    IP protocol version.
    The value can be IPv4 or IPv6.
  security_groups.[N].security_group_rules.[N].protocol
    string    Protocol type.
    The value can be tcp, udp, icmp or an IP protocol number (0 to 255).
    If the parameter is left blank, all protocols are supported.
  security_groups.[N].security_group_rules.[N].port_range_min
    integer    Start port number.
    The value ranges from 1 to 65535.
    The value cannot be greater than the port_range_max value. An empty value indicates all ports. If the protocol is icmp, the value range is shown in the [ICMP-Port Range Relationship Table.](https://support.huaweicloud.com/en-us/api-vpc/vpc_api_0009.html).
  security_groups.[N].security_group_rules.[N].port_range_max
    integer    End port number.
    The value ranges from 1 to 65535.
    The value cannot be smaller than the port_range_min value. An empty value indicates all ports. If the protocol is icmp, the value range is shown in the [ICMP-Port Range Relationship Table.](https://support.huaweicloud.com/en-us/api-vpc/vpc_api_0009.html).
  security_groups.[N].security_group_rules.[N].remote_ip_prefix
    string    Remote IP address. If direction is set to egress, the parameter specifies the source IP address. If direction is set to ingress, the parameter specifies the destination IP address.
    The value is an IP address or a CIDR block.
    The parameter is exclusive with parameter remote_group_id and remote_address_group_id.
  security_groups.[N].security_group_rules.[N].remote_group_id
    string    ID of the peer security group.
    The value is exclusive with parameter remote_ip_prefix and remote_address_group_id.
  security_groups.[N].security_group_rules.[N].remote_address_group_id
    string    ID of the remote address group
    The value is exclusive with parameter remote_ip_prefix and remote_group_id.
  security_groups.[N].security_group_rules.[N].tenant_id
    string    ID of the project that the security group belongs to.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_groups": [
    {
      "description": "qq",
      "enterprise_project_id ": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
      "id": "16b6e77a-08fa-42c7-aa8b-106c048884e6",
      "name": "qq",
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
    },
    {
      "description": "qq",
      "enterprise_project_id ": "0",
      "id": "9c0f56be-a9ac-438c-8c57-fce62de19419",
      "name": "default",
      "security_group_rules": [
        {
          "description": "",
          "direction": "egress",
          "ethertype": "IPv4",
          "id": "95479e0a-e312-4844-b53d-a5e4541b783f",
          "security_group_id": "9c0f56be-a9ac-438c-8c57-fce62de19419"
        },
        {
          "description": "",
          "direction": "ingress",
          "ethertype": "IPv4",
          "id": "0c4a2336-b036-4fa2-bc3c-1a291ed4c431",
          "remote_group_id": "9c0f56be-a9ac-438c-8c57-fce62de19419",
          "security_group_id": "9c0f56be-a9ac-438c-8c57-fce62de19419"
        }
      ],
      "vpc_id": "13551d6b-755d-4757-b956-536f674975c0"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
