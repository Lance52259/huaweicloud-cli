# ListTimeLineTrafficStatistics

Querying Resource Statistics by Time Segment

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/lts/timeline-traffic-statistics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --timezone
    required    string    query    Time Zone
  --end_time
    required    integer    body    End timestamp, in milliseconds.
  --period
    required    integer    body    Query interval. The unit is hour. The value ranges from 1 to 24.
  --resource_type
    required    string    body    Resource type. The value can be log_group, log_stream, or tenant.
  --search_type
    required    string    body    The traffic type can be write, index, or storage,basicTransfer,seniorTransfer.
  --start_time
    required    integer    body    Start timestamp, in milliseconds. A maximum of 30 days can be queried.
  --resource_id
    optional    string    body    Resource ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListTimeLineTrafficStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListTimeLineTrafficStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": 1,
    "period": 1,
    "resource_id": "value",
    "resource_type": "value",
    "search_type": "value",
    "start_time": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "timezone": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS ListTimeLineTrafficStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "timestamp": 1669046400000,
      "value": 82485944.2
    },
    {
      "timestamp": 1669071600000,
      "value": 0
    },
    {
      "timestamp": 1669161600000,
      "value": 90689574.2
    },
    {
      "timestamp": 1669215600000,
      "value": 88152481.6
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "errorCode": "LTS.0009",
  "errorMessage": "resource_id must not be empty"
}
```
### Error response example (HTTP 500)

```json
{
  "errorCode": "LTS.0203",
  "errorMessage": "Internal Server Error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
