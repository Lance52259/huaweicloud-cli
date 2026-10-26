# NeutronListNetworks

This API is used to query all networks accessible to the tenant submitting the request. A maximum of 2000 records can be returned for each query operation. If the number of records exceeds 2000, the pagination marker will be returned. For details, see section Pagination. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/networks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --admin_state_up
    optional    boolean    query    Filter by network admin status. The value can be true or false.
  --id
    optional    string    query    Filter by network ID.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    string    query    Filter by network name.
  --provider:network_type
    optional    string    query    Filter by network type.
  --router:external
    optional    boolean    query    Whether the network is an external network is used as the filtering condition. The value can be true or false.
  --shared
    optional    boolean    query    Whether the network can be shared by multiple tenants is used as the filtering condition. The value can be true or false.
  --status
    optional    string    query    Filter by network status. The value can be ACTIVE, ERROR, or DOWN.
  --tenant_id
    optional    string    query    Filter by project ID of a network.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronListNetworks/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronListNetworks/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "admin_state_up": true,
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "provider:network_type": "value",
    "router:external": true,
    "shared": true,
    "status": "value",
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronListNetworks/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  networks.[N].id
    string    Network ID
  networks.[N].status
    string    Network status.
    The value can be ACTIVE, DOWN, BUILD, or ERROE.
  networks.[N].name
    string    Network name.
    The value can contain no more than 255 characters.
  networks.[N].subnets.[N]
    array<string>    IDs of subnets associated with the network.
    Only one subnet can be associated with each network.
  networks.[N].router:external
    boolean    Whether the network is an external network. This is an extended attribute.
    The value can be true or false.
    This parameter cannot be set or updated.
  networks.[N].admin_state_up
    boolean    Administrative state of the resource.
    The value can be true or false.
    The value can only be true.
  networks.[N].shared
    boolean    Whether the resource can be shared by different tenants.
    The value can be true (shared) or false (non-shared)
    This parameter cannot be set or updated.
  networks.[N].tenant_id
    string    Project ID
  networks.[N].provider:network_type
    string    Network type. This is an extended attribute.
    The value can be vxlan or geneve.
  networks.[N].availability_zone_hints.[N]
    array<string>    AZs available to this network.
  networks.[N].availability_zones.[N]
    array<string>    AZs of this network.
    The value can be AZs in the current region.
  networks.[N].port_security_enabled
    boolean    Whether the security option is enabled for the port.
    The value can be true (enable) or false (disable).
    If the option is not enabled, the security group and DHCP snooping settings of all VMs in the network do not take effect.
  networks.[N].dns_domain
    string    Default private network DNS domain address.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  networks.[N].project_id
    string    Project ID
  networks.[N].created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  networks.[N].updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
  networks_links.[N].href
    string    API link
  networks_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "networks": [
    {
      "admin_state_up": true,
      "availability_zone_hints": [],
      "availability_zones": [
        "az1.dc1",
        "kvmxen.dc1",
        "dc2",
        "ceshishouqing"
      ],
      "created_at": "2019-04-02T07:57:00",
      "dns_domain": "southchina.compute.internal.",
      "id": "053b3abe-2ff4-4192-bf08-4b239210b847",
      "name": "test",
      "port_security_enabled": true,
      "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "provider:network_type": "vxlan",
      "router:external": false,
      "shared": false,
      "status": "ACTIVE",
      "subnets": [],
      "tenant_id": "6e9dfd51d1124e8d8498dce894923a0d",
      "updated_at": "2019-04-02T07:57:00"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
