# UpdateFlavorByType

This API is used to modify cluster specifications. The following node types can be changed:
- **ess**: data node
- **ess-cold**: cold data node
- **ess-client**: client node
- **ess-master**: master node

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/{{types}}/flavor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose specifications you want to change.
  --types
    required    string    path    Type of the cluster node you want to modify.
    - ess: data node
    - ess-cold: cold data node
    - ess-client: client node
    - ess-master: master node
  --new_flavor_id
    required    string    body    ID of the new flavor. This parameter is obtained by calling the [Obtaining the Instance Specifications List] (ListFlavors.xml) API. The API compares the values of the **name** attribute and obtains the ID of the flavor higher than the current flavor. Only the node specifications of the same Elasticsearch engine version can be changed.
  --cluster_load_check
    optional    boolean    body    Whether to check cluster load, with values ranging from true or false. Validation is enabled by default.
  --is_auto_pay
    optional    integer    body    Whether to enable automatic payment from your Huawei Cloud account. This parameter takes effect only for yearly/monthly clusters.
    
    - **1**: Yes. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your Huawei Cloud account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still modify the discounts and coupons that were automatically selected.)
    
    - **0**: No. (The customer needs to manually pay for the bill. Discounts and coupons can be used.) The default value is **0**.
  --need_check_cluster_status
    optional    boolean    body    Whether to check the cluster status, with values ranging from true or false. Validation is enabled by default.
  --need_check_replica
    optional    boolean    body    Whether to check replicas. The value can be **true** or **false**. The check is enabled by default.
    - **true**: Replicas are checked.
    - **false**: Replicas are not checked.
    
    Master and client nodes are not data nodes, so they do not need to check replicas no matter this parameter is set to **true** or **false**.
  --operation_type
    optional    string    body    Operation type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS UpdateFlavorByType/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateFlavorByType/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_load_check": true,
    "is_auto_pay": 1,
    "need_check_cluster_status": true,
    "need_check_replica": true,
    "new_flavor_id": "value",
    "operation_type": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "types": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS UpdateFlavorByType/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  orderId
    string    -
  clusterId
    string    -
  changeMode
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "changeMode": 0,
  "clusterId": "string",
  "orderId": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
