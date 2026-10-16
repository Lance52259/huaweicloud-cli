# SwitchOverCluster

When the cluster status is "Unbalanced", some nodes have more primary instances, resulting in heavy load pressure. In this case, the cluster status is normal, but the overall performance is lower than that in the balanced state. You can perform a primary/standby recovery operation to switch the cluster status to "Available".  
**Constraints**:
 Primary/standby recovery of the cluster is supported only by version 8.1.1.202 and later. 
 Primary/standby recovery of the cluster will briefly interrupt services. The interruption time depends on the user's service volume. It is recommended to perform this operation during off-peak hours.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/switchover`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
```

## Examples

```bash
hcloud DWS SwitchOverCluster --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    Empty response for successful requests.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
