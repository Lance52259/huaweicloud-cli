# ListSlowlogStatistics

This API is used to query and collect statistics on slow query logs.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/slowlog/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --cur_page
    required    integer    query    Current page number
  --end_date
    required    string    query    End time in the "yyyy-mm-ddThh:mm:ssZ" format. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  --per_page
    required    integer    query    Number of records on each page. The value ranges from 0 to 100.
  --start_date
    required    string    query    Start time in the "yyyy-mm-ddThh:mm:ssZ" format. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  --type
    required    string    query    Statement type. **ALL** indicates that all statement types are queried. Valid value:
     - **INSERT**
     - **UPDATE**
     - **SELECT**
     - **DELETE**
     - **CREATE**
     - **ALL**
  --sort
    optional    string    query    Value: **executeTime**, indicating sorting slow query logs by execution time in descending order. If this parameter is left empty or set to other values, the slow query logs are sorted by executions in descending order.
```

## Examples

1. Run `hcloud RDS ListSlowlogStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListSlowlogStatistics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "end_date": "value",
    "per_page": 1,
    "sort": "value",
    "start_date": "value",
    "type": "value"
  }
}
```

```bash
hcloud RDS ListSlowlogStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pageNumber": 1,
  "pageRecord": 100,
  "slowLogList": [],
  "totalRecord": 0
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
