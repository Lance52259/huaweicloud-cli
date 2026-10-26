# ShowDbObjectTemplateResult

This API is used to obtain the result of uploading the object import template of a task.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/db-object/template/result`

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
    required    string    query    Type of the uploaded result. The value can be:
    - detail: Obtain the latest uploaded file and verification result. If the uploaded file contains errors, the error cause is marked in the file.
    - synchronized: Obtain the synchronized (delivered) object file result.
    - change: Obtain the results of added and deleted objects (used in task editing).
  --file_export_object_level
    optional    string    query    This parameter is left empty by default. This API is used to query the column processing and import progress if column-level import is used. The value is **column**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowDbObjectTemplateResult/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowDbObjectTemplateResult/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "file_export_object_level": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ShowDbObjectTemplateResult/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
        -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10030008",
  "error_msg": "Failed to download the file."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
