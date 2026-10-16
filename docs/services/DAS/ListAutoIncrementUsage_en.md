# ListAutoIncrementUsage

Query auto-increment quota usage

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/list-auto-increment-usage`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language preference
  --instance_id
    required    string    path    Instance ID
  --ratio
    required    string    body    Filter value for auto-increment ID usage ratio. Only returns data exceeding this ratio. Accepts decimal values between 0~1 (default is 0).
  --real_time
    required    boolean    body    Whether to fetch real-time data:
    true: Query and calculate data from the instance in real-time. The minimum query granularity is 10 minutes (if data is within 10 minutes, real-time query won't occur even when true is passed).
    false: Returns cached data if available from the last two hours, otherwise queries the latest data from the instance.
  --database.[N]
    optional    array<string>    body    Database name(s). When provided, queries auto-increment ID usage for tables in specified databases. When omitted, queries all databases on the instance.
  --limit
    optional    string    body    Number of items to retrieve per request
  --offsite
    optional    string    body    Offset value
```

## Examples

1. Run `hcloud DAS ListAutoIncrementUsage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListAutoIncrementUsage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "database": [
      {}
    ],
    "limit": "value",
    "offsite": "value",
    "ratio": "value",
    "real_time": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListAutoIncrementUsage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Task execution status.
    Possible values:
    • "Running" - Task is in progress
    • "Completed" - Task completed successfully
    • "Failed" - Task failed
  total
    integer    Count/quantity
  auto_increment_usage_list.[N].database
    string    Database name
  auto_increment_usage_list.[N].table
    string    Table name
  auto_increment_usage_list.[N].column
    string    Column name
  auto_increment_usage_list.[N].current_value
    string    Current value of auto-increment ID
  auto_increment_usage_list.[N].max_value
    string    Maximum value supported by the auto-increment ID data type
  auto_increment_usage_list.[N].ratio
    string    Usage ratio of auto-increment ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auto_increment_usage_list": [
    "string"
  ],
  "status": "Completed",
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
