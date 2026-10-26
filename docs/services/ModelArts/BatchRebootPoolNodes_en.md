# BatchRebootPoolNodes

This API is used to restart nodes in a specified resource pool in batches. This API is used when you need to update the system, change configurations, rectify faults, or maintain nodes in a resource pool. Before using this API, ensure that the resource pool has been created and is available, the node is running in the resource pool, and you have the permission to restart the node. After the restart, the specified nodes are restarted, and other nodes in the resource pool are running properly. If the resource pool does not exist, the node is not in the resource pool, the node is not running, or you do not have the required permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-reboot`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    **Definition**: Resource pool name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --nodeNames.[N]
    required    array<string>    body    **Definition**: Node name set.
    **Constraints**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts BatchRebootPoolNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts BatchRebootPoolNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
hcloud ModelArts BatchRebootPoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  nodeNames.[N]
    array<string>    **Definition**: Node name set.
    **Constraints**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nodeNames": [
    "os-node-created-vrvrq",
    "os-node-created-4jczv"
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
