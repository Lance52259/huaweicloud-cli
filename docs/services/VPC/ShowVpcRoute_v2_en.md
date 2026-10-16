# ShowVpcRoute

This API is used to query details about a route.

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/vpc/routes/{{route_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --route_id
    required    string    path    Route ID
```

## Examples

```bash
hcloud VPC ShowVpcRoute/v2 --cli-profile=profileName --route_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  route.id
    string    Route ID
  route.destination
    string    Destination address in the CIDR notation format, for example, 192.168.200.0/24.
  route.nexthop
    string    Next hop.
    If the route type is peering, enter the VPC peering connection ID.
  route.type
    string    Route type.
    The value can be peering.
  route.vpc_id
    string    ID of the VPC for which a route is to be added.
  route.tenant_id
    string    Project ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "route": {
    "destination": "192.168.200.0/24",
    "id": "3d42a0d4-a980-4613-ae76-a2cddecff054",
    "nexthop": "60c809cb-6731-45d0-ace8-3bf5626421a9",
    "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
    "type": "peering",
    "vpc_id": "ab78be2d-782f-42a5-aa72-35879f6890ff"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
