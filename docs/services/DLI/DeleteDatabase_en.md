# DeleteDatabase

This API is used to delete an empty database. If there are tables in the database to be deleted, delete all tables first.

- Service: DLI (DLI)
- API Version: v1
- Request: `DELETE /v1.0/{{project_id}}/databases/{{database_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    required    string    path    Name of the database to be deleted.
  --async
    optional    boolean    query    -
  --cascade
    optional    boolean    query    -
```

## Examples

```bash
hcloud DLI DeleteDatabase --cli-profile=profileName --project_id=value --database_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  job_id
    string    Deletion job ID returned when a database is deleted asynchronously.
  job_mode
    string    Mode for deleting a database, including synchronous deletion and asynchronous deletion.
  job_type
    string    Type of the job to be deleted during asynchronous job execution.
  message
    string    System prompt. If execution succeeds, the message is left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "job_id": "string",
  "job_mode": "string",
  "job_type": "string",
  "message": "message"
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
