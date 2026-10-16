# CancelAutoRenewalResources

A customer can disable automatic subscription renewal when needed. After disabling this function, the customer needs to manually renew the subscription to the resources before they expire.


Customers can follow the instructions described in  [Disabling Auto-Renewal](https://support.huaweicloud.com/intl/en-us/usermanual-billing/renewals_topic_20000005.html)  to disable automatic subscription renewal for yearly/monthly resources in Billing Center.


>![](public_sys-resources/icon-note.gif) **NOTE:** 

>-   The prerequisite is that you have invoked the API described in  [Enabling Automatic Subscription Renewal for Yearly/Monthly Resources](enabling-automatic-subscription-renewal-for-yearly-monthly-resources.md)  to enable automatic subscription renewal, or have configured the expiration policy to automatic renewal when you invoke the API described in  [Renewing Subscription to Yearly/Monthly Resources](renewing-subscription-to-yearly-monthly-resources.md).

>-   Yearly/monthly resources supporting the disabling of automatic subscription renewal are same as those supporting the enabling of automatic subscription renewal.

>-   Before invoking this API, you can invoke the API described in  [Querying Customer's Yearly/Monthly Resources](querying-customer-s-yearly-monthly-resources.md)  to query the resource ID, resource expiration date, and deduction policy after the resource is expired.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `DELETE /v2/orders/subscriptions/resources/autorenew/{{resource_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    path    Resource ID.You can obtain the resource ID by invoking the API described in Querying Customer's Yearly/Monthly Resources.
```

## Examples

```bash
hcloud BSSINTL CancelAutoRenewalResources --cli-profile=profileName --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
