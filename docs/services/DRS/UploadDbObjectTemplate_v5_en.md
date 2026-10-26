# UploadDbObjectTemplate

This API is used to upload the object import template of a task.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/{{job_id}}/db-object/template`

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
  --file_import_db_level
    optional    string    query    The file template supports different levels of data synchronization. If this parameter is left blank, the table level is used by default.
    - database: database-level import.
    - table: table-level import.
    - column: column-level import.
  --file_import_mapping_type
    optional    string    query    Mapping scenario of the imported file template. The values are as follows:
    - **table_mapping**: table name mapping
    - **topic_mapping**: topic name mapping
  --file
    required    file    formData    Template file to be uploaded.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS UploadDbObjectTemplate/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS UploadDbObjectTemplate/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "file_import_db_level": "value",
    "file_import_mapping_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS UploadDbObjectTemplate/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  send_success
    boolean    Whether template upload is complete.
  process_status
    string    File parsing status.
    Values: **success** and **failed**
  parsed_success_number
    string    Number of rows that are successfully parsed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "send_success": true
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
