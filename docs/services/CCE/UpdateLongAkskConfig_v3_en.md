# UpdateLongAkskConfig

This API is used to update the global OBS access secret of a project.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /api/v3/projects/{{project_id}}/longaksk/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enableLongAKSKInNewCluster
    required    boolean    body    **Definition**: 
    Whether to enable the global OBS access secret for a new cluster. 
    **Constraints**: 
    N/A 
    **Options**: 
    - **false**: The global OBS access secret is not enabled for the new cluster. 
    - **true**: The global OBS access secret is enabled for the new cluster. 
    
    **Default value**: 
    N/A
```

## Examples

```bash
hcloud CCE UpdateLongAkskConfig/v3 --cli-profile=profileName --project_id=value --enableLongAKSKInNewCluster=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
