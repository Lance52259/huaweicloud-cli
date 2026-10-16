# ShowHttpAttackDistributionStats

This API is used to query HTTP attack distribution data.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/stat/http-attack-distribution`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --end_time
    required    integer    query    End time, which is a timestamp in seconds.
  --group_by
    required    string    query    Currently, the value can be action (protection action) or attack_type (attack type).
  --start_time
    required    integer    query    Start time, which is a timestamp in seconds.
  --stat_type
    required    string    query    Type of a security statistic metric.
    For example, req_num (number of requests) and bw (bandwidth). Currently, only req_num is supported.
  --domain_name
    optional    string    query    Domain name.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS). The default value is 0.
```

## Examples

1. Run `hcloud EdgeSec ShowHttpAttackDistributionStats --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpAttackDistributionStats --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "group_by": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

```bash
hcloud EdgeSec ShowHttpAttackDistributionStats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  end_time
    integer    End time
  group_by
    string    Statistics grouping dimension
  start_time
    integer    Start time
  stat_num
    integer    Statistical quantity
  stat_type
    string    Security statistics metric type
  values
    array    Statistics array
  values.key
    string    Subcategory corresponding to the request parameter group_by. For example, in the API for querying the HTTP attack distribution statistics, if group_by is action, the key can be log, block, captcha, or js_challenge. In the API for querying top HTTP attack statistics, if group_by is url, the key can be the requested URL, for example, /abc.
  values.value
    integer    Number of attack requests
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "end_time": 0,
  "group_by": "string",
  "start_time": 0,
  "stat_num": 0,
  "stat_type": "string",
  "values": [
    {
      "key": "string",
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
