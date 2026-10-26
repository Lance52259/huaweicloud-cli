# CreateBandwidthPackage

This API is used to create a bandwidth package.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/bandwidth-packages`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --bandwidth_package
    required    object    body    -
  --bandwidth_package.bandwidth
    required    integer    body    bandwidth capacity specified for the bandwidth package.
  --bandwidth_package.billing_mode
    required    integer    body    Billing mode of the bandwidth package on the Chinese mainland website or the International website.
    - **1**: yearly/monthly on the Chinese mainland website
    - **2**: yearly/monthly on the International website
    - **3**: pay-per-use on the Chinese mainland website
    - **4**: pay-per-use on the International website
    - **5**: 95th percentile bandwidth billing on the Chinese mainland website
    - **6**: 95th percentile bandwidth billing on the International website
  --bandwidth_package.charge_mode
    required    string    body    Bandwidth package billing option. **bandwidth**: The bandwidth is billed by capacity.
  --bandwidth_package.local_area_id
    required    string    body    Local geographic region. Cloud Connect is available in the following geographic regions:
    - **Chinese-Mainland**: Chinese mainland
    - **Asia-Pacific**: Asia Pacific
    - **Africa**: Africa
    - **Western-Latin-America**: Western Latin America
    - **Eastern-Latin-America**: Eastern Latin America
    - **Northern-Latin-America**: Northern Latin America
  --bandwidth_package.name
    required    string    body    Instance name.
  --bandwidth_package.project_id
    required    string    body    Project ID.
  --bandwidth_package.remote_area_id
    required    string    body    Remote geographic region. Cloud Connect is available in the following geographic regions:
    - **Chinese-Mainland**: Chinese mainland
    - **Asia-Pacific**: Asia Pacific
    - **Africa**: Africa
    - **Western-Latin-America**: Western Latin America
    - **Eastern-Latin-America**: Eastern Latin America
    - **Northern-Latin-America**: Northern Latin America
  --bandwidth_package.description
    optional    string    body    Resource description. Angle brackets (<>) are not allowed.
  --bandwidth_package.enterprise_project_id
    optional    string    body    ID of the enterprise project that the resource belongs to.
  --bandwidth_package.interflow_mode
    optional    string    body    Bandwidth package applicability.
    
    - **Area**: geographic regions
    - **Region**: cloud regions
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
  --bandwidth_package.resource_id
    optional    string    body    ID of the resource that the bandwidth package is bound to.
  --bandwidth_package.resource_type
    optional    string    body    Type of the resource that the bandwidth package is bound to.
    
    **cloud_connection**: The bandwidth package is bound to a cloud connection.
  --bandwidth_package.spec_code
    optional    string    body    Specification code of the bandwidth package.
    
    - **bandwidth.aftoela**: Southern Africa-Eastern Latin America on both the Chinese Mainland website and International website
    - **bandwidth.aftonla**: Southern Africa-Northern Latin America on both the Chinese Mainland website and International website
    - **bandwidth.aftowla**: Southern Africa-Western Latin America on both the Chinese Mainland website and International website
    - **bandwidth.aptoaf**: Asia Pacific-Southern Africa on the International website
    - **bandwidth.aptoap**: Asia Pacific on the International website
    - **bandwidth.aptoela**: Asia Pacific-Eastern Latin America on both the Chinese Mainland website and International website
    - **bandwidth.aptonla**: Asia Pacific-Northern Latin America on both the Chinese Mainland website and International website
    - **bandwidth.aptowla**: Asia Pacific-Western Latin America on both the Chinese Mainland website and International website
    - **bandwidth.cmtoaf**: Chinese mainland-Southern Africa on the International website
    - **bandwidth.cmtoap**: Chinese mainland-Asia Pacific on the International website
    - **bandwidth.cmtocm**: Chinese mainland on the International website
    - **bandwidth.cmtoela**: Chinese mainland-Eastern Latin America on both the Chinese Mainland website and International website
    - **bandwidth.cmtonla**: Chinese mainland-Northern Latin America on both the Chinese Mainland website and International website
    - **bandwidth.cmtowla**: Chinese mainland-Western Latin America on both the Chinese Mainland website and International website
    - **bandwidth.elatoela**: Eastern Latin America on both the Chinese Mainland website and International website
    - **bandwidth.elatonla**: Eastern Latin America–Northern Latin America on both the Chinese Mainland website and International website
    - **bandwidth.wlatoela**: Western Latin America-Eastern Latin America on both the Chinese Mainland website and International website
    - **bandwidth.wlatonla**: Western Latin America–Northern Latin America on both the Chinese Mainland website and International website
    - **bandwidth.wlatowla**: Western Latin America on both the Chinese Mainland website and International website
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CreateBandwidthPackage/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CreateBandwidthPackage/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_package": {
      "bandwidth": 1,
      "billing_mode": 1,
      "charge_mode": "value",
      "description": "value",
      "enterprise_project_id": "value",
      "interflow_mode": "value",
      "local_area_id": "value",
      "name": "value",
      "prepaid_options": {
        "is_auto_pay": true,
        "is_auto_renew": true,
        "period_num": 1,
        "period_type": "value",
        "promotion_info": "value"
      },
      "project_id": "value",
      "remote_area_id": "value",
      "resource_id": "value",
      "resource_type": "value",
      "spec_code": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC CreateBandwidthPackage/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "bandwidth_package": {
    "admin_state_up": true,
    "bandwidth": 5,
    "billing_mode": "3",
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
    "updated_at": "2023-09-20T08:37:15Z"
  },
  "request_id": "61126320a1802d5c6444f9d2d76526c2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
