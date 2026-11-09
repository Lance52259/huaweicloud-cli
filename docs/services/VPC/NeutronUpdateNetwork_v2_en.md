# NeutronUpdateNetwork

This API is used to update a network.

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/networks/{{network_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --network_id
    required    string    path    Network ID
  --network.admin_state_up
    optional    boolean    body    Administrative state of the resource.
    The value can be true or false.
    The value can only be true.
  --network.name
    optional    string    body    Network name.
    The value can contain no more than 255 characters.
    The name cannot be the same as the admin_external_net value.
  --network.port_security_enabled
    optional    boolean    body    Whether the security option is enabled for the port.
    The value can be true (enable) or false (disable).
    If the option is not enabled, the security group and DHCP snooping settings of all VMs in the network do not take effect.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronUpdateNetwork/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronUpdateNetwork/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "network": {
      "admin_state_up": true,
      "name": "string",
      "port_security_enabled": true
    }
  },
  "path": {
    "network_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronUpdateNetwork/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  network.id
    string    Network ID
  network.status
    string    Network status.
    The value can be ACTIVE, DOWN, BUILD, or ERROE.
  network.name
    string    Network name.
    The value can contain no more than 255 characters.
  network.subnets.[N]
    array<string>    IDs of subnets associated with the network.
    Only one subnet can be associated with each network.
  network.router:external
    boolean    Whether the network is an external network. This is an extended attribute.
    The value can be true or false.
    This parameter cannot be set or updated.
  network.admin_state_up
    boolean    Administrative state of the resource.
    The value can be true or false.
    The value can only be true.
  network.shared
    boolean    Whether the resource can be shared by different tenants.
    The value can be true (shared) or false (non-shared)
    This parameter cannot be set or updated.
  network.tenant_id
    string    Project ID
  network.provider:network_type
    string    Network type. This is an extended attribute.
    The value can be vxlan or geneve.
  network.availability_zone_hints.[N]
    array<string>    AZs available to this network.
  network.availability_zones.[N]
    array<string>    AZs of this network.
    The value can be AZs in the current region.
  network.port_security_enabled
    boolean    Whether the security option is enabled for the port.
    The value can be true (enable) or false (disable).
    If the option is not enabled, the security group and DHCP snooping settings of all VMs in the network do not take effect.
  network.dns_domain
    string    Default private network DNS domain address.
    The system automatically sets this parameter, and you are not allowed to configure or change the parameter value.
  network.project_id
    string    Project ID
  network.created_at
    string    Time (UTC) when the resource is created.
    Format: yyyy-MM-ddTHH:mm:ss
  network.updated_at
    string    Time (UTC) when the resource is updated.
    Format: yyyy-MM-ddTHH:mm:ss
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "network": {
    "admin_state_up": true,
    "availability_zone_hints": [],
    "availability_zones": [
      "az2.dc2",
      "az5.dc5"
    ],
    "id": "c360322d-5315-45d7-b7d2-481f98c56edb",
    "name": "network-test02",
    "port_security_enabled": true,
    "provider:network_type": "vxlan",
    "router:external": false,
    "shared": false,
    "status": "ACTIVE",
    "subnets": [],
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
