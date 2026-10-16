# ListTimeLineTrafficStatistics

Querying Resource Statistics by Time Segment

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/lts/timeline-traffic-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud LTS ListTimeLineTrafficStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListTimeLineTrafficStatistics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud LTS ListTimeLineTrafficStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
