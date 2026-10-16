# ValidateJobName

This API is used to verify a task name during task creation.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/name-validation`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --name
    required    string    body    - Name of a migration, synchronization, DR, or subscription task. The name must contain 4 to 50 characters and start with a letter. It can contain only letters, digits, hyphens (-), and underscores (_). The task name must be unique.
    - Name of a backup migration task. The name must contain 4 to 80 characters and start with a letter. It can contain only letters, digits, hyphens (-), and underscores (_). The task name must be unique.
  --type
    required    string    body    Task type.
    - trans
    - subscription
    - offline
```

## Examples

```bash
hcloud DRS ValidateJobName/v5 --cli-profile=profileName --project_id=value --name=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_valid
    boolean    Whether a task name is valid.
  error_code
    string    Error code.
  error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_valid": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.M00277",
  "error_msg": "The task name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
