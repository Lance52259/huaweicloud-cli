# CreateSecuritySecrecyLevel

This API is used to create a security level.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/data-classification/secrecy-level`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --description
    optional    string    body    Security level description
  --name
    optional    string    body    Security level name. The name must be unique and can contain only letters, digits, and underscores (_).
```

## Examples

```bash
hcloud DataArtsStudio CreateSecuritySecrecyLevel --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  secrecy_level_id
    string    Security level ID
  secrecy_level_name
    string    Security level name
  secrecy_level_number
    integer    Security level No.
  description
    string    Security level description
  created_by
    string    Creator
  created_at
    integer    Creation time
  updated_by
    string    Updater
  updated_at
    integer    Update time
  instance_id
    string    DataArts Studio instance ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": 1668998595733,
  "created_by": "ei_dayu_xxxxxx_01",
  "description": "test secrecy level",
  "instance_id": "ff1b509366614b23a51866233c696501",
  "secrecy_level_id": "8a948095841c87e90184980d01a20000",
  "secrecy_level_name": "test_secrecy_level",
  "secrecy_level_number": 1,
  "updated_at": 1709558070704,
  "updated_by": "ei_dayu_xxxxxx_01"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
