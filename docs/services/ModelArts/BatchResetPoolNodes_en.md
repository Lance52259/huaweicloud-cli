# BatchResetPoolNodes

This API is used to reset a node to the initial state and clear data and configurations on the node. This API is used when you need to reset a node to the factory or initial state when the node is faulty, the configuration is incorrect, the node needs to be redeployed, or the system needs to be restored. Before using this API, ensure that the node exists and the user has the administrator permission. After the reset, all data and configurations on the node are cleared, and the node is restarted and restored to the initial state. If the node does not exist, you do not have the permission to perform operations on the node, or the node cannot be reset (for example, a task is running), the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-reset`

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
  --nodeNames.[N]
    required    array<string>    body    **Definition**: List of names of nodes to be reset.
    **Constraints**: N/A
  --rollingConfig.maxUnavailable
    required    integer    body    **Definition**: Number or percentage of nodes to be reset in rolling mode. If **strategy** is set to **RollingByNumber**, this parameter indicates the number of nodes that can be reset at the same time. If **strategy** is set to **RollingByPercent**, this parameter indicates the maximum percentage of nodes that can be reset at the same time.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --rollingConfig.strategy
    required    string    body    **Definition**: Rolling policy.
    **Constraints**: N/A
    **Range**:
    - **RollingByNumber**: Indicates the number of nodes that can be reset at the same time. For example, if this parameter is set to **10**, a maximum of 10 nodes can be reset at a time.
    - **RollingByPercent**: Indicates the maximum percentage of nodes that can be reset at the same time. For example, if this parameter is set to **10**, a maximum of 10/ %nodes can be reset at a time.
    **Default Value**: N/A
  --nodeConfig.imageId
    optional    string    body    **Definition**: Image ID of the node.
    **Constraints**: N/A
  --nodeConfig.imageType
    optional    string    body    **Definition**: Image type of the node.
    **Constraints**: N/A
  --nodeConfig.name
    optional    string    body    **Definition**: Image name of the node. This parameter is used only when the **os** field is not specified.
    **Constraints**: N/A
  --nodeConfig.os
    optional    string    body    **Definition**: Image name of the node. If this parameter is not specified, the value is that of the **name** field.
    **Constraints**: N/A
  --nodeConfig.runtime
    optional    string    body    **Definition**: Container runtime of the node.
    **Constraints**: N/A
    **Range**: The value can only be **docker** or **containerd**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts BatchResetPoolNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts BatchResetPoolNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "nodeConfig": {
      "imageId": "string",
      "imageType": "private",
      "name": "string",
      "os": "string",
      "runtime": "docker"
    },
    "nodeNames": [
      {}
    ],
    "rollingConfig": {
      "maxUnavailable": 0,
      "strategy": "string"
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
hcloud ModelArts BatchResetPoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**: ID of an asynchronous task.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "f234a869-f8ee-4b51-8255-3cbede368aba"
}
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
