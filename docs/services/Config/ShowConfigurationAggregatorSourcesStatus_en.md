# ShowConfigurationAggregatorSourcesStatus

This API is used to query the status of a specific resource aggregator account. The status can be **authorized** or **unauthorized**. If the status is **unauthorized**, the status information contains an error code or message.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/aggregators/{{aggregator_id}}/aggregator-sources-status`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ShowConfigurationAggregatorSourcesStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowConfigurationAggregatorSourcesStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ShowConfigurationAggregatorSourcesStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  aggregated_source_statuses.[N].last_error_code
    string    Specifies the error code returned when the last resource aggregation for the source account fails.
  aggregated_source_statuses.[N].last_error_message
    string    Specifies the error message returned when the last resource aggregation for the source account fails.
  aggregated_source_statuses.[N].last_update_status
    string    Specifies the latest status of the source account.
  aggregated_source_statuses.[N].last_update_time
    string    Specifies the last update time of the source account.
  aggregated_source_statuses.[N].source_id
    string    Specifies the source account ID or organization.
  aggregated_source_statuses.[N].source_name
    string    Account name
  aggregated_source_statuses.[N].source_type
    string    Specifies the source account type, which can be **ACCOUNT** or **ORGANIZATION**.
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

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
