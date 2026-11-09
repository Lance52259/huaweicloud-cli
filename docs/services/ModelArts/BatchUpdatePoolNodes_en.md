# BatchUpdatePoolNodes

This API is used to modify the configuration or attributes of multiple nodes at the same time. Each node can execute the update process independently during batch operations. Use this API when you need to upgrade node software versions, manage resource tags, adjust resource allocation policies, apply security fixes, or synchronize configuration changes. To use it, ensure the target nodes exist, have administrator rights, and are operational (not locked or under maintenance). Provide a valid node list and update parameters like configurations or version numbers. After the update, nodes adopt the new settings and become available, replacing old configurations. If issues arise, like missing nodes, insufficient permissions, incorrect node states (like under maintenance), invalid parameters, or incomplete data, the system returns errors such as 404 node not found, 403 permission denied, or 400 parameter validation failed.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    **Definition**: Resource pool ID. The value is the **metadata.name** field in the resource pool details.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
  --action
    required    string    body    **Definition**: Node update type.
    **Constraints**: N/A.
    **Range**:
    - **openHaRedundant**: Enable HA redundancy.
    - **closeHaRedundant**: Disable HA redundancy.
    - **createTags**: Batch add node resource tags.
    - **deleteTags**: Batch delete node resource tags.
    **Default Value**: N/A.
  --nodeNames.[N]
    required    array<string>    body    **Definition**: List of nodes to be updated.
    **Constraints**: N/A.
  --driver.updateStrategy
    optional    string    body    **Definition**: Node driver upgrade policy.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
  --driver.version
    optional    string    body    **Definition**: Driver version on the node.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
  --haRedundantEffect
    optional    string    body    **Definition**: HA redundancy tag effect.
    **Constraints**: N/A
    **Range**:
    - **NoSchedule**: No scheduling is allowed.
    - **NoExecute**: No execution is allowed.
    **Default Value**: **NoSchedule**
  --tags.[N].key
    optional    string    body    **Definition**: Tag key. It can contain letters, digits, spaces, and special characters (_.:=+-@), but cannot start or end with a space or start with **_sys_**.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
  --tags.[N].value
    optional    string    body    **Definition**: Tag value. Can contain letters, digits, spaces, and special characters _.:=+-@ but cannot start or end with a space.
    **Constraints**: N/A.
    **Range**: N/A.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts BatchUpdatePoolNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts BatchUpdatePoolNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "true",
    "driver": {
      "updateStrategy": "string",
      "version": "string"
    },
    "haRedundantEffect": "string",
    "nodeNames": [
      {}
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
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
hcloud ModelArts BatchUpdatePoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  successNodeNames.[N]
    array<string>    **Definition**: List of nodes that are successfully updated.
  failNodeNames.[N]
    array<string>    **Definition**: List of nodes that fail to be updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "successNodeNames": [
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
