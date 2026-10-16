# UpdateAlterKibana

This API is used to modify the public network bandwidth of Kibana.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/publickibana/bandwidth`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose Kibana public network bandwidth you want to modify.
  --band_width.size
    required    integer    body    New bandwidth size.
  --is_auto_pay
    optional    integer    body    Whether to enable automatic payment from your Huawei Cloud account. This parameter takes effect only for yearly/monthly clusters.
    
    
    - **1**: Yes. (Discounts and coupons are automatically selected. The fee will be automatically deducted from your Huawei Cloud account.) If the automatic payment fails, an unpaid order will be generated, and you need to manually complete the payment. (During manual payment, you can still modify the discounts and coupons that were automatically selected.)
    
    
    - **0**: No. (The customer needs to manually pay for the bill. Discounts and coupons can be used.) The default value is **0**.
```

## Examples

```bash
hcloud CSS UpdateAlterKibana/v1 --cli-profile=profileName --project_id=value --cluster_id=value --band_width.size=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
