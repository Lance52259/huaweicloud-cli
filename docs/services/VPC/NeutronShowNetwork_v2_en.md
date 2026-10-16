# NeutronShowNetwork

This API is used to query details about a network.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/networks/{{network_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --network_id
    required    string    path    Network ID
```

## Examples

```bash
hcloud VPC NeutronShowNetwork/v2 --cli-profile=profileName --network_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
    "id": "0133cd73-34d4-4d4c-bf1f-e65b24603206",
    "name": "3804f26c-7862-43b6-ad3c-48445f42de89",
    "port_security_enabled": true,
    "provider:network_type": "vxlan",
    "router:external": false,
    "shared": false,
    "status": "ACTIVE",
    "subnets": [
      "423796f5-e02f-476f-bf02-2b88c8ddac8b"
    ],
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
