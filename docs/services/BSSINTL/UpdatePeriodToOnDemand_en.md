# UpdatePeriodToOnDemand

A customer can change the billing mode of resources from yearly/monthly to pay-per-use after the resources expire. The pay-per-use mode takes effect upon a yearly/monthly expiration.


Customers can follow the instructions described in  [From Yearly/Monthly to Pay-per-Use](https://support.huaweicloud.com/intl/en-us/usermanual-billing/renewals_topic_50000003.html)  to enable the change from yearly/monthly to pay-per-use upon expiration in Billing Center.


>![](public_sys-resources/icon-note.gif) **NOTE:** 

>-   The customer can enable the change from yearly/monthly to pay-per-use only after it has paid the yearly/monthly subscription.

>-   The billing mode of solution portfolio products cannot be changed from yearly/monthly to pay-per-use.

>-   Before invoking this API, you can invoke the API described in  [Querying Customer's Yearly/Monthly Resources](querying-customer-s-yearly-monthly-resources.md)  to query the resource ID, resource expiration date, and deduction policy after the resource is expired.

>-   With the change from yearly/monthly to pay-per-use enabled, after a yearly/monthly package expires, you will be billed for subsequently used resources on a pay-per-use basis.

>-   To cancel the change from yearly/mpnthly to pay-per-use, you must enable the change by calling the API described in  [Enabling/Canceling the Change from Yearly/Monthly to Pay-per-Use upon Expiration](enabling-canceling-the-change-from-yearly-monthly-to-pay-per-use-upon-expiration.md)  or set the expiration policy to Pay-per-Use After Expiration by calling the API described in  [Renewing Subscription to Yearly/Monthly Resources](renewing-subscription-to-yearly-monthly-resources.md).

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/orders/subscriptions/resources/to-on-demand`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --operation
    required    string    body    Used to enable or cancel the change from yearly/monthly to pay-per-use. SET_UP: EnableCANCEL: Cancel
  --resource_ids.[N]
    required    array<string>    body    Resource ID. You can obtain the resource ID by invoking the API described in Querying Customer's Yearly/Monthly Resources. A maximum of 100 IDs of only primary resources can be set. After this parameter is set, both the primary resource and its attached resources are changed to pay-per-use resources. You can refer to parameter is_main_resource in the response of the API described in Querying Customer's Yearly/Monthly Resources to check whether the resource is primary.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL UpdatePeriodToOnDemand --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL UpdatePeriodToOnDemand --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "operation": "SET_UP",
    "resource_ids": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL UpdatePeriodToOnDemand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_details.[N].error_code
    string    Error code
  error_details.[N].error_msg
    string    ERROR message
  error_details.[N].id
    string    id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_details": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
