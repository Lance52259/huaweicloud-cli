# CancelCustomerOrder

A customer can invoke this API to cancel orders in the pending payment status.


Customers can follow the instructions described in  [Cancellation](https://support.huaweicloud.com/intl/en-us/usermanual-billing/en-us_topic_0031465730.html)  to cancel yearly/monthly product orders in the pending payment status in Billing Center.


>![](public_sys-resources/icon-note.gif) **NOTE:** 

>Only the orders in the pending payment status can be canceled.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `PUT /v2/orders/customer-orders/cancel`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --order_id
    required    string    body    Order ID. The value is the same as the value of order_id in the response of the API described in Querying Orders.
```

## Examples

```bash
hcloud BSSINTL CancelCustomerOrder --cli-profile=profileName --order_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
