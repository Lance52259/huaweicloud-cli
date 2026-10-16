# StopJobAction

This API is used to stop a task with a specified ID.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/{{job_id}}/stop`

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
  --is_force_stop
    optional    boolean    body    If a task is forcibly stopped, the value is **true**. The default value is **false**.
```

## Examples

```bash
hcloud DRS StopJobAction/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
  id
    string    Task ID.
  name
    string    Task name.
  status
    string    Operation result.
    Values: **success** and **failed**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job id."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
