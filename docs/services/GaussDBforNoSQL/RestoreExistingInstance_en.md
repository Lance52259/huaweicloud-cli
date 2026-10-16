# RestoreExistingInstance

This API is used to restore data to an existing instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/recovery`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID, which can be obtained by following Querying Instances and Details. If there are no instances available, call the API described in Creating an Instance to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --backup_id
    required    string    body    **Definition**
    Backup file name. You can restore a backup file to an existing instance.
    **Range**
    N/A
  --password
    optional    string    body    **Definition**
    Instance password.
    **Range**
    The password can include 8 to 32 characters and contain uppercase letters, lowercase letters, digits, and the following special characters: ~!@#%^*-_=+?
    - If this parameter is not specified, the password stored in the backup file will overwrite the password of the existing instance after restoration is complete.
    - If this parameter is specified, the configured password will overwrite the password of the existing instance after restoration is complete.
```

## Examples

```bash
hcloud GaussDBforNoSQL RestoreExistingInstance --cli-profile=profileName --project_id=value --instance_id=value --backup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
