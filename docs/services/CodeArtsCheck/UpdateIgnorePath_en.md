# UpdateIgnorePath

Shielded directory for task configuration.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `POST /v2/{{project_id}}/tasks/{{task_id}}/config-ignorepath`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Task ID.
  --ignore_path_settings.[N].checkbox_status
    required    string    body    Shielding status. The value can be **unchecked** (unshielded), **all** (all shielded), or **half** (half shielded).
  --ignore_path_settings.[N].file_path
    required    string    body    Directory or file path.
```

## Examples

```bash
hcloud CodeArtsCheck UpdateIgnorePath --cli-profile=profileName --project_id=value --task_id=value --ignore_path_settings.[N].checkbox_status=value --ignore_path_settings.[N].file_path=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "Network busy. Try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
