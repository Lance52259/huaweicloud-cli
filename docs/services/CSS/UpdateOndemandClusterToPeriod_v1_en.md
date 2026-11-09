# UpdateOndemandClusterToPeriod

This API is used to change the cluster billing mode from pay-per-use to yearly/monthly.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/cluster/{{cluster_id}}/period`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster that you want to change the billing mode to yearly/monthly.
  --period_num
    required    integer    body    Subscribed periods.
    - If you selected **Monthly**, the value ranges from 1 to 9.
    - If you selected **Yearly**, the value ranges from 1 to 3.
  --period_type
    required    integer    body    Subscription period type.
    - **2**: Monthly
    - **3**: Yearly
  --console_url
    optional    string    body    URL of the cloud service console. After the subscription is completed, this URL can be used to switch to the cloud service console page to view the information. (This parameter is used only for manual payment.)
  --is_auto_pay
    optional    integer    body    Whether to enable automatic payment from your Huawei Cloud account. This parameter takes effect only for yearly/monthly clusters.
    
    - **1**: Yes. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your Huawei Cloud account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still modify the discounts and coupons that were automatically selected.)
    
    - **0**: No. (The customer needs to manually pay for the bill. Discounts and coupons can be used.) The default value is **0**.
  --is_auto_renew
    optional    integer    body    Whether to automatically renew the subscription. If this parameter is not specified, the subscription is not automatically renewed.
    - **1**: Yes
    - **2**: No (default value)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS UpdateOndemandClusterToPeriod/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateOndemandClusterToPeriod/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "console_url": "string",
    "is_auto_pay": 1,
    "is_auto_renew": 0,
    "period_num": 0,
    "period_type": 0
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
hcloud CSS UpdateOndemandClusterToPeriod/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  orderId
    string    Order ID. (The order is a new purchase.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orderId": "CS2112281600EBHKR"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
