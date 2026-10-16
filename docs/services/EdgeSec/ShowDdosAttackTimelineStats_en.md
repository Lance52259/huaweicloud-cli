# ShowDdosAttackTimelineStats

This API is used to query the timeline data of DDoS attack statistics.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/stat/ddos-attack-timelines`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud EdgeSec ShowDdosAttackTimelineStats --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowDdosAttackTimelineStats --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud EdgeSec ShowDdosAttackTimelineStats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
