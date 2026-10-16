# AssociateSecurityLevelToEntitie

This API is used to associate a specified security level with an asset.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/asset/entities/guid/{{guid}}/security-level`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
