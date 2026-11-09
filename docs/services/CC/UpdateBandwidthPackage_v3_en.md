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
      "bandwidth": 10,
      "billing_mode": "5",
      "description": "description",
      "name": "name",
      "prepaid_options": {
        "is_auto_pay": true,
        "is_auto_renew": true,
        "period_num": 0,
        "period_type": "month",
        "promotion_info": "string"
      }
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa",
    "id": "ec3d671a-8427-4472-b57a-865079af7159"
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

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  bandwidth_package.id
    string    Instance ID.
  bandwidth_package.name
    string    Instance name.
  bandwidth_package.description
    string    Resource description. Angle brackets (<>) are not allowed.
  bandwidth_package.domain_id
    string    ID of the account that the instance belongs to.
  bandwidth_package.enterprise_project_id
    string    ID of the enterprise project that the resource belongs to.
  bandwidth_package.project_id
    string    Project ID.
  bandwidth_package.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  bandwidth_package.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
  bandwidth_package.resource_id
    string    ID of the resource that the bandwidth package is bound to.
  bandwidth_package.resource_type
    string    Type of the resource that the bandwidth package is bound to.
    
    **cloud_connection**: The bandwidth package is bound to a cloud connection.
  bandwidth_package.local_area_id
    string    Local geographic region. Cloud Connect is available in the following geographic regions:
    - **Chinese-Mainland**: Chinese mainland
    - **Asia-Pacific**: Asia Pacific
    - **Africa**: Africa
    - **Western-Latin-America**: Western Latin America
    - **Eastern-Latin-America**: Eastern Latin America
    - **Northern-Latin-America**: Northern Latin America
  bandwidth_package.remote_area_id
    string    Remote geographic region. Cloud Connect is available in the following geographic regions:
    - **Chinese-Mainland**: Chinese mainland
    - **Asia-Pacific**: Asia Pacific
    - **Africa**: Africa
    - **Western-Latin-America**: Western Latin America
    - **Eastern-Latin-America**: Eastern Latin America
    - **Northern-Latin-America**: Northern Latin America
  bandwidth_package.spec_code
    string    Specification code of the bandwidth package.
  bandwidth_package.billing_mode
    integer    Billing mode of the bandwidth package on the Chinese mainland website or the International website.
    - **1**: yearly/monthly on the Chinese mainland website
    - **2**: yearly/monthly on the International website
    - **3**: pay-per-use on the Chinese mainland website
    - **4**: pay-per-use on the International website
    - **5**: 95th percentile bandwidth billing on the Chinese mainland website
    - **6**: 95th percentile bandwidth billing on the International website
    - **7**: daily 95th percentile bandwidth billing on the Chinese mainland website
    - **8**: daily 95th percentile bandwidth billing on the International website
  bandwidth_package.tags.[N].key
    string    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  bandwidth_package.tags.[N].value
    string    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  bandwidth_package.status
    string    Status of the bandwidth package.
    
    **ACTIVE**: The bandwidth package is available.
  bandwidth_package.admin_state_up
    boolean    Administrative status of the bandwidth package.
  bandwidth_package.order_id
    string    Order ID of the bandwidth package.
  bandwidth_package.product_id
    string    Product ID of the bandwidth package.
  bandwidth_package.charge_mode
    string    Bandwidth billing option. The bandwidth is billed by capacity.
  bandwidth_package.bandwidth
    integer    Capacity specified for the bandwidth package.
  bandwidth_package.interflow_mode
    string    Bandwidth package applicability.
    
    - **Area**: geographic regions
    - **Region**: cloud regions
```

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
