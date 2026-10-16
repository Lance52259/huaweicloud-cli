# UpdateSqlLimit

Modifying SQL Traffic Limiting

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/update`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --db_name
    required    string    body    Name of the database.
  --id
    required    string    body    SQL flow control ID.
  --max_concurrency
    required    integer    body    Number of SQL statements that can be executed at the same time. If the value is less than or equal to 0, the number is not limited. The default value is 0. The value ranges from -1 to 50000.
  --max_waiting
    required    integer    body    Maximum waiting time, in seconds.
```

## Examples

1. Run `hcloud RDS UpdateSqlLimit --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpdateSqlLimit --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "db_name": "value",
    "id": "value",
    "max_concurrency": 1,
    "max_waiting": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS UpdateSqlLimit --cli-profile=profileName --cli-jsonInput=request.json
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
