# BatchResizePoolNodes

This API is used to adjust the specifications (such as step) of a specified node. For example, you can expand the node from 8-node supernode to 16-node supernode. This API is used when you need to adjust the resource capacity of a node, optimize resource utilization, or upgrade the system based on service requirements. Before using this API, ensure that the node has been created and can be modified, the target specifications are supported, and the user has the administrator permissions. After the specifications are changed, the resource capacity of the node is adjusted as required, and related services and configurations are reloaded to adapt to the new specifications. If the node does not exist, the node cannot be modified, the target specifications are not supported, or the user does not have the permission to perform the operation, an error message will be returned.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-resize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    **Definition**: Resource pool ID. The value is the **metadata.name** field in the resource pool details.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --nodes.[N].batchUID
    optional    string    body    **Definition**: Node batch ID, which is required for batch change and can be obtained from the **os.modelarts.node/batch.uid** tag of the node.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --nodes.[N].deleteNodeNames.[N]
    optional    array<string>    body    **Definition**: List of nodes to be scaled in a batch scale-in scenario.
    **Constraints**: N/A
  --source.creatingStep
    optional    object    body    **Definition**: Step.
    **Constraints**: N/A
  --source.flavor
    optional    string    body    **Definition**: Flavor.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --source.nodePool
    optional    string    body    **Definition**: Node pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --target.creatingStep
    optional    object    body    **Definition**: Step.
    **Constraints**: N/A
  --target.flavor
    optional    string    body    **Definition**: Flavor.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --target.nodePool
    optional    string    body    **Definition**: Node pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts BatchResizePoolNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts BatchResizePoolNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "nodes": [
      {
        "batchUID": "value",
        "deleteNodeNames": [
          {}
        ]
      }
    ],
    "source": {
      "creatingStep": "value",
      "flavor": "value",
      "nodePool": "value"
    },
    "target": {
      "creatingStep": "value",
      "flavor": "value",
      "nodePool": "value"
    }
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts BatchResizePoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "pool not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
