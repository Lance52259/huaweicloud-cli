# ShowFullSqlSample

Full Sql Sample

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/full-sql-sample`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_at
    required    integer    query    end timestamp (ms)
  --sql_template_id
    required    string    query    SQL template ID
  --start_at
    required    integer    query    start timestamp (ms)
```

## Examples

1. Run `hcloud DAS ShowFullSqlSample --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ShowFullSqlSample --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_at": 1,
    "sql_template_id": "value",
    "start_at": 1
  }
}
```

```bash
hcloud DAS ShowFullSqlSample --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sample.sql
    string    SQL
  sample.sql_template_id
    string    SQL template
  sample.database
    string    Database name
  sample.client
    string    client address
  sample.user
    string    username
  sample.execute_at
    integer    execution time
  sample.query_time
    number    execution duration (ms)
  sample.lock_time
    number    lock wait time (ms)
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
