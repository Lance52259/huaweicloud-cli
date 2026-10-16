# CreateManualBackup

This API is used to create a manual backup for a DB instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/backups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --backup.instance_id
    required    string    body    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --backup.name
    required    string    body    Specifies the manual backup name.
    The value must be 4 to 64 characters in length and start with a letter (from A to Z or from a to z). It is case-sensitive and can contain only letters, digits (from 0 to 9), hyphens (-), and underscores (_).
  --backup.description
    optional    string    body    Specifies the manual backup description.
    The description must consist of a maximum of 256 characters and cannot contain the following special characters: >!<"&'=
```

## Examples

```bash
hcloud DDS CreateManualBackup --cli-profile=profileName --project_id=value --backup.instance_id=value --backup.name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    The ID of the asynchronous manual backup task.
  backup_id
    string    Indicates the manual backup ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_id": "bf9ee62a7f7044c583c6765c916c36edbr02",
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
