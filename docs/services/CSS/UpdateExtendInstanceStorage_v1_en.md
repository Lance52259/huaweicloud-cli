# UpdateExtendInstanceStorage

This API is used to add instances of different types and expand instance storage capacity in a cluster. This API is available for clusters with master, client, or cold data nodes.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/role_extend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to scale out.
  --grow.[N].disksize
    required    integer    body    Storage capacity of the instance you want to add. The total storage capacity of existing instances and newly added instances in a cluster cannot exceed the maximum instance storage capacity allowed when a cluster is being created.
    Unit: GB
    - The number of ess and ess-cold nodes must be a multiple of 20.
    - Storage capacity of ess-master and ess-client nodes cannot be expanded.
  --grow.[N].nodesize
    required    integer    body    Number of instances you want to add. The total number of existing instances and newly added instances in a cluster cannot exceed 32.
  --grow.[N].type
    required    string    body    Type of the instance to be scaled out. Select at least one from **ess**, **ess-master**, and **ess-client**. A type can be selected once only.
    
    You can only add instances, rather than increase storage capacity, on nodes of the **ess-master** and **ess-client** types.
  --is_auto_pay
    optional    integer    body    Whether to enable automatic payment from your Huawei Cloud account. This parameter takes effect only for yearly/monthly clusters.
    
    
    
    - **1**: Yes. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your Huawei Cloud account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still modify the discounts and coupons that were automatically selected.)
    
    
    
    - **0**: No. (The customer needs to manually pay for the bill. Discounts and coupons can be used.) The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS UpdateExtendInstanceStorage/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateExtendInstanceStorage/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "grow": [
      {
        "disksize": 1,
        "nodesize": 1,
        "type": "value"
      }
    ],
    "is_auto_pay": 1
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
hcloud CSS UpdateExtendInstanceStorage/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  "id": "4f3deec3-efa8-4598-bf91-560aad1377a3"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
