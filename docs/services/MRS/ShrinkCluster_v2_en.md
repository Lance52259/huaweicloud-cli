# ShrinkCluster

This API is used to scale in an MRS cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/shrink`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --node_group_name
    required    string    body    Node group name
  --az_code
    optional    string    body    AZ code. Multiple AZs can be specified and separated by commas (,) in cross-AZ scaling. If this parameter is left empty or set to **""**, cross-AZ scaling verification is not required.
  --count
    optional    integer    body    Number of nodes to be reduced. If a specified node is to be reduced, this parameter can be left blank.
  --force_delete
    optional    boolean    body    If this parameter is enabled and the scale-in fails or the node is abnormal, the host will be forcibly deleted. If **resource_id** is not empty, the default value is **true**. If **resource_ids** is left blank, the default value is **false**.
  --resource_ids.[N]
    optional    array<string>    body    Resource ID list of the nodes to be deleted during scale-in.
    If **resource_ids** is empty, nodes are automatically deleted based on system rules.
    Only abnormal ECS nodes can be deleted.
    The specified node is forcibly deleted.
    You can obtain the value of **resource_id** by calling the host API.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS ShrinkCluster/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS ShrinkCluster/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "az_code": "value",
    "count": 1,
    "force_delete": true,
    "node_group_name": "value",
    "resource_ids": [
      {}
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS ShrinkCluster/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Operation result of the mapping update request. Value **succeeded** indicates that the operation is successful, and value **failed** indicates that the operation fails.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "succeeded"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
