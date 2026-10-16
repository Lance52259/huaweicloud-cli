# ListPermissions

This API is used to query the cloud services for which AOM 2.0 has been granted permissions.

- Service: AOM (AOM)
- API Version: v2
- Request: `GET /v1/{{project_id}}/aom/auth/grant`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud AOM ListPermissions/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "CCE": {
    "role_name": [
      "CCE FullAccess"
    ],
    "status": true
  },
  "CCI": {
    "role_name": [
      "CCI FullAccess"
    ],
    "status": true
  },
  "CES": {
    "role_name": [
      "CES ReadOnlyAccess"
    ],
    "status": true
  },
  "DMS": {
    "role_name": [
      "DMS UserAccess"
    ],
    "status": true
  },
  "ECS": {
    "role_name": [
      "ECS CommonOperations",
      "ECS ReadOnlyAccess"
    ],
    "status": true
  },
  "LTS": {
    "role_name": [
      "LTS FullAccess"
    ],
    "status": true
  },
  "RMS": {
    "role_name": [
      "RMS ReadOnlyAccess"
    ],
    "status": true
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
