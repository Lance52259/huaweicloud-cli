# CreateCollectorChannelOperation

This API is used to execute a collection channel operation.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels/{{channel_id}}/operation`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --channel_id
    required    string    path    Collection channel ID.
  --workspace_id
    required    string    path    Workspace ID.
  --action
    optional    string    body    **Definition**
    Node running status monitoring.
    - **START**: started
    - **STOP**: stopped
    - **REMOVE**: removed
    - **RESTART**: restarted
    - **REFRESH**: refreshed
    - **INSTALL**: being installed
    
    **Constraints**
    N/A
    **Range**
    - **START**
    - **STOP**
    - **REMOVE**
    - **RESTART**
    - **REFRESH**
    - **INSTALL**
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud SecMaster CreateCollectorChannelOperation/v1 --cli-profile=profileName --project_id=value --channel_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Created successfully.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
