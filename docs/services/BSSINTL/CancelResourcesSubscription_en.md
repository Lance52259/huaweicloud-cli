# CancelResourcesSubscription

If a customer has subscribed to a yearly/monthly resource, the customer can use this API to unsubscribe from the resource, including the renewed part and currently used part. The customer cannot use the resources after unsubscription.


Customers can follow the instructions described in  [Unsubscription](https://support.huaweicloud.com/intl/en-us/usermanual-billing/en-us_topic_0083138805.html)  to unsubscribe from the yearly/monthly resources in Billing Center.


>![](public_sys-resources/icon-note.gif) **NOTE:** 

>-   A yearly/monthly resource can be unsubscribed from only after it has been successfully paid and provisioned.

>-   If a primary resource has resources attached, the system cancels the subscription to both the primary resource and its attached ones after this API is invoked. You can invoke  [Querying Customer's Yearly/Monthly Resources](querying-customer-s-yearly-monthly-resources.md)  to obtain the details of the attached resources.

>-   If a newly purchased EVS disk is attached to an ECS, but this disk is not the attached to any of the ECS primary resources, you must invoke  [Querying Customer's Yearly/Monthly Resources](querying-customer-s-yearly-monthly-resources.md)  to obtain the details of the ECS primary resources and its attached ones.

>-   After invoking this API, you can also invoke the API described in  [Querying the Amount of Unsubscription Orders](querying-the-amount-of-unsubscription-orders.md)  to query the orders corresponding to the unsubscription order amounts.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/orders/subscriptions/resources/unsubscribe`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_ids.[N]
    required    array<string>    body    Resource IDs. A maximum of 10 resource IDs can be entered at a time. Only the primary resource IDs can be entered. Determine whether a resource is a primary resource based on is_main_resource in the response of the API described in Querying Customer's Yearly/Monthly Resources.
  --unsubscribe_type
    required    integer    body    Unsubscription type. The value can be: 1: Unsubscribe from the resource and its renewal periods.2: Unsubscribe from only the resource renewal periods.
  --unsubscribe_reason
    optional    string    body    Unsubscription reason, which is generally specified by the customer.
  --unsubscribe_reason_type
    optional    integer    body    Unsubscription cause. The value can be: 1: The product is of poor usability.2: The product functions cannot meet the requirements.3: Customers do not know how to use the product, or the product operations are complex. 4: Customers are not satisfied with the service. 5: Others
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL CancelResourcesSubscription --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL CancelResourcesSubscription --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "resource_ids": [
      {}
    ],
    "unsubscribe_reason": "It's not easy to use.",
    "unsubscribe_reason_type": "1",
    "unsubscribe_type": "1"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL CancelResourcesSubscription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_ids.[N]
    array<string>    Unsubscription order IDs.
  fail_resource_infos.[N].error_code
    string    Status code. For details, see Returned Values.
  fail_resource_infos.[N].error_msg
    string    Error description.
  fail_resource_infos.[N].resource_id
    string    Resource ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "fail_resource_infos": [],
  "order_ids": [
    "CS19040119281JMYC"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
