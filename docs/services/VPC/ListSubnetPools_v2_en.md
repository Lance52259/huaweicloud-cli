# ListSubnetPools

This API is used to query Subnet Pools. Pagination query is supported.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/subnetpools`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    string    query    Number of records displayed on each page.
    Value range: 0 to intmax
    Constraints: N/A
    Default value: N/A
    Permission: N/A
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    Value range: Existing resource ID
    Constraints: N/A
    Default value: N/A
    Permission: N/A
```

## Examples

```bash
hcloud VPC ListSubnetPools/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  subnetpools.[N].id
    string    ID of the subnet pool.
  subnetpools.[N].name
    string    Subnet pool name.
  subnetpools.[N].ip_version
    integer    IP address version. IPv4 and IPv6 are supported.
  subnetpools.[N].default_quota
    integer    Upper limit of the prefix space that can be allocated from the subnet pool to the subnet. For IPv4 subnet pools, default_quota is measured in units of /32. For IPv6 subnet pools, default_quota is measured in units of /64.
  subnetpools.[N].prefixes.[N]
    array<string>    A list of subnet prefixes that are assigned to the subnet pool. The adjacent prefixes are merged and treated as a single prefix. Each subnet prefix must be unique.
  subnetpools.[N].min_prefixlen
    integer    Minimum prefix of a subnet that can be allocated from the subnet pool.
  subnetpools.[N].address_scope_id
    string    ID of the IP address range allocated to the subnet pool. Only the administrator can specify this parameter.
  subnetpools.[N].shared
    boolean    Whether the network can be shared to all projects.
  subnetpools.[N].tenant_id
    string    Project ID
  subnetpools.[N].default_prefixlen
    integer    Prefix allocated to a subnet if cidr or prefixlen is not specified when you create the subnet.
  subnetpools.[N].max_prefixlen
    integer    Maximum prefix for a subnet that can be allocated from the subnet pool.
  subnetpools.[N].description
    string    Subnet pool description
  subnetpools.[N].is_default
    boolean    Whether this is the default subnet pool.
  subnetpools.[N].revision_number
    integer    Revision number of the resource.
  subnetpools.[N].project_id
    string    Project ID
  subnetpools.[N].created_at
    string    Time when the resource is created.
  subnetpools.[N].updated_at
    string    Time when the resource is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subnetpools": [
    {
      "address_scope_id": null,
      "created_at": "2018-09-20T02:15:34",
      "default_prefixlen": 64,
      "default_quota": null,
      "description": "",
      "id": "03f761e6-eee0-43fc-a921-8acf64c14988",
      "ip_version": 6,
      "is_default": false,
      "max_prefixlen": 64,
      "min_prefixlen": 64,
      "name": "my-subnet-pool-ipv6",
      "prefixes": [
        "2001:db8:0:2::/64",
        "2001:db8::/63"
      ],
      "project_id": "9fadcee8aa7c40cdb2114fff7d569c08",
      "revision_number": 2,
      "shared": false,
      "tenant_id": "9fadcee8aa7c40cdb2114fff7d569c08",
      "updated_at": "2018-09-20T02:15:34"
    },
    {
      "address_scope_id": null,
      "created_at": "2018-09-20T02:15:34",
      "default_prefixlen": 25,
      "default_quota": null,
      "description": "",
      "id": "f49a1319-423a-4ee6-ba54-1d95a4f6cc68",
      "ip_version": 4,
      "is_default": false,
      "max_prefixlen": 30,
      "min_prefixlen": 24,
      "name": "my-subnet-pool-ipv4",
      "prefixes": [
        "10.10.0.0/21",
        "192.168.0.0/16"
      ],
      "project_id": "9fadcee8aa7c40cdb2114fff7d569c08",
      "revision_number": 2,
      "shared": false,
      "tenant_id": "9fadcee8aa7c40cdb2114fff7d569c08",
      "updated_at": "2018-09-20T02:15:34"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
