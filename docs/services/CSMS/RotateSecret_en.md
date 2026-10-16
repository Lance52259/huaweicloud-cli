# RotateSecret

Executes rotation secrets immediately. Creates a new secret version in the specified secret to encrypt and store secret values randomly generated in the background. At the same time, the newly created secret version is marked as SYSCURRENT.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/secrets/{{secret_name}}/rotate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --secret_name
    required    string    path    Secret name
```

## Examples

```bash
hcloud CSMS RotateSecret --cli-profile=profileName --project_id=value --secret_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version_id
    string    Version number identifier for the credential.
  secret_name
    string    The name of the secret.
  rotation_task_id
    string    ID of the secret rotation task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rotate": {
    "rotation_task_id": "a71a4b47-6cac-4f11-92c1-21a165bb6401",
    "secret_name": "test"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
