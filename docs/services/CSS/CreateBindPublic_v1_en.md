# CreateBindPublic

This API is used to enable public network access.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/public/open`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose public network access you want to enable.
  --eip.band_width.size
    required    integer    body    Bandwidth range. Unit: Mbit/s
  --is_auto_pay
    optional    integer    body    Whether to enable automatic payment from your Huawei Cloud account. This parameter takes effect only for yearly/monthly clusters.
    - **1**: Yes. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your Huawei Cloud account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still modify the discounts and coupons that were automatically selected.)
    - **0**: No. (The customer needs to manually pay for the bill. Discounts and coupons can be used.) The default value is **0**.
  --white_list
    optional    string    body    Specifies the public network access control trustlist.
```

## Examples

1. Run `hcloud CSS CreateBindPublic/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS CreateBindPublic/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "eip": {
      "band_width": {
        "size": 1
      }
    },
    "is_auto_pay": 1,
    "white_list": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS CreateBindPublic/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  action
    string    Operations. The fixed value is **bindZone**, indicating that the binding is successful.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": "bindZone"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
