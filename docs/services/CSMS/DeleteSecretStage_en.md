# DeleteSecretStage

Deletes the status of a specified secret version.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/secrets/{{secret_name}}/stages/{{stage_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --secret_name
    required    string    path    Resource identifier of a secret.
  --stage_name
    required    string    path    Name of a secret version status.
```

## Examples

```bash
hcloud CSMS DeleteSecretStage --cli-profile=profileName --project_id=value --secret_name=value --stage_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
