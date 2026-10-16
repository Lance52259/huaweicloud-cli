# DeleteDeployTask

Deletes an application based on the deployment task ID. This interface will no longer be maintained after September 30, 2024. You are advised to use the DeleteApplication interface of the new version.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `DELETE /v2/tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Deployment task ID.
```

## Examples

```bash
hcloud CodeArtsDeploy DeleteDeployTask --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Deployment task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "b024060ac00749178e72713ae82b0da2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
