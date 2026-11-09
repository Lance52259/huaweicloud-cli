# RenewalResources

When subscription to yearly/monthly resources of a customer is about to expire, the customer can renew the subscription to the resources.


Customers can follow the instructions described in  [Manually Renewing a Resource](https://support.huaweicloud.com/intl/en-us/usermanual-billing/renewals_topic_10000003.html)  to renew the subscription to the yearly/monthly resources in Billing Center.


>![](public_sys-resources/icon-note.gif) **NOTE:** 

>-   If a primary resource has resources attached, the system renews the subscription to both the primary resource and its attached ones after this API is invoked. You can invoke  [Querying Customer's Yearly/Monthly Resources](querying-customer-s-yearly-monthly-resources.md)  to obtain the details of the attached resources.

>-   If a newly purchased EVS disk is attached to an ECS, but this disk is not the attached to any of the ECS primary resources, you must invoke  [Querying Customer's Yearly/Monthly Resources](querying-customer-s-yearly-monthly-resources.md)  to obtain the details of the ECS primary resources and its attached ones.

>-   This API supports automatic payment. For details about how to use discounts or coupons during payment, see  [Support for Discounts or Coupons](support-for-discounts-or-coupons.md).

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `POST /v2/orders/subscriptions/resources/renew`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --period_num
    required    integer    body    Number of periods. Month: 1 to 11Year: 1 to 3
  --period_type
    required    integer    body    Period type. The value can be: 2: month3: year
  --resource_ids.[N]
    required    array<string>    body    Resource IDs. Only the primary resource ID is supported. A maximum of 10 resource IDs can be configured. To determine the primary resources, query is_main_resource in the response of the API described in Querying Customer's Yearly/Monthly Resources.
  --is_auto_pay
    optional    integer    body    Whether enable automatic payment. 0: No1: Yes If this parameter is left empty, default value 0 is used (automatic payment disabled).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL RenewalResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL RenewalResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_auto_pay": "1",
    "period_num": "1",
    "period_type": "2",
    "resource_ids": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL RenewalResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_ids.[N]
    array<string>    List of order IDs generated when resource subscription is renewed.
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
