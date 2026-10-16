# NeutronAddRouterInterface

This API is used to add an interface to a router. 

- Service: VPC (VPC)
- API Version: v2
- Request: `PUT /v2.0/routers/{{router_id}}/add_router_interface`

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
hcloud VPC NeutronAddRouterInterface/v2 --cli-profile=profileName --router_id=value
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
  "id": "5b8e885c-1347-4ac2-baf9-2249c8ed1270",
  "port_id": "40e86635-b2a3-45de-a7c8-3cced5b7e755",
  "project_id": "6fbe9263116a4b68818cf1edce16bc4f",
  "subnet_id": "ab78be2d-782f-42a5-aa72-35879f6890ff",
  "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
