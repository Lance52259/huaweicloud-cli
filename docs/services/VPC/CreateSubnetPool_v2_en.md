# CreateSubnetPool

This API is used to create a subnet pool. 

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v2.0/subnetpools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --subnetpool.name
    required    string    body    Subnet pool name.
  --subnetpool.prefixes.[N]
    required    array<string>    body    A list of subnet prefixes that are assigned to the subnet pool. The adjacent prefixes are merged and treated as a single prefix. Each subnet prefix must be unique.
  --subnetpool.address_scope_id
    optional    string    body    IP address range assigned to the subnet pool.
  --subnetpool.default_prefixlen
    optional    integer    body    Prefix allocated to a subnet if cidr or prefixlen is not specified when you create the subnet.
  --subnetpool.default_quota
    optional    integer    body    Upper limit of the prefix space that can be allocated from the subnet pool to the subnet. For IPv4 subnet pools, default_quota is measured in units of /32. For IPv6 subnet pools, default_quota is measured in units of /64.
  --subnetpool.description
    optional    string    body    Subnet pool description.
  --subnetpool.is_default
    optional    boolean    body    Whether this is the default subnet pool.
  --subnetpool.max_prefixlen
    optional    integer    body    Maximum prefix for a subnet that can be allocated from the subnet pool.
  --subnetpool.min_prefixlen
    optional    integer    body    Minimum prefix of a subnet that can be allocated from the subnet pool.
  --subnetpool.revision_number
    optional    integer    body    Revision number of the subnet pool.
  --subnetpool.shared
    optional    boolean    body    Whether the network can be shared to all projects. This parameter is available only to administrators.
  --subnetpool.tenant_id
    optional    string    body    Project ID. Only the administrator can specify tenant_id of other tenants.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC CreateSubnetPool/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreateSubnetPool/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "subnetpool": {
      "address_scope_id": "string",
      "default_prefixlen": 0,
      "default_quota": 0,
      "description": "description-01",
      "is_default": true,
      "max_prefixlen": 0,
      "min_prefixlen": 0,
      "name": "name-01",
      "prefixes": [
        {}
      ],
      "revision_number": 1,
      "shared": false,
      "tenant_id": "b433fedb577940bfa59abff86482ed1a"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC CreateSubnetPool/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  subnetpool.id
    string    ID of the subnet pool.
  subnetpool.name
    string    Subnet pool name.
  subnetpool.ip_version
    integer    IP address version. IPv4 and IPv6 are supported.
  subnetpool.default_quota
    integer    Upper limit of the prefix space that can be allocated from the subnet pool to the subnet. For IPv4 subnet pools, default_quota is measured in units of /32. For IPv6 subnet pools, default_quota is measured in units of /64.
  subnetpool.prefixes.[N]
    array<string>    A list of subnet prefixes that are assigned to the subnet pool. The adjacent prefixes are merged and treated as a single prefix. Each subnet prefix must be unique.
  subnetpool.min_prefixlen
    integer    Minimum prefix of a subnet that can be allocated from the subnet pool.
  subnetpool.address_scope_id
    string    ID of the IP address range allocated to the subnet pool. Only the administrator can specify this parameter.
  subnetpool.shared
    boolean    Whether the network can be shared to all projects.
  subnetpool.tenant_id
    string    Project ID
  subnetpool.default_prefixlen
    integer    Prefix allocated to a subnet if cidr or prefixlen is not specified when you create the subnet.
  subnetpool.max_prefixlen
    integer    Maximum prefix for a subnet that can be allocated from the subnet pool.
  subnetpool.description
    string    Subnet pool description
  subnetpool.is_default
    boolean    Whether this is the default subnet pool.
  subnetpool.revision_number
    integer    Revision number of the resource.
  subnetpool.project_id
    string    Project ID
  subnetpool.created_at
    string    Time when the resource is created.
  subnetpool.updated_at
    string    Time when the resource is updated.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "subnetpool": {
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
    "name": "my-subnet-pool",
    "prefixes": [
      "10.10.0.0/21",
      "192.168.0.0/16"
    ],
    "project_id": "9fadcee8aa7c40cdb2114fff7d569c08",
    "revision_number": 1,
    "shared": false,
    "tenant_id": "9fadcee8aa7c40cdb2114fff7d569c08",
    "updated_at": "2018-09-20T02:15:34"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
