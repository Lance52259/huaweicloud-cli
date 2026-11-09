# AddIndependentNode

If you have not enabled the master or client node when creating a cluster, you can call this API to add one.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/type/{{type}}/independent`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster that needs an independent master or client.
  --type
    required    string    path    Node type. Its value can be:
    - **ess-master**: master node
    - **ess-client**: client node
  --type.flavor_ref
    required    string    body    Flavor ID. You can obtain the value of this parameter by calling the API for [Obtaining the Instance Specifications List] (ListFlavors.xml). Select the flavor ID suitable for your cluster version.
  --type.node_size
    required    integer    body    Number of nodes.
    - If the node type is ess-master, the number of nodes must be an odd number in the range 3 to 10.
    - If the node type is ess-client, the number of nodes must be in the range 1 to 32.
  --is_auto_pay
    optional    integer    body    Whether automatic payment is enabled. After placing an order, whether the payment is automatically deducted from the customer's Huawei Cloud account without requiring manual payment by the customer.
  --type.volume_size
    optional    integer    body    **Parameter Explanation**:
    Node storage size.
    **Constraints**:
    - This parameter cannot be set when the flavor_ref parameter is a local disk specification.
    - Must be a multiple of 4 and 10, greater than 0. Unit: GB.
    **Value Range**:
    The disk specification size can be obtained from the diskrange attribute in the [List Instance Specifications](ListFlavors.xml).
    **Default Value**:
    When the flavor_ref parameter is not a local disk specification:
    - For adding an independent cold data node: The default is 100GB, or the minimum disk capacity supported by the node specification, whichever is larger.
    - For adding an independent master or client node: The default size is 40GB and cannot be changed.
    
    > It is recommended to use greater than 100GB for adding an independent cold data node.
  --type.volume_type
    optional    string    body    Node storage type. Its value can be ULTRAHIGH, COMMON, or HIGH.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS AddIndependentNode/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS AddIndependentNode/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_auto_pay": 0,
    "type": {
      "flavor_ref": "string",
      "node_size": 0,
      "volume_size": 0,
      "volume_type": "string"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS AddIndependentNode/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Cluster ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "320afa24-ff2a-4f44-8460-6ba95e512ad4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
