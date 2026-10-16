# DeleteHotkeyScanTask

This API is used to delete a hot key analysis task.

- Service: DCS (DCS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/instances/{{instance_id}}/hotkey-task/{{hotkey_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --hotkey_id
    required    string    path    ID of a hot key analysis task.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS DeleteHotkeyScanTask --cli-profile=profileName --project_id=value --hotkey_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4922",
  "error_msg": "Does not support hotkey analyze."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
