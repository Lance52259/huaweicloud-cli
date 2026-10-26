# ShowHttpAttackTimelineStats

This API is used to query the timeline data of HTTP attack statistics.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/stat/http-attack-timelines`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --end_time
    required    integer    query    End time
  --group_by
    required    string    query    Group type. Currently, only action and attack_category are supported.
  --interval
    required    integer    query    Time granularity (unit: second). Different time ranges have different time granularities. For the time rage of [0,1H], the available time granularities are 1M and 5M. For the time range of (1H,1D], the available time granularities are 1M, 5M, and 1H. For the time range of (1D,3D], the available time granularities are 1M, 5M, 1H, and 1D. For the time range of (3D,7D], the available time granularities are 5M, 1H, and 1D. For the time range of (7D,30D], the available time granularities are 1H and 1D. M indicates minute, H indicates hour, and D indicates day.
  --start_time
    required    integer    query    Start time
  --stat_type
    required    string    query    Metric type. Currently, only req_num is supported.
  --domain_name
    optional    string    query    Domain name.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS). The default value is 0.
  --group_by_value
    optional    string    query    Value corresponding to the group type. (If this parameter is not passed, the total value is used by default.) For example, the action metric type can be log, block, captcha, or js_challenge, and the attack_category metric type can be cc, access_control, bot, or web_app_attack.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec ShowHttpAttackTimelineStats --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpAttackTimelineStats --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "group_by": "value",
    "group_by_value": "value",
    "interval": 1,
    "start_time": 1,
    "stat_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec ShowHttpAttackTimelineStats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_by
    string    Group type
  group_by_value
    string    Value corresponding to the group type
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
  "group_by_value": "string",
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
