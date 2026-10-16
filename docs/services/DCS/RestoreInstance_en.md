# RestoreInstance

This API is used to restore the backup data to a specific DCS instance.
 > Only master/standby and cluster DCS instances can be backed up and restored, while single-node instances cannot.


- Service: DCS (DCS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/restores`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --backup_id
    required    string    body    Backup ID.
  --remark
    optional    string    body    Description of DCS instance restoration.
```

## Examples

```bash
hcloud DCS RestoreInstance --cli-profile=profileName --project_id=value --instance_id=value --backup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  restore_id
    string    ID of the restoration record.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "restore_id": "a6155972-800c-4170-a479-3231e907d2f6"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
