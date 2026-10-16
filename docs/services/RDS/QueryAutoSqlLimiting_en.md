# QueryAutoSqlLimiting

Query auto SQL limiting rules

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/ops/auto-sql-limiting`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. Default en-us.
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud RDS QueryAutoSqlLimiting --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  active_sessions
    integer    Active sessions of the auto SQL limiting rule.
  clear_time
    integer    Maximum limiting duration per time in minutes.
  condition
    string    Relationship between CPU usage and active sessions. Valid values: and, or.
  cpu_usage
    integer    CPU usage of the auto SQL limiting rule.
  db
    array    List of databases to which the limiting rule applies.
  duration
    integer    Duration of the limiting condition event in minutes.
  enable
    boolean    Whether the auto SQL limiting rule is enabled.
  end_time
    string    Daily end time of the auto SQL limiting rule.
  is_keyword
    boolean    Whether it is a keyword limiting rule.
  kill_session_switch
    boolean    Whether the kill session switch is enabled.
  max_concurrency
    integer    Maximum concurrency.
  retain_sql_rule
    boolean    Whether to retain the SQL limiting rule.
  session_allow
    integer    Allowed number of sessions.
  start_time
    string    Daily start time of the auto SQL limiting rule.
  user
    array    List of users to which the limiting rule applies.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active_sessions": 0,
  "clear_time": 0,
  "condition": "string",
  "cpu_usage": 0,
  "db": [
    "string"
  ],
  "duration": 0,
  "enable": true,
  "end_time": "string",
  "is_keyword": true,
  "kill_session_switch": true,
  "max_concurrency": 0,
  "retain_sql_rule": true,
  "session_allow": 0,
  "start_time": "string",
  "user": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
