# ListVpcRoutes

This API is used to query all routes of the tenant submitting the request. The routes are filtered based on the filtering criteria. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/vpc/routes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --destination
    optional    string    query    Filter by route destination (CIDR).
  --id
    optional    string    query    Filter by route IDs.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --tenant_id
    optional    string    query    Filter by project ID.
  --type
    optional    string    query    Filter by route type.
    
    The value can be peering.
  --vpc_id
    optional    string    query    Filter by VPC ID.
```

## Examples

1. Run `hcloud VPC ListVpcRoutes/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListVpcRoutes/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "destination": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "tenant_id": "value",
    "type": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud VPC ListVpcRoutes/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  routes.[N].id
    string    Route ID
  routes.[N].destination
    string    Destination address in the CIDR notation format, for example, 192.168.200.0/24.
  routes.[N].nexthop
    string    Next hop.
    If the route type is peering, enter the VPC peering connection ID.
  routes.[N].type
    string    Route type.
    The value can be peering.
  routes.[N].vpc_id
    string    ID of the VPC for which a route is to be added.
  routes.[N].tenant_id
    string    Project ID
  routes_links.[N].href
    string    API link
  routes_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "routes": [
    {
      "destination": "192.168.200.0/24",
      "id": "3d42a0d4-a980-4613-ae76-a2cddecff054",
      "nexthop": "60c809cb-6731-45d0-ace8-3bf5626421a9",
      "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
      "type": "peering",
      "vpc_id": "ab78be2d-782f-42a5-aa72-35879f6890ff"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
