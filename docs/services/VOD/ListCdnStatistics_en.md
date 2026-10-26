# ListCdnStatistics

This API is used to query CDN statistics, including the traffic volume, peak bandwidth, total number of requests, request hit ratio, and traffic hit ratio. The statistics are displayed with a one-hour delay.

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v2/{{project_id}}/asset/cdn-statistics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --domain
    required    string    query    Domain name list. Use commas (,) to separate domain names.
    
    Example: example.test1.com,example.test2.com
    
    **ALL** indicates that all domain names under a tenant are queried. A maximum of 20 domain names can be queried at a time.
  --end_time
    required    string    query    End time. The format is yyyymmddhhmmss.
    
    
    - If **interval** is set to **300**, **end_time** is aligned to a 5-minute boundary, for example, 20240601000000.
    
    
    - If **interval** is set to **3600**, **end_time** is aligned to a full hour, for example, 20240601120000.
    
    
    - If **interval** is set to **86400**, **end_time** is aligned to 00:00:00 GMT+08:00, for example, 20240601000000.
    
    
    - Only data from the past three months can be queried, and the time range cannot exceed 31 days.
  --start_time
    required    string    query    Start time. The format is yyyymmddhhmmss.
    
    
    - If **interval** is set to **300**, **end_time** is aligned to a 5-minute boundary, for example, 20240601000000.
    
    
    - If **interval** is set to **3600**, **end_time** is aligned to a full hour, for example, 20240601120000.
    
    
    - If **interval** is set to **86400**, **end_time** is aligned to 00:00:00 GMT+08:00, for example, 20240601000000.
    
    
    - Only data from the past three months can be queried, and the time span cannot exceed 31 days.
  --stat_type
    required    string    query    Statistics type.
    
    The options include:
    - **bw**: CDN peak bandwidth
    - **flux**: CDN traffic
    - **req_num**: number of requests
    - **req_hit_rate**: request hit ratio
    - **flux_hit_rate**: traffic hit ratio
    - **http_code_2xx**: number of 2*xx* responses
    - **http_code_3xx**: number of 3*xx* responses
    - **http_code_4xx**: number of 4*xx* responses
    - **http_code_5xx**: number of 5*xx* responses
    
    Only one type of statistics can be queried at a time.
  --interval
    optional    integer    query    Query granularity.
    
    The options include:
    - **300** (5 minutes): The maximum query time span is two days.
    - **3600** (1 hour): The maximum query time span is seven days.
    - **86400** (one day): The maximum query time span is 31 days, and the minimum query time span is two days.
    
    Unit: second
    
    If this parameter is not set, the default value is **300** for time spans of one day or less, **3600** for time spans greater than one day and up to seven days, and **86400** for time spans greater than seven days.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ListCdnStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListCdnStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value",
    "end_time": "value",
    "interval": 1,
    "start_time": "value",
    "stat_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ListCdnStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  start_time
    string    Start time for statistics collection.
  interval
    integer    Sampling interval.
  result.{*}.[N]
    array<integer>    CDN data query result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "interval": 0,
  "result": {
    "{*}": [
      0
    ]
  },
  "start_time": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
