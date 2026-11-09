# ExpandCluster

This API is used to scale out an MRS cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/expand`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --count
    required    integer    body    Number of nodes to be added
  --node_group_name
    required    string    body    Node group name
  --az_code
    optional    string    body    AZ code. Multiple AZs can be specified and separated by commas (,) in cross-AZ scaling. If this parameter is left empty or set to **""**, cross-AZ scaling verification is not required.
  --scale_without_start
    optional    boolean    body    Whether to perform a scale-out without starting components on the added nodes. The default value is **false**, indicating that the components are started.
    
    - **true**: not to start components after scale-out.
    - **false**: start components after scale-out.
  --skip_bootstrap_scripts
    optional    boolean    body    Specifies whether to skip the bootstrap action specified during cluster creation on the new node during scale-out. The default value is **true**, indicating that the bootstrap action is not performed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS ExpandCluster/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS ExpandCluster/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "az_code": "xx-xxxx-xx-a",
    "count": 1,
    "node_group_name": "node_group_1",
    "scale_without_start": false,
    "skip_bootstrap_scripts": false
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
hcloud MRS ExpandCluster/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID. When you scale out a yearly/monthly node group, the order ID generated during the scale-up is returned. You need to pay for the order on the order payment page to trigger the scale-up.
  result
    string    Operation result. **succeeded** indicates that the operation is successful, and **failed** indicates that the operation fails. This field is returned with its value of **success** if the request for scaling out a non-yearly/monthly node group is successfully issued.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS2308231XXXXXXXX",
  "result": "successed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
