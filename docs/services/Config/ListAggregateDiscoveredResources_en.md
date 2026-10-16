# ListAggregateDiscoveredResources

This API is used to query resources of a resource aggregator account.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/aggregate-discovered-resources`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --aggregator_id
    required    string    body    Specifies the resource aggregator ID.
  --filter.account_id
    optional    string    body    Specifies the account ID.
  --filter.region_id
    optional    string    body    Specifies the region ID.
  --filter.resource_id
    optional    string    body    Specifies the resource ID.
  --filter.resource_name
    optional    string    body    Specifies the resource name.
  --provider
    optional    string    body    Specifies the cloud service type.
  --resource_type
    optional    string    body    Specifies the resource type.
```

## Examples

1. Run `hcloud Config ListAggregateDiscoveredResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListAggregateDiscoveredResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "aggregator_id": "value",
    "filter": {
      "account_id": "value",
      "region_id": "value",
      "resource_id": "value",
      "resource_name": "value"
    },
    "provider": "value",
    "resource_type": "value"
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud Config ListAggregateDiscoveredResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "CAESIDdjYTM0NDc4MzBiZDQ5YzliNjMwYTk5NjgwZWFmOTBmGgQ-0aw3"
  },
  "resource_identifiers": [
    {
      "provider": "vpc",
      "region_id": "region1",
      "resource_id": "1a429d95-3723-4bfa-b54a-19f041f66fe5",
      "resource_name": "vpc1",
      "source_account_id": "3fd23817bd85480e8dc4f520075de348",
      "type": "vpcs"
    },
    {
      "provider": "vpc",
      "region_id": "region2",
      "resource_id": "3d23d144-82e8-4c7c-b0f7-06e4f413d0ee",
      "resource_name": "vpc2",
      "source_account_id": "3fd23817bd85480e8dc4f520075de348",
      "type": "vpcs"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
