# ListTags

Query tag list, support tag list paging, fuzzy query and sorting.
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/tag/v3.0/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --key
    optional    string    query    Indicates the tag key. The value can contain a maximum of 36 characters.
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page. The value must be a non-negative integer.
  --order_field
    optional    string    query    Indicates the sorting field. The value can be key, value, or updateTime.
  --order_method
    optional    string    query    Indicates the sorting type. The value can be asc or desc.
  --start
    optional    string    query    Indicates the start page for the pagination query. The value must be a non-negative integer.
  --value
    optional    string    query    Indicates the tag value. The value can contain a maximum of 43 characters.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "key": "value",
    "limit": "value",
    "order_field": "value",
    "order_method": "value",
    "start": "value",
    "value": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "sourceTotal": "2",
      "update_time": "YYYYMMDDHH24MISS",
      "value": "value1"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
