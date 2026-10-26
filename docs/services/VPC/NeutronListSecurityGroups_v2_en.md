# NeutronListSecurityGroups

This API is used to query all security groups accessible to the tenant submitting the request. A maximum of 2000 records can be returned for each query operation. If the number of records exceeds 2000, the pagination marker will be returned. For details, see section Pagination. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/security-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --description
    optional    string    query    Filter by security group description.
  --id
    optional    string    query    Filter by security group ID.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    string    query    Filter by security group name.
  --tenant_id
    optional    string    query    Filter by security group project ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronListSecurityGroups/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronListSecurityGroups/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "description": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronListSecurityGroups/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  security_groups.[N].description
    string    Security group description.
    The value can contain no more than 255 characters.
  security_groups.[N].id
    string    Security group ID
  security_groups.[N].name
    string    Security group name.
    The value can contain no more than 255 characters.
  security_groups.[N].security_group_rules.[N].description
    string    Security group rule description
  security_groups.[N].security_group_rules.[N].direction
    string    Access control direction.
    The value can be ingress or egress.
  security_groups.[N].security_group_rules.[N].ethertype
    string    Network type.
    The value can be IPv4 or IPv6.
  security_groups.[N].security_group_rules.[N].id
    string    Security group rule ID. This parameter is optional when you query security group rules.
  security_groups.[N].security_group_rules.[N].port_range_max
    integer    Maximum port number.
    If the ICMP protocol is used, the value is the ICMP code.
  security_groups.[N].security_group_rules.[N].port_range_min
    integer    Minimum port number.
    If the ICMP protocol is used, this parameter indicates the ICMP type. When the TCP or UDP protocol is used, both port_range_max and port_range_min must be specified, and the port_range_max value must be greater than the port_range_min value. When the ICMP protocol is used, if you specify the ICMP code (port_range_max), you must also specify the ICMP type (port_range_min).
  security_groups.[N].security_group_rules.[N].protocol
    string    TCP, UDP, ICMP, ICMPv6 or IP protocol number (0–255).
    When the protocol is ICMPv6, IP version should be IPv6. When the protocol is ICMP, IP version should be IPv4.
  security_groups.[N].security_group_rules.[N].remote_group_id
    string    Peer ID of the security group.
  security_groups.[N].security_group_rules.[N].remote_ip_prefix
    string    Peer IP address range.
  security_groups.[N].security_group_rules.[N].remote_address_group_id
    string    ID of the remote address group
    The value is exclusive with parameter remote_ip_prefix and remote_group_id.
  security_groups.[N].security_group_rules.[N].security_group_id
    string    Security group ID.
  security_groups.[N].security_group_rules.[N].tenant_id
    string    Project ID
  security_groups.[N].security_group_rules.[N].project_id
    string    Project ID
  security_groups.[N].security_group_rules.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  security_groups.[N].security_group_rules.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  security_groups.[N].tenant_id
    string    Project ID
  security_groups.[N].project_id
    string    Project ID
  security_groups.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  security_groups.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  security_groups_links.[N].href
    string    API link
  security_groups_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_groups": [
    {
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
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
