# ShowAggregateDiscoveredResourceCounts

This API is used to query the number of resources of a resource aggregator account. The number can be counted by **filter** and **GroupByKey**.

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/aggregate-discovered-resource-counts`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --aggregator_id
    required    string    body    Specifies the resource aggregator ID.
  --group_by_key
    required    string    body    Specifies the key used to group resource counts. Its value can be **RESOURCE_TYPE** or **ACCOUNT_ID**.
  --filter.account_id
    optional    string    body    Specifies the account ID.
  --filter.region_id
    optional    string    body    Specifies the region ID.
  --filter.resource_type
    optional    string    body    Specifies the resource type.
```

## Examples

1. Run `hcloud Config ShowAggregateDiscoveredResourceCounts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowAggregateDiscoveredResourceCounts --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "aggregator_id": "value",
    "filter": {
      "account_id": "value",
      "region_id": "value",
      "resource_type": "value"
    },
    "group_by_key": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config ShowAggregateDiscoveredResourceCounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_by_key": "DOMAIN",
  "grouped_resource_counts": [
    {
      "group_name": "3fd23817bd85480e8dc4f520075de348",
      "resource_count": 23
    }
  ],
  "total_discovered_resources": 23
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
