# CreateFirewall

This API is used to create a firewall.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v2/{{project_id}}/firewall`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charge_info.charge_mode
    required    string    body    **Definition**
    Billing mode.
    **Constraints**
    N/A
    **Range**
    - **prePaid**: yearly/monthly billing.
    - **postPaid**: pay-per-use billing.
    **Default Value**
    N/A
  --charge_info.is_auto_pay
    required    boolean    body    **Definition**
    Whether the order will be automatically paid. This parameter does not affect the payment method of automatic renewal.
    **Constraints**
    This parameter can be specified when you create a yearly/monthly billing order.
    **Range**
    - **true**: The order is automatically paid. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still change the discounts and coupons that were automatically selected.)
    - **false**: The order is manually paid. (This is the default payment method.)  (Users need to manually pay for the bill. Discounts and coupons can be used.)
    **Default Value**
    false
  --charge_info.is_auto_renew
    required    boolean    body    **Definition**
    Whether automatic renewal is enabled. The renewal period is the same as the original period, and the order will be automatically paid.
    **Constraints**
    This parameter can be specified when you create a yearly/monthly billing order.
    **Range**
    - **true**: Automatic renewal is enabled.
    - **false**: Automatic renewal is disabled.
    **Default Value**
    false
  --flavor.version
    required    string    body    **Definition**
    Firewall edition.
    **Constraints**
    If **charge_mode** is set to **prePaid**, the standard and professional editions are supported.
    If **charge_mode** is set to **postPaid**, only the professional edition is supported.
    **Range**
    - **Standard**
    - **Professional**
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Firewall name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --charge_info.period_num
    optional    integer    body    **Definition**
    Time when the order is placed.
    **Constraints**
    When **charge_mode** is set to **prePaid**, **period_num** is mandatory.
    **Range**
    - When **period_type** is set to **month**, the value ranges from 1 to 9.
    - When **period_type** is set to **year**, the value ranges from 1 to 3.
    **Default Value**
    N/A
  --charge_info.period_type
    optional    string    body    **Definition**
    Subscription period type.
    **Constraints**
    This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
    **Range**
    - **month**: monthly package
    - **year**: yearly package
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project ID. The ID is the enterprise project ID planned based on organization conditions. You can obtain the enterprise project ID by referring to [How Do I Obtain an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
  --flavor.extend_bandwidth
    optional    integer    body    **Definition**
    Added bandwidth. You can add a multiple of 5.
    **Constraints**
    This parameter is valid only in the yearly/monthly billing mode. Set this parameter if you need to increase the protected bandwidth.
    **Range**
    0-5000
    **Default Value**
    N/A
  --flavor.extend_eip_count
    optional    integer    body    **Definition**
    Number of added EIPs to be protected.
    **Constraints**
    This parameter is valid only in the yearly/monthly billing mode. Set this parameter if you need to increase the number of protected EIPs.
    **Range**
    0-2000
    **Default Value**
    0
  --flavor.extend_vpc_count
    optional    integer    body    **Definition**
    Number of added VPCs.
    **Constraints**
    This parameter is valid only in the yearly/monthly billing mode. Set this parameter if you need to increase the number of protected VPCs.
    **Range**
    0-100
    **Default Value**
    N/A
  --tags.[N].key
    optional    string    body    **Definition**
    Resource tag key.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tags.[N].value
    optional    string    body    **Definition**
    Resource tag value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW CreateFirewall --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW CreateFirewall --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charge_info": {
      "charge_mode": "string",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 0,
      "period_type": "string"
    },
    "enterprise_project_id": "string",
    "flavor": {
      "extend_bandwidth": 0,
      "extend_eip_count": 0,
      "extend_vpc_count": 0,
      "version": "Standard"
    },
    "name": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW CreateFirewall --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**
    Instance creation task ID.
    **Range**
    N/A
  order_id
    string    **Definition**
    Order No.
    **Range**
    N/A
  data.name
    string    **Definition**
    Firewall name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.enterprise_project_id
    string    **Definition**
    Enterprise project ID. The ID is the enterprise project ID planned based on organization conditions. You can obtain the enterprise project ID by referring to [How Do I Obtain an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    0
  data.tags.[N].key
    string    **Definition**
    Resource tag key.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.tags.[N].value
    string    **Definition**
    Resource tag value.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.flavor.version
    string    **Definition**
    Firewall edition.
    **Constraints**
    If **charge_mode** is set to **prePaid**, the standard and professional editions are supported.
    If **charge_mode** is set to **postPaid**, only the professional edition is supported.
    **Range**
    - **Standard**
    - **Professional**
    **Default Value**
    N/A
  data.flavor.extend_eip_count
    integer    **Definition**
    Number of added EIPs to be protected.
    **Constraints**
    This parameter is valid only in the yearly/monthly billing mode. Set this parameter if you need to increase the number of protected EIPs.
    **Range**
    0-2000
    **Default Value**
    0
  data.flavor.extend_bandwidth
    integer    **Definition**
    Added bandwidth. You can add a multiple of 5.
    **Constraints**
    This parameter is valid only in the yearly/monthly billing mode. Set this parameter if you need to increase the protected bandwidth.
    **Range**
    0-5000
    **Default Value**
    N/A
  data.flavor.extend_vpc_count
    integer    **Definition**
    Number of added VPCs.
    **Constraints**
    This parameter is valid only in the yearly/monthly billing mode. Set this parameter if you need to increase the number of protected VPCs.
    **Range**
    0-100
    **Default Value**
    N/A
  data.charge_info.charge_mode
    string    **Definition**
    Billing mode.
    **Constraints**
    N/A
    **Range**
    - **prePaid**: yearly/monthly billing.
    - **postPaid**: pay-per-use billing.
    **Default Value**
    N/A
  data.charge_info.period_type
    string    **Definition**
    Subscription period type.
    **Constraints**
    This parameter is valid and mandatory only when **charge_mode** is set to **prePaid**.
    **Range**
    - **month**: monthly package
    - **year**: yearly package
    **Default Value**
    N/A
  data.charge_info.period_num
    integer    **Definition**
    Time when the order is placed.
    **Constraints**
    When **charge_mode** is set to **prePaid**, **period_num** is mandatory.
    **Range**
    - When **period_type** is set to **month**, the value ranges from 1 to 9.
    - When **period_type** is set to **year**, the value ranges from 1 to 3.
    **Default Value**
    N/A
  data.charge_info.is_auto_renew
    boolean    **Definition**
    Whether automatic renewal is enabled. The renewal period is the same as the original period, and the order will be automatically paid.
    **Constraints**
    This parameter can be specified when you create a yearly/monthly billing order.
    **Range**
    - **true**: Automatic renewal is enabled.
    - **false**: Automatic renewal is disabled.
    **Default Value**
    false
  data.charge_info.is_auto_pay
    boolean    **Definition**
    Whether the order will be automatically paid. This parameter does not affect the payment method of automatic renewal.
    **Constraints**
    This parameter can be specified when you create a yearly/monthly billing order.
    **Range**
    - **true**: The order is automatically paid. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still change the discounts and coupons that were automatically selected.)
    - **false**: The order is manually paid. (This is the default payment method.)  (Users need to manually pay for the bill. Discounts and coupons can be used.)
    **Default Value**
    false
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "charge_info": {
      "charge_mode": "prePaid",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "month"
    },
    "enterprise_project_id": "0",
    "flavor": {
      "extend_bandwidth": 5000,
      "extend_eip_count": 2000,
      "extend_vpc_count": 100,
      "version": "Standard"
    },
    "name": "CFW-TEST",
    "tags": [
      {
        "key": "TagKey",
        "value": "TagVal"
      }
    ]
  },
  "job_id": "CS2403271050ZEM0L"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00100001",
  "error_msg": "System busy. Try again later."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
