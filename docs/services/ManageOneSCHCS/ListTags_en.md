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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
