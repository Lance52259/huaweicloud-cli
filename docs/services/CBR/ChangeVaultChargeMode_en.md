# ChangeVaultChargeMode

This API is used to change the billing mode of a resource. Currently, only pay-per-use resources can be changed to yearly/monthly resources.
> This API is in the open beta test (OBT) phase and may be unavailable in some regions.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/vaults/change-charge-mode`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CBR ChangeVaultChargeMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ChangeVaultChargeMode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "charging_mode": "value",
    "console_url": "value",
    "is_auto_pay": true,
    "is_auto_renew": true,
    "period_num": 1,
    "period_type": "value",
    "vault_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBR ChangeVaultChargeMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
