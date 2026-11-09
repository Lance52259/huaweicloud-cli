# CreateStarRocksDataReplication

This API is used to create a data synchronization task for a StarRocks instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/databases/replication`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    StarRocks instance ID, which is compliant with the UUID format.
  --source_database
    required    string    body    Source database.
  --source_instance_id
    required    string    body    TaurusDB instance ID.
  --target_database
    required    string    body    Destination database.
    The value can contain 3 to 128 characters. Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
  --task_name
    required    string    body    Synchronization task name.
    The value can contain 3 to 128 characters. Only uppercase letters, lowercase letters, digits, and underscores (_) are allowed.
  --source_node_id
    optional    string    body    TaurusDB read replica ID. If this parameter is left blank, the ID of the primary node is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateStarRocksDataReplication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateStarRocksDataReplication --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "source_database": "string",
    "source_instance_id": "string",
    "source_node_id": "string",
    "target_database": "string",
    "task_name": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB CreateStarRocksDataReplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the data synchronization task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "123"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "Instance not found."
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
