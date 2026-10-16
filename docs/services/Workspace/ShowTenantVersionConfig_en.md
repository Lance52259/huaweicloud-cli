# ShowTenantVersionConfig

Queries details about a version.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/version-config/{{version_config_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_config_id
    required    string    path    Version configuration ID.
```

## Examples

```bash
hcloud Workspace ShowTenantVersionConfig --cli-profile=profileName --project_id=value --version_config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Tenant version configuration ID.
  project_id
    string    Project ID.
  version_config_id
    string    Associated version configuration table ID.
  custom_release_note
    string    Custom version description.
  release_note
    string    Update description.
  version_download_url
    string    Version download address.
  created_at
    string    Creation time.
  updated_at
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2024-01-01T00:00:00",
  "custom_release_note": "Custom description.",
  "id": "tvc_001",
  "project_id": "tenant001",
  "release_note": "Update description.",
  "updated_at": "2024-01-01T00:00:00",
  "version_config_id": "vc_001",
  "version_download_url": "https://example.com/download"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
