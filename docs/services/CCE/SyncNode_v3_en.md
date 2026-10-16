# SyncNode

This API is used to synchronize nodes.


- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v2/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/{{node_id}}/sync`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --node_id
    required    string    path    **Definition**
    Node ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints**
    N/A 
    **Range**
    N/A 
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CCE SyncNode/v3 --cli-profile=profileName --project_id=value --cluster_id=value --node_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    **Definition** 
    The value is fixed at **Sync node success**, which indicates that the node has been synchronized. 
    **Constraints**
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
"\"Sync node success\""
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
