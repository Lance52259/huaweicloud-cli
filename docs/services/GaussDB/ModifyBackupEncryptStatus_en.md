# ModifyBackupEncryptStatus

This API is used to enable or disable encrypted backup.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/backups/encryption`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID of a tenant in a project.
  --encryption_status
    required    string    body    Whether to enable or disable encrypted backup. The value is case-insensitive.
  --kms_key_id
    optional    string    body    KMS ID. This parameter is mandatory when encrypted backup is enabled and is not required when encrypted backup is disabled.
  --type
    optional    string    body    Encryption type. Currently, only **kms** is supported.
    This parameter is mandatory when encrypted backup is enabled and is not required when encrypted backup is disabled.
    The value is case-insensitive.
```

## Examples

1. Run `hcloud GaussDB ModifyBackupEncryptStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ModifyBackupEncryptStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "encryption_status": "value",
    "kms_key_id": "value",
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ModifyBackupEncryptStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  encryption_status
    string    Whether encrypted backup is enabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "encryption_status": "on"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
