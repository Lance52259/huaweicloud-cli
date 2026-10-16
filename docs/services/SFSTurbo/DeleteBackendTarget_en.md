# DeleteBackendTarget

This API is used to delete a backend target.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/targets/{{target_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --target_id
    required    string    path    Target ID
  --delete_data_in_file_system
    optional    boolean    query    Whether to delete the corresponding file system interworking directory and data files in it. The default value is **false**. Deleted data cannot be recovered.
```

## Examples

```bash
hcloud SFSTurbo DeleteBackendTarget --cli-profile=profileName --project_id=value --share_id=value --target_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  target_id
    string    Target ID
  delete_data_in_file_system
    boolean    Whether to delete the corresponding file system interworking directory and data files in it.
  lifecycle
    string    Target status returned. Only **DELETING** and **FAILED** are supported.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "delete_data_in_file_system": false,
  "life_cycle": "DELETING",
  "target_id": "00000334-xxxx-402d-a5d4-bxxxxx87b939"
}
```
### Error response example (HTTP 404)

```json
{
  "errCode": "SFS.TURBO.0126",
  "errMsg": "target not found, not bound yet"
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "internal server error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
