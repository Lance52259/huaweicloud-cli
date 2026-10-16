# MigrateToNodePool

This API is used to migrate a node to a custom node pool. Only nodes in the default node pool can be migrated. Throughout the migration process, the node will remain unaffected and will not require resetting or restarting. Additionally, the original password will be preserved. 
>The URL for cluster management is in the format of **https://Endpoint/uri**, where **uri** specifies the resource path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodepools/{{nodepool_id}}/nodes/migrate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --nodepool_id
    required    string    path    Node pool ID.
  --apiVersion
    required    string    body    **Definition** 
    API version 
    **Constraints** 
    The value is fixed and cannot be changed. 
    **Range** 
    N/A 
    **Default Value**
    v3
  --kind
    required    string    body    **Definition** 
    API type 
    **Constraints** 
    The value is fixed and cannot be changed. 
    **Range** 
    N/A 
    **Default Value**
    List
  --nodeList.[N].nodeID
    required    string    body    **Definition** 
    Node ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
```

## Examples

1. Run `hcloud CCE MigrateToNodePool/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE MigrateToNodePool/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "nodeList": [
      {
        "nodeID": "value"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "nodepool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CCE MigrateToNodePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
