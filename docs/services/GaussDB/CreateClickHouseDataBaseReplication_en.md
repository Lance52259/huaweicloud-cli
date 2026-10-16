# CreateClickHouseDataBaseReplication

This API is used to create a data synchronization task.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/replication`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    ClickHouse instance ID, which is compliant with the UUID format.
  --source_database
    required    string    body    Source database.
  --source_instance_id
    required    string    body    Source instance ID.
  --source_node_id
    optional    string    body    Source node ID. TaurusDB read replica ID. If this parameter is left blank, the ID of the primary node is used.
```

## Examples

1. Run `hcloud GaussDB CreateClickHouseDataBaseReplication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateClickHouseDataBaseReplication --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "source_database": "value",
    "source_instance_id": "value",
    "source_node_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateClickHouseDataBaseReplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the created task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "18ef8ee3-b880-4851-8978-bb6acbd4e695"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
