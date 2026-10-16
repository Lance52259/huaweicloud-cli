# NeutronRemoveRouterInterface

This API is used to remove an interface from a router. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/routers/{{router_id}}/remove_router_interface`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --router_id
    required    string    path    Router ID
  --port_id
    optional    string    body    ID of the port in the request of adding an interface to or deleting an interface from a router.
    Constraints:
     - When a port is used, the port has only one IP address.
     - Either subnet_id or port_id must be specified.
  --subnet_id
    optional    string    body    ID of the subnet in the request of adding an interface to or deleting an interface from a router.
    Constraints:
     - When a subnet is used, the gateway IP address must be configured for the subnet.
     - A router cannot be added for networks whose provider:network_type is geneve.
     - Either subnet_id or port_id must be specified.
```

## Examples

```bash
hcloud VPC NeutronRemoveRouterInterface/v2 --cli-profile=profileName --router_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  port_id
    string    ID of the port added to the router.
  subnet_id
    string    ID of the subnet added to the router.
  tenant_id
    string    Project ID
  project_id
    string    Project ID
  id
    string    Router ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "b625c58c-0cfe-49e0-acc8-f2374f8187ff",
  "port_id": "34d7d063-8f40-4958-b420-096db40d4067",
  "project_id": "6fbe9263116a4b68818cf1edce16bc4f",
  "subnet_id": "4b910a10-0860-428b-b463-d84dbc5e288e",
  "tenant_id": "3d72597871904daeb6887f75f848b531"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
