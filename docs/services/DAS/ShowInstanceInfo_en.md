# ShowInstanceInfo

Show instance information

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instance/get-instance-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_type
    required    string    query    Database engine type
  --instance_id
    required    string    query    Instance ID
```

## Examples

```bash
hcloud DAS ShowInstanceInfo --cli-profile=profileName --project_id=value --engine_type=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    Instance ID
  instance_name
    string    Instance name
  instance_status
    string    Instance status
  version
    string    Instance version number
  engine_type
    string    Engine type
  ip
    string    Client IP
  port
    integer    Client port
  cpu
    integer    Instance CPU cores
  mem
    integer    Instance memory size
  login_flag
    boolean    Whether instance login is enabled
  slow_sql_flag
    boolean    Whether slow SQL is enabled
  deadlock_flag
    boolean    Whether deadlock analysis is enabled
  lock_blocking_flag
    boolean    Whether lock blocking is enabled
  charge_flag
    boolean    Whether the current instance is charged
  full_sql_flag
    boolean    Whether full SQL is enabled
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
