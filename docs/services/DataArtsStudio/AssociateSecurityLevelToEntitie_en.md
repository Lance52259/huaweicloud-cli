# AssociateSecurityLevelToEntitie

This API is used to associate a specified security level with an asset.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/asset/entities/guid/{{guid}}/security-level`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --guid
    required    string    path    Asset ID
  --security-level
    required    string    query    Asset security level
```

## Examples

```bash
hcloud DataArtsStudio AssociateSecurityLevelToEntitie --cli-profile=profileName --project_id=value --workspace=value --guid=value --security-level=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
