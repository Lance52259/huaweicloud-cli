# ShowInstanceDatabase

This API is used to query logicdb detail.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/databases/{{database_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    required    string    path    database name
  --instance_id
    required    string    path    instance id.
```

## Examples

```bash
hcloud DDM ShowInstanceDatabase --cli-profile=profileName --project_id=value --database_name=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "created": "2025-02-10T07:18:26+0000",
  "date_nodes": [
    {
      "cpu": 2,
      "engine_name": "mysql",
      "engine_version": "5.7",
      "id": "253883****089960d3fb38161b57in01",
      "mem": 4,
      "name": "mysql*****YwVuVoio6g8AnF5oUH5i",
      "status": "normal"
    }
  ],
  "name": "ddm_db_test",
  "shard_mode": "cluster",
  "shard_number": 2,
  "shards": [
    {
      "data_node_id": "253883d46****d3fb38161b57in01",
      "physical_db_name": "ddm_db_test_0000",
      "shard_index": 0,
      "status": "RUNNING"
    },
    {
      "data_node_id": "253883d4*****9960d3fb38161b57in01",
      "physical_db_name": "ddm_db_test_0001",
      "shard_index": 1,
      "status": "RUNNING"
    }
  ],
  "status": "RUNNING",
  "updated": "2025-02-10T07:18:26+0000"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.290015",
  "error_msg": "Failed to process the request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
