# SwitchSqlLimit

Enabling, Disabling, or Disabling All SQL Flow Control Functions

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --action
    required    string    body    Indicates the flag of the SQL traffic limiting action.
    open: SQL traffic limiting is enabled.
    close: disables the current SQL traffic limiting.
    disable_all: all SQL traffic limiting is disabled.
  --db_name
    required    string    body    Name of the database.
  --id
    required    string    body    SQL flow control ID.
```

## Examples

1. Run `hcloud RDS SwitchSqlLimit --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SwitchSqlLimit --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "db_name": "value",
    "id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS SwitchSqlLimit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resp": "successful"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
