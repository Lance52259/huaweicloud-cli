# BatchDrainPoolNodes

This API is used to batch drain nodes. You can use this API to stop the service processing capabilities of specified nodes and release related resources. This API applies to the following scenarios: When the system needs to isolate faults urgently, reclaim resources, perform version upgrade or maintenance operations, you can use this API to suspend the service traffic of the target nodes in batches to ensure service stability during operations. Before using this API, ensure that the target nodes already exist, you have the administrator permissions, the nodes are running and not locked, and the resource pool meets the capacity constraints after drainage (for example, the minimum number of available nodes). In addition, a valid node list and drainage policies (for example, immediate drainage or delayed drainage) must be provided as input parameters. After the operation is complete, the specified node stops receiving new tasks and gradually releases resources. The original service data is retained or migrated according to the policies. If issues arise, like missing nodes, insufficient permissions, incorrect node states (like under maintenance), insufficient capacity of resource pools, or missing input parameters, the system returns errors such as 404 (Node not found), 403 (Permission denied), and 400 (Parameter verification failed).

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-drain`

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
    **Range*: The value can contain 36 to 63 characters. It must start with a lowercase letter and cannot end with a hyphen (-). Digits and hyphens (-) are allowed.
    **Default Value**: N/A
  --nodeNames.[N]
    required    array<string>    body    **Definition**: Node names.
    **Constraints**: A maximum of 10 nodes are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts BatchDrainPoolNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts BatchDrainPoolNodes --skeleton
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
hcloud ModelArts BatchDrainPoolNodes --cli-profile=profileName --cli-jsonInput=request.json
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
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request. node cannot be drained because it is not in pool"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
