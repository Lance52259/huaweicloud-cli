# GetLongAkskConfig

This API is used to obtain the global OBS access secret of a project.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/projects/{{project_id}}/longaksk/config`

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
hcloud CCE GetLongAkskConfig/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  hasUploadedLongAKSK
    boolean    **Definition**: 
    Whether the global OBS access secret is uploaded for the project. 
    **Constraints**: 
    N/A 
    **Options**: 
    - **false**: The global OBS access secret is not uploaded. 
    - **true**: The global OBS access secret is uploaded. 
    
    **Default value**: 
    N/A
  enableLongAKSKInNewCluster
    boolean    **Definition**:
    Whether to enable the global OBS access secret for a new cluster.
    **Constraints**:
    N/A 
    **Options**: 
    - **false**: The global OBS access secret is not enabled for the new cluster. 
    - **true**: The global OBS access secret is enabled for the new cluster. 
    
    **Default value**: 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enableLongAKSKInNewCluster": true,
  "hasUploadedLongAKSK": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
