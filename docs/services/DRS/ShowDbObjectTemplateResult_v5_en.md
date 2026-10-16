# ShowDbObjectTemplateResult

This API is used to obtain the result of uploading the object import template of a task.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/db-object/template/result`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DRS ShowDbObjectTemplateResult/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowDbObjectTemplateResult/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DRS ShowDbObjectTemplateResult/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
