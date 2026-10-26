# NeutronListSecurityGroupRules

This API is used to query all security group rules accessible to the tenant submitting the request. A maximum of 2000 records can be returned for each query. If the number of records exceeds 2000, the pagination marker will be returned. For details, see section Pagination.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/security-group-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --description
    optional    string    query    Filter by security group rule description.
  --direction
    optional    string    query    Filter by security group rule direction. The value can be ingress or egress.
  --ethertype
    optional    string    query    Filter by IP address version. The value can be IPv4 or IPv6.
  --id
    optional    string    query    Filter by security group rule ID.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --port_range_max
    optional    string    query    Filter by maximum port.
  --port_range_min
    optional    string    query    Filter by minimum port.
  --protocol
    optional    string    query    Filter by IP protocol.
  --remote_group_id
    optional    string    query    Filter by ID of the remote security group associated with the security group rule.
  --remote_ip_prefix
    optional    string    query    Filter by remote IP address range matching the security group rule.
  --security_group_id
    optional    string    query    Filter by ID of the corresponding security group.
  --tenant_id
    optional    string    query    Filter by project ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronListSecurityGroupRules/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronListSecurityGroupRules/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "description": "value",
    "direction": "value",
    "ethertype": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "port_range_max": "value",
    "port_range_min": "value",
    "protocol": "value",
    "remote_group_id": "value",
    "remote_ip_prefix": "value",
    "security_group_id": "value",
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronListSecurityGroupRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  security_group_rules.[N].description
    string    Security group rule description
  security_group_rules.[N].direction
    string    Access control direction.
    The value can be ingress or egress.
  security_group_rules.[N].ethertype
    string    Network type.
    The value can be IPv4 or IPv6.
  security_group_rules.[N].id
    string    Security group rule ID. This parameter is optional when you query security group rules.
  security_group_rules.[N].port_range_max
    integer    Maximum port number.
    If the ICMP protocol is used, the value is the ICMP code.
  security_group_rules.[N].port_range_min
    integer    Minimum port number.
    If the ICMP protocol is used, this parameter indicates the ICMP type. When the TCP or UDP protocol is used, both port_range_max and port_range_min must be specified, and the port_range_max value must be greater than the port_range_min value. When the ICMP protocol is used, if you specify the ICMP code (port_range_max), you must also specify the ICMP type (port_range_min).
  security_group_rules.[N].protocol
    string    TCP, UDP, ICMP, ICMPv6 or IP protocol number (0–255).
    When the protocol is ICMPv6, IP version should be IPv6. When the protocol is ICMP, IP version should be IPv4.
  security_group_rules.[N].remote_group_id
    string    Peer ID of the security group.
  security_group_rules.[N].remote_ip_prefix
    string    Peer IP address range.
  security_group_rules.[N].remote_address_group_id
    string    ID of the remote address group
    The value is exclusive with parameter remote_ip_prefix and remote_group_id.
  security_group_rules.[N].security_group_id
    string    Security group ID.
  security_group_rules.[N].tenant_id
    string    Project ID
  security_group_rules.[N].project_id
    string    Project ID
  security_group_rules.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  security_group_rules.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  security_group_rules_links.[N].href
    string    API link
  security_group_rules_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "security_group_rules": [
    {
      "created_at": "2018-09-20T02:15:34",
      "description": null,
      "direction": "ingress",
      "ethertype": "IPv6",
      "id": "07adc044-3f21-4eeb-bd57-5e5eb6024b7f",
      "port_range_max": null,
      "port_range_min": null,
      "project_id": "6c9298ec8c874f7f99688489ab65f90e",
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": "1d8b19c7-7c56-48f7-a99b-4b40eb390967",
      "remote_ip_prefix": null,
      "security_group_id": "1d8b19c7-7c56-48f7-a99b-4b40eb390967",
      "tenant_id": "6c9298ec8c874f7f99688489ab65f90e",
      "updated_at": "2018-09-20T02:15:34"
    },
    {
      "created_at": "2018-09-20T02:15:34",
      "description": null,
      "direction": "egress",
      "ethertype": "IPv6",
      "id": "09358f83-f4a5-4386-9563-a1e3c373d655",
      "port_range_max": null,
      "port_range_min": null,
      "project_id": "6c9298ec8c874f7f99688489ab65f90e",
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": null,
      "remote_ip_prefix": null,
      "security_group_id": "328fb454-a2ee-4a11-bdb1-ee19bbdfde43",
      "tenant_id": "6c9298ec8c874f7f99688489ab65f90e",
      "updated_at": "2018-09-20T02:15:34"
    },
    {
      "created_at": "2018-09-20T02:15:34",
      "description": null,
      "direction": "ingress",
      "ethertype": "IPv6",
      "id": "219a6f56-1069-458b-bec0-df9270e7a074",
      "port_range_max": null,
      "port_range_min": null,
      "project_id": "6c9298ec8c874f7f99688489ab65f90e",
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": "4c763030-366e-428c-be2b-d48f6baf5297",
      "remote_ip_prefix": null,
      "security_group_id": "4c763030-366e-428c-be2b-d48f6baf5297",
      "tenant_id": "6c9298ec8c874f7f99688489ab65f90e",
      "updated_at": "2018-09-20T02:15:34"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
