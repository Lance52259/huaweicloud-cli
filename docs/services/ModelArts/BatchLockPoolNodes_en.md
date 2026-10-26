# BatchLockPoolNodes

This API is used to lock node functions in batches. The locked functions cannot be used on the console. This API is used when you need to temporarily disable functions of some nodes to prevent misoperations, or perform system maintenance or tests. You can use this API to lock node functions in batches. Before using this API, ensure that the node function exists and you have the administrator permissions. After the lock operation is complete, the functions of the specified node are disabled on the console, and related operations cannot be performed. If the node function does not exist, you do not have the permission to perform the operation, or the request parameters are invalid, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-lock`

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
  --actions.[N]
    required    array<string>    body    **Definition**: Function type to be changed.
    **Constraints**: N/A
  --nodeNames.[N]
    required    array<string>    body    **Definition**: Names of nodes whose lock status needs to be changed.
    **Constraints**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts BatchLockPoolNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts BatchLockPoolNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actions": [
      {}
    ],
    "nodeNames": [
      {}
    ]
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
hcloud ModelArts BatchLockPoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  nodes.[N].name
    string    *Definition**: ID of the unlocked resource pool node. The value is the same as that of **metadata.name** in the node details.
    **Range**: N/A
  nodes.[N].status
    string    **Definition**: Batch operation result of resource pool nodes.
    **Range**:
    - **failed**: The operation failed.
    - **success**: The operation succeeded.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nodes": [
    {
      "name": "os-node-created-xzz78",
      "status": "success"
    }
  ]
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
