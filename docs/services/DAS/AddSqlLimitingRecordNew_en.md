# AddSqlLimitingRecordNew

Add sql limiting record

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/sql-limiting/add-sql-limiting-record`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --engine_type
    required    string    body    Engine type
  --key_str
    required    string    body    sql limit sql keywords rules
  --max_connection
    required    integer    body    Max connections count
  --type
    required    string    body    SQL type
  --automaticity
    optional    boolean    body    Whether it is automated
  --duration
    optional    integer    body    duration time
  --his_sql_limiting_switch
    optional    boolean    body    Historical session rate limiting switch
  --max_waiting
    optional    integer    body    Max waiting time
  --node_ids.[N]
    optional    array<string>    body    Node id list
```

## Examples

1. Run `hcloud DAS AddSqlLimitingRecordNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS AddSqlLimitingRecordNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "automaticity": true,
    "duration": 1,
    "engine_type": "value",
    "his_sql_limiting_switch": true,
    "key_str": "value",
    "max_connection": 1,
    "max_waiting": 1,
    "node_ids": [
      {}
    ],
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS AddSqlLimitingRecordNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    boolean    status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
