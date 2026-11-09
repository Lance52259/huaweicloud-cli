# ChangeBandwidthToPeriod

Tenant On-demand subcontracting interface

- Service: EIP (EIP)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/bandwidths/change-to-period`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_ids.[N]
    required    array<string>    body    List of bandwidths to be subcontracted on demand
  --extendParam.charge_mode
    optional    string    body    Billing mode
     The value can be:
     prePaid - Yearly/monthly
     postPaid- Pay-per-use
     If this parameter is set to postPaid, other extendParam fields will be ignored.
  --extendParam.is_auto_pay
    optional    boolean    body    Whether an order is automatically paid from the customer's account without manual operations.
     The value can be:
     true: An order is automatically paid from from the account balance.
     false: An order is only submitted and must be manually paid by the user.
     If you use the automatic payment mode, only your account balance can be used. If you want to use a voucher, do not use the automatic payment mode, and select the voucher for the payment in the Billing Center.
  --extendParam.is_auto_renew
    optional    boolean    body    Whether to enable automatic renewal
     The value can be:
     false: Auto renewal is not enabled.
     true: Auto renewal is enabled.
     After the subscription expires, the system automatically renews the subscription for one month by default (the automatic renewal period may change). For details, contact customer service.
  --extendParam.period_num
    optional    integer    body    Subscription duration.
     Value range: (subject to change according to the operations policy)
     If period_type is set to month, the parameter value ranges from 1 to 9.
     If period_type is set to year, the parameter value ranges from 1 to 3.
     Constraints: The constraints for period_num are the same as those for period_type.
  --extendParam.period_type
    optional    string    body    Subscription unit
     The value can be:
     month- The unit is month.
     year- The unit is year.
     Constraints: If you specify the shared bandwidth ID when you assign an EIP that is billed on a yearly/monthly basis, this parameter is optional. This parameter is mandatory when you assign a yearly/monthly EIP that does not use a shared bandwidth.
     If you choose to use a shared bandwidth when you assign an EIP, the expiration time of the bandwidth is the same as that of the EIP.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ChangeBandwidthToPeriod/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ChangeBandwidthToPeriod/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_ids": [
      {}
    ],
    "extendParam": {
      "charge_mode": "prePaid",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 0,
      "period_type": "month"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ChangeBandwidthToPeriod/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  bandwidth_ids.[N]
    array<string>    Subcontracting Bandwidth List
  order_id
    string    Order ID
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth_ids": [
    "fe2a11c7-c880-49f7-b1e0-e151df2cc836"
  ],
  "order_id": "CS2212141741L0QZG",
  "request_id": "8bcadb5d-1bf4-42e8-909f-1606ecf781ce"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
