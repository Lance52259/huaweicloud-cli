# AutoRenewalResources

A customer can use this API to enable automatic subscription renewal for its long-term yearly/monthly resources to prevent the resources from being deleted when they are expired.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/orders/subscriptions/resources/autorenew/{{resource_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    path    Resource ID.You can obtain the resource ID by invoking the API described in Querying Customer's Yearly/Monthly Resources.
  --auto_renew_times
    optional    integer    body    Number of auto renewals. Auto renewal will end after the specified number of auto renewals is reached. If auto-renewal is enabled for the first time, and this parameter is not included in the request parameters or is set to null, there is no limit to the number of auto renewals. If auto-renewal has been enabled, this parameter is mandatory when the number of auto renewals is reset. Otherwise, this parameter is not processed or modified.
  --period_type
    optional    string    body    Auto-renewal period type. MONTH: monthly, YEAR: yearly. If this parameter is not carried or is set to null, the following rules apply: If auto-renewal is not enabled during purchase, the subscription period type is the same as that of the last order for the resource by default.
```

## Examples

```bash
hcloud BSSINTL AutoRenewalResources --cli-profile=profileName --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
