# ShowDbObjectTemplateProgress

This API is used to query the progress of uploading the object import template of a task.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/db-object/template/progress`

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
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
  --type
    optional    string    query    This parameter is left empty by default. - column: queries the column processing and import progress if column-level import is used.
```

## Examples

1. Run `hcloud DRS ShowDbObjectTemplateProgress/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowDbObjectTemplateProgress/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud DRS ShowDbObjectTemplateProgress/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "parsed_success_number": "1",
  "process_status": "success"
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
