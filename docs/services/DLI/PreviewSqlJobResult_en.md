# PreviewSqlJobResult

This API is used to view the job execution result after a job is executed using SQL query statements. Currently, you can only query execution results of jobs of the QUERY type. You can view the first 1,000 result records only. To view all result records, export them first.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/jobs/{{job_id}}/preview`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Job ID.
  --queue-name
    optional    string    query    Name of the execution queue for obtaining job results. If this parameter is not specified, the default system queue is used.
```

## Examples

```bash
hcloud DLI PreviewSqlJobResult --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  input_size
    integer    Amount of data scanned during job execution.
  is_success
    boolean    Whether the request is executed. Value **true** indicates that the request is successfully executed.
  job_id
    string    System prompt. If execution succeeds, the message may be left blank.
  job_type
    string    Job type. The values can be DDL, DCL, IMPORT, EXPORT, QUERY, and INSERT.
    
    Currently, you can only query execution results of jobs of the QUERY type.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  row_count
    integer    Total number of job results.
  rows
    array    Job results set.
  schema
    array    Name and type of the job result column.
  schema.{*}
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "input_size": 50,
  "is_success": true,
  "job_id": "string",
  "job_type": "IMPORT",
  "message": "string",
  "row_count": 5,
  "rows": [
    [
      {}
    ]
  ],
  "schema": [
    {
      "{*}": "string"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
