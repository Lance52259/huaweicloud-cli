# ShowSecurityAdmin

This API is used to obtain the security administrator.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/admin`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
```

## Examples

```bash
hcloud DataArtsStudio ShowSecurityAdmin --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  manager_type
    string    Administrator type. The value can be **USER** or **USER_GROUP**.
  manager_id
    string    Administrator ID. If the administrator type is user, set this parameter to the IAM user ID. If the administrator type is user group, set this parameter to the IAM user group ID.
  manager_name
    string    Administrator name. If the administrator type is user, set this parameter to the IAM username. If the administrator type is user group, set this parameter to the IAM user group name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "manager_id": "0833a5737480d53b2f25c010dc1a7b88",
  "manager_name": "test_user",
  "manager_type": "USER"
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
