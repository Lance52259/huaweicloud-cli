# ShowConfigurationAggregatorSourcesStatus

This API is used to query the status of a specific resource aggregator account. The status can be **authorized** or **unauthorized**. If the status is **unauthorized**, the status information contains an error code or message.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/aggregators/{{aggregator_id}}/aggregator-sources-status`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --aggregator_id
    required    string    path    Specifies the resource aggregator ID.
  --domain_id
    required    string    path    Specifies the domain ID.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
  --update_status
    optional    string    query    Specifies the status of the aggregated source account.
```

## Examples

1. Run `hcloud Config ShowConfigurationAggregatorSourcesStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowConfigurationAggregatorSourcesStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "aggregator_id": "value",
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "update_status": "value"
  }
}
```

```bash
hcloud Config ShowConfigurationAggregatorSourcesStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aggregated_source_statuses": [
    {
      "last_error_code": null,
      "last_error_message": null,
      "last_update_status": "SUCCEEDED",
      "last_update_time": "2020-01-18T10:49:12.442+08:00",
      "source_id": "3fd23817bd85480e8dc4f520075de348",
      "source_name": "demo",
      "source_type": "ACCOUNT"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "CAESIDdjYTM0NDc4MzBiZDQ5YzliNjMwYTk5NjgwZWFmOTBmGgQ-0aw3"
  }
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
