# ImportBatchCreateJobs

This API is used to import the task template to create tasks in batches.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/template`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --file
    required    file    formData    Template file to be uploaded.
  --type
    optional    string    formData    Task type, such as migration, synchronization, and DR.
    - migration
    - sync
    - cloudDataGuard
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ImportBatchCreateJobs/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ImportBatchCreateJobs/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ImportBatchCreateJobs/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  async_job_id
    string    ID of the tasks created in batches by importing a template.
  import_error_messages.[N].sheet_name
    string    Sheet name.
  import_error_messages.[N].row_rum
    string    Row No.
  import_error_messages.[N].value
    string    Field value.
  import_error_messages.[N].error_message
    string    Error message.
  error_code
    string    Error code.
  error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "async_job_id ": "dc6016cf-f3b6-4c2d-b4d7-5084b0fdf456"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10120001",
  "error_msg": "Failed to parse the imported file.",
  "import_error_messages": [
    {
      "error_message": "base_info.tags parse object failed.",
      "row_rum": "10",
      "sheet_name": "sheet0",
      "value": "test"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
