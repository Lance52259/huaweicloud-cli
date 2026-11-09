# UpdateClickHouseDataBaseConfig

This API is used to modify data synchronization configurations.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/databases/replication/config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --database
    required    string    body    Database name.
  --source_instance_id
    required    string    body    Source instance ID, which is compliant with the UUID format.
  --value
    required    string    body    Configuration value. Only the synchronization scope can be changed. The whitelist or blacklist type cannot be changed.
    
    For example, if you have configured a whitelist for the data synchronization task, when calling this API:
    You can update"value" to "{\"white_list\":\"test1,test2,test3\"}".
    You cannot update "value" to "{\"black_list\":\"test1,test2,test3\"}".
  --source_node_id
    optional    string    body    Node ID of the source instance.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateClickHouseDataBaseConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateClickHouseDataBaseConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "database": "string",
    "source_instance_id": "string",
    "source_node_id": "string",
    "value": "string"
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
hcloud GaussDB UpdateClickHouseDataBaseConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "job_id": "3077fd46-2924-4513-ae07-82bac7886a9c"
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
