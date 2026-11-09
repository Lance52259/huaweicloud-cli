# ChangeVaultChargeMode

This API is used to change the billing mode of a resource. Currently, only pay-per-use resources can be changed to yearly/monthly resources.
> This API is in the open beta test (OBT) phase and may be unavailable in some regions.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/vaults/change-charge-mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charging_mode
    required    string    body    Payment mode. Currently, only **pre_paid** is available.
  --is_auto_pay
    required    boolean    body    Whether to use automatic payment. Automatic payment is not used by default.
  --is_auto_renew
    required    boolean    body    Whether to automatically renew the subscription after expiration. It is not renewed by default.
  --period_num
    required    integer    body    Number of created types by year or month.
  --period_type
    required    string    body    Creation type, which can be by year (**year**) or by month (**month**).
  --vault_ids.[N]
    required    array<string>    body    Resource list.
  --console_url
    optional    string    body    Redirection URL.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR ChangeVaultChargeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ChangeVaultChargeMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charging_mode": "string",
    "console_url": "string",
    "is_auto_pay": true,
    "is_auto_renew": true,
    "period_num": 0,
    "period_type": "string",
    "vault_ids": [
      {}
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
hcloud CBR ChangeVaultChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  orderId
    string    Order ID
  retCode
    number    Change status code
  retMsg
    string    Change information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orderId": "CS2305291628MSG5A",
  "retCode": 0,
  "retMsg": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
