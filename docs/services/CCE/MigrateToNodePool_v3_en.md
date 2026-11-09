# MigrateToNodePool

This API is used to migrate a node to a custom node pool. Only nodes in the default node pool can be migrated. Throughout the migration process, the node will remain unaffected and will not require resetting or restarting. Additionally, the original password will be preserved. 
>The URL for cluster management is in the format of **https://Endpoint/uri**, where **uri** specifies the resource path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodepools/{{nodepool_id}}/nodes/migrate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE MigrateToNodePool/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE MigrateToNodePool/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "nodeList": [
      {
        "nodeID": "string"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE MigrateToNodePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
