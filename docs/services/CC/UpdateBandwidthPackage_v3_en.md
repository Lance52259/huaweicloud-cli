# UpdateBandwidthPackage

This API is used to update a bandwidth package.

- Service: CC (CC)
- API Version: v3
- Request: `PUT /v3/{{domain_id}}/ccaas/bandwidth-packages/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --id
    required    string    path    Instance ID.
  --bandwidth_package
    required    object    body    -
  --bandwidth_package.bandwidth
    optional    integer    body    Bandwidth in the bandwidth package.
  --bandwidth_package.billing_mode
    optional    integer    body    Billing mode of the bandwidth package on the Chinese mainland website or the international website.
    - **1**: yearly/monthly on the Chinese mainland website
    - **2**: yearly/monthly on the international website
    - **5**: 95th percentile bandwidth billing on the Chinese mainland website
    - **6**: 95th percentile bandwidth billing on the international website
  --bandwidth_package.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --bandwidth_package.name
    optional    string    body    Instance name.
  --bandwidth_package.prepaid_options.is_auto_pay
    optional    boolean    body    Whether the payment will be automatically deducted from your account balance when an order is submitted.
    - **true**: The order will be automatically paid.
    - **false**: The order will not be automatically paid.
    If you use automatic payment, the order is paid with your account balance. If you want to use cash coupons, do not use automatic payment and select the cash coupons for the payment in the Billing Center.
  --bandwidth_package.prepaid_options.is_auto_renew
    optional    boolean    body    Whether to enable auto renewal.
    - **true**: Auto renewal is enabled.
    - **false**: Auto renewal is disabled.
  --bandwidth_package.prepaid_options.period_num
    optional    integer    body    Number of subscription periods. The value varies depending on the operations policy.
    The value ranges from 1 to 9, if **period_type** is set to **month**.
    The value ranges from 1 to 3, if **period_type** is set to **year**.
  --bandwidth_package.prepaid_options.period_type
    optional    string    body    Unit of a subscription period. Both monthly and yearly subscription periods are supported.
    - **month**: The unit of the subscription period is month.
    - **year**: The unit of the subscription period is year.
  --bandwidth_package.prepaid_options.promotion_info
    optional    string    body    Promotion information.
    This parameter is transparently transmitted by the cloud service to the subscription API on the console. This parameter is invisible in the API reference.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC UpdateBandwidthPackage/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC UpdateBandwidthPackage/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_package": {
      "bandwidth": 1,
      "billing_mode": 1,
      "description": "value",
      "name": "value",
      "prepaid_options": {
        "is_auto_pay": true,
        "is_auto_renew": true,
        "period_num": 1,
        "period_type": "value",
        "promotion_info": "value"
      }
    }
  },
  "path": {
    "domain_id": "value",
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC UpdateBandwidthPackage/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth_package": {
    "admin_state_up": true,
    "bandwidth": 10,
    "billing_mode": "5",
    "charge_mode": "bandwidth",
    "created_at": "2023-09-20T08:37:15Z",
    "description": "",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "XXXXX",
    "interflow_mode": "Area",
    "local_area_id": "Chinese-Mainland",
    "name": "test_bwp_name",
    "order_id": "",
    "product_id": "",
    "project_id": "XXX",
    "remote_area_id": "Chinese-Mainland",
    "resource_id": "",
    "resource_type": "",
    "spec_code": "bandwidth.cmtocm",
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2023-09-20T09:20:15Z"
  },
  "request_id": "d58cc011274d4702642f71318e3e488c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
