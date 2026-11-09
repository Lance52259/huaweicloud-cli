# CollectDbObjectsInfo

This API is used to submit the query of database object information. Example:
- If **type** is set to **source**, table information in the source database is queried.
- If table information in the source database changes, set **type** to **source** and **is_refresh** to **true**.
- If the volume of the database table data that has been synchronized to the destination database is too large and data needs to be loaded to the cache, set **type** to **synchronized**.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5.1/{{project_id}}/jobs/{{job_id}}/db-objects/collect`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --type
    required    string    body    Type of the object information to be queried. Values:
    - source: Query information about objects in the source database.
    - modified: Query information about the selected objects that are not delivered.
    - synchronized: Query information about synchronized (delivered) objects. This function is used when a task is in the full or incremental phase.
  --db_names.[N]
    optional    array<string>    body    Information about a specified database.
  --is_refresh
    optional    string    body    Whether to forcibly refresh the query. The value can be:
    - true: indicating that data is queried from the source database again.
    - false: indicating that data is queried from the cache.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS CollectDbObjectsInfo/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS CollectDbObjectsInfo/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "db_names": [
      {}
    ],
    "is_refresh": "string",
    "type": "string"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS CollectDbObjectsInfo/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    Query result ID.
  status
    string    Query status.
    pending: being processed.
    failed: failed.
    success: successful.
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "id": "0eacda0b-9422-4535-8b62-537d1833638b",
  "job_id": "2fccbe0d-4e6b-4957-981a-edca4e2jb201",
  "status": "pending"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
