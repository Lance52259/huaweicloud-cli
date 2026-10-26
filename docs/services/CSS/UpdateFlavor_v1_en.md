# UpdateFlavor

This API is used to modify the specifications of a cluster. Only the nodes of the ESS type can be modified.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/flavor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose specifications you want to change.
  --newFlavorId
    required    string    body    ID of the new flavor. This parameter is obtained by calling the [Obtaining the Instance Specifications List] (ListFlavors.xml) API. The API compares the values of the **name** attribute and obtains the ID of the flavor higher than the current flavor. Only the node specifications of the same Elasticsearch engine version can be changed.
  --clusterLoadCheck
    optional    boolean    body    Does changing the cluster specification require checking the cluster load?
  --isAutoPay
    optional    integer    body    Whether to enable automatic payment from your Huawei Cloud account. This parameter takes effect only for yearly/monthly clusters.
    
    - **1**: Yes. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your Huawei Cloud account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still modify the discounts and coupons that were automatically selected.)
    
    - **0**: No. (The customer needs to manually pay for the bill. Discounts and coupons can be used.) The default value is **0**.
  --needCheckClusterStatus
    optional    boolean    body    Does changing the cluster specification require checking the cluster status?
  --needCheckReplica
    optional    boolean    body    Whether to check replicas. The value can be **true** or **false**. The check is enabled by default.
    - **true**: Replicas are checked.
    - **false**: Replicas are not checked.
  --operationType
    optional    string    body    Change the operation type of specifications.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS UpdateFlavor/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateFlavor/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "clusterLoadCheck": true,
    "isAutoPay": 1,
    "needCheckClusterStatus": true,
    "needCheckReplica": true,
    "newFlavorId": "value",
    "operationType": "value"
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
hcloud CSS UpdateFlavor/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
