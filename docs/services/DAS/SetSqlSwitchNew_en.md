# SetSqlSwitchNew

Set sql switch

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instance/set-sql-switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    required    string    body    Database engine type
  --instance_id
    required    string    body    Instance ID
  --dead_lock_retention_hours
    optional    integer    body    Dead lock retention hours
  --dead_lock_switch_on
    optional    boolean    body    Dead lock switch
  --full_sql_retention_hours
    optional    integer    body    Full sql retention hours
  --full_sql_switch_on
    optional    boolean    body    Full SQL switch
  --lock_blocking_retention_hours
    optional    integer    body    Lock blocking retention hours
  --lock_blocking_switch_on
    optional    boolean    body    Lock blocking switch
  --slow_sql_retention_hours
    optional    integer    body    Slow sql retention hours
  --slow_sql_switch_on
    optional    boolean    body    Slow sql switch
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS SetSqlSwitchNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS SetSqlSwitchNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dead_lock_retention_hours": 168,
    "dead_lock_switch_on": true,
    "engine_type": "mysql",
    "full_sql_retention_hours": 168,
    "full_sql_switch_on": true,
    "instance_id": "12345",
    "lock_blocking_retention_hours": 168,
    "lock_blocking_switch_on": true,
    "slow_sql_retention_hours": 168,
    "slow_sql_switch_on": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS SetSqlSwitchNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether successful
  status
    integer    Status value
  error_msg
    string    Error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
