# ShowDdosAttackTimelineStats

This API is used to query the timeline data of DDoS attack statistics.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/stat/ddos-attack-timelines`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --end_time
    required    integer    query    End time
  --group_by
    required    string    query    bw corresponds to max_bps and avg_bps, and pps corresponds to max_pps and avg_pps.
  --start_time
    required    integer    query    Start time
  --stat_type
    required    string    query    Type of the security statistics metric. Currently, bw and pps are supported.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS). The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec ShowDdosAttackTimelineStats --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowDdosAttackTimelineStats --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "end_time": 1,
    "enterprise_project_id": "value",
    "group_by": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec ShowDdosAttackTimelineStats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_by
    string    Group type
  interval
    integer    Time granularity (s)
  stat_type
    string    Metric type
  values
    array    Value array
  values.key
    integer    Timestamp, which is left aligned with the time granularity. For example, if the time granularity is 5 minutes and the time range is [19:10,19:15), the timestamp is 19:10.
  values.value
    integer    Number of attack requests
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_by": "string",
  "interval": 0,
  "stat_type": "string",
  "values": [
    {
      "key": 0,
      "value": 0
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
### Error response example (HTTP 401)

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
