# UpdateSecretStage

Update the version status of a secret.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/secrets/{{secret_name}}/stages/{{stage_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --secret_name
    required    string    path    Secret name
  --stage_name
    required    string    path    Name of a secret version status. Complies with '^[a-zA-Z0-9._-]{1,64}$'.
  --version_id
    required    string    body    Version identifier of a secret.
```

## Examples

```bash
hcloud CSMS UpdateSecretStage --cli-profile=profileName --project_id=value --secret_name=value --stage_name=value --version_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  stage.name
    string    Status of a secret version.
    Constraint: The value can contain up to 64 characters.
  stage.update_time
    integer    Time when a secret version status was updated. The value is a timestamp, that is, the total number of seconds on January 1, 1970 to the current time.
  stage.secret_name
    string    Secret name.
  stage.version_id
    string    Version identifier of a secret
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "stage": {
    "name": "name",
    "secret_name": "secret-name-demo",
    "update_time": 1581507580000,
    "version_id": "v1"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
