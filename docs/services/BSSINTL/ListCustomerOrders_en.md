# ListCustomerOrders

After a customer purchases yearly/monthly resources, it can query the orders in different statuses, such as in the pending approval, processing, canceled, completed, and pending payment statuses. 


A partner can log in to Partner Center and follow the instructions described in  [Viewing a Customer's Orders](https://support.huaweicloud.com/intl/en-us/usermanual-bpconsole/en-us_topic_0076200001.html)  to view orders of a customer.


>![](public_sys-resources/icon-note.gif) **NOTE:** 

>If you want to query the resource information of a specified order, invoke this API to obtain the order ID and then invoke the API described in  [Querying Customer's Yearly/Monthly Resources](querying-customer-s-yearly-monthly-resources.md). Enter the order ID in the request to query the resource information.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/orders/customer-orders`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --create_time_begin
    optional    string    query    Start time of order creation.UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01ZThe range of HH is 0-23, and the range of mm and ss is 0-59.
  --create_time_end
    optional    string    query    End time of order creation.UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01ZThe range of HH is 0-23, and the range of mm and ss is 0-59.
  --customer_id
    optional    string    query    Customer account ID. To obtain the customer ID, call the API in Querying Customers.
  --indirect_partner_id
    optional    string    query    Reseller ID.
  --limit
    optional    integer    query    Number of orders queried each time. The default value is 10.
  --method
    optional    string    query    Query method.oneself: Query your own orders.sub_customer: Query customer orders that are paid for by you.
  --offset
    optional    integer    query    Offset, which starts from 0. The default value is 0. NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned.For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
  --order_by
    optional    string    query    Sorting order of the orders.You can sort the orders by creation time.If you set the value to createTime, the system sorts orders by creation time in ascending order. If you set the value to -createTime, the system sorts orders by creation time in descending order.
  --order_id
    optional    string    query    Order ID. NOTE: When special characters are used for query, perform the URL code conversion. For example, % should be converted to %25.
  --order_type
    optional    string    query    Order type. The value can be:1: New purchase2: Renewal3: Change4: Unsubscription11: Pay-per-use to yearly/monthly13: Trial14: Commercial use15: Price adjustment
  --payment_time_begin
    optional    string    query    Start time of order payment.UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01ZThe range of HH is 0-23, and the range of mm and ss is 0-59.
  --payment_time_end
    optional    string    query    End time of order payment. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01ZThe range of HH is 0-23, and the range of mm and ss is 0-59.
  --service_type_code
    optional    string    query    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  --status
    optional    integer    query    Order status. The value can be:1: Pending approval3: Processing4: Canceled5: Completed6: Pending payment9: To be confirmed
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListCustomerOrders --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListCustomerOrders --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "create_time_begin": "value",
    "create_time_end": "value",
    "customer_id": "value",
    "indirect_partner_id": "value",
    "limit": 1,
    "method": "value",
    "offset": 1,
    "order_by": "value",
    "order_id": "value",
    "order_type": "value",
    "payment_time_begin": "value",
    "payment_time_end": "value",
    "service_type_code": "value",
    "status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListCustomerOrders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    An integer greater than or equal to 0. Number of records that match the query conditions.
  order_infos.[N].order_id
    string    Order ID
  order_infos.[N].customer_id
    string    Customer account ID.
  order_infos.[N].service_type_code
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  order_infos.[N].service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  order_infos.[N].source_type
    integer    Customer order source type. The value can be: 1. Customer 2. Agent 3: Contract 4: Distributor 5: Deleted resources 6: Supplement 7: Compensation 8: Auto-created
  order_infos.[N].status
    integer    Order status. The value can be: 1: Pending approval3: Processing4: Canceled5: Completed6: Pending payment9: To be confirmed
  order_infos.[N].order_type
    integer    Order type. The value can be: 1: New purchase2: Renewal3: Change4: Unsubscription11: Pay-per-use to yearly/monthly13: Trial14: Commercial use15: Price adjustment
  order_infos.[N].amount_after_discount
    number    Order amount after a discount (excluding the vouchers or cards).
  order_infos.[N].official_amount
    number    Order amount (list price). In the unsubscription order, this amount equals the value of amount_after_discount.
  order_infos.[N].measure_id
    integer    Order amount unit. 1: 1 Yuan/Dollar
  order_infos.[N].create_time
    string    Creation time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  order_infos.[N].payment_time
    string    Payment time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  order_infos.[N].currency
    string    Currency code.
  order_infos.[N].contract_id
    string    Contract ID.
  order_infos.[N].amount_info.discounts.[N].discount_type
    string    Discount type. 200: Promotion product discount300: Promotion discount coupon301: Promotion coupon302: Promotion flexi-purchase coupon500: Specified discount for agent subscription501: Specified exemption for agent subscription502: Specified buy-it-now price for agent subscription600: Discount specified in the discount and rebate contract601: Discount specified in the channel frame contract602: Discount specified in the designated-purpose fund contract603: Discount specified in the directly signed offline contract604: Discount specified in the authorized telemarketing contract605: Discount specified in the commercial contract606: Discount specified in the channel commercial contract607: Partner authorized discount609: Discount for order price adjusting610: Discount amount700: Promotion discount800: Top-up account discount
  order_infos.[N].amount_info.discounts.[N].discount_amount
    number    Discounted amount.
  order_infos.[N].amount_info.flexipurchase_coupon_amount
    number    Flexi-purchase coupon amount (reserved).
  order_infos.[N].amount_info.coupon_amount
    number    Cash coupon amount.
  order_infos.[N].amount_info.stored_card_amount
    number    Stored-value card amount (reserved).
  order_infos.[N].amount_info.commission_amount
    number    Handling fee (only for unsubscription orders).
  order_infos.[N].amount_info.consumed_amount
    number    Consumptions (only for unsubscription orders).
  order_infos.[N].enterprise_projects.[N].id
    string    Enterprise project ID.
  order_infos.[N].enterprise_projects.[N].name
    string    Enterprise project name.
  order_infos.[N].sub_order_infos.[N].order_id
    string    Order ID
  order_infos.[N].sub_order_infos.[N].customer_id
    string    Customer account ID.
  order_infos.[N].sub_order_infos.[N].service_type_code
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  order_infos.[N].sub_order_infos.[N].service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  order_infos.[N].sub_order_infos.[N].source_type
    integer    Customer order source type. The value can be: 1. Customer 2. Agent 3: Contract 4: Distributor 5: Deleted resources 6: Supplement 7: Compensation 8: Auto-created
  order_infos.[N].sub_order_infos.[N].status
    integer    Order status. The value can be: 1: Pending approval3: Processing4: Canceled5: Completed6: Pending payment9: To be confirmed
  order_infos.[N].sub_order_infos.[N].order_type
    integer    Order type. The value can be: 1: New purchase2: Renewal3: Change4: Unsubscription11: Pay-per-use to yearly/monthly13: Trial14: Commercial use15: Price adjustment
  order_infos.[N].sub_order_infos.[N].amount_after_discount
    number    Order amount after a discount (excluding the vouchers or cards).
  order_infos.[N].sub_order_infos.[N].official_amount
    number    Order amount (list price). In the unsubscription order, this amount equals the value of amount_after_discount.
  order_infos.[N].sub_order_infos.[N].measure_id
    integer    Order amount unit. 1: 1 Yuan/Dollar
  order_infos.[N].sub_order_infos.[N].create_time
    string    Creation time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  order_infos.[N].sub_order_infos.[N].payment_time
    string    Payment time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  order_infos.[N].sub_order_infos.[N].currency
    string    Currency code.
  order_infos.[N].sub_order_infos.[N].contract_id
    string    Contract ID.
  order_infos.[N].sub_order_infos.[N].amount_info.discounts.[N].discount_type
    string    Discount type. 200: Promotion product discount300: Promotion discount coupon301: Promotion coupon302: Promotion flexi-purchase coupon500: Specified discount for agent subscription501: Specified exemption for agent subscription502: Specified buy-it-now price for agent subscription600: Discount specified in the discount and rebate contract601: Discount specified in the channel frame contract602: Discount specified in the designated-purpose fund contract603: Discount specified in the directly signed offline contract604: Discount specified in the authorized telemarketing contract605: Discount specified in the commercial contract606: Discount specified in the channel commercial contract607: Partner authorized discount609: Discount for order price adjusting610: Discount amount700: Promotion discount800: Top-up account discount
  order_infos.[N].sub_order_infos.[N].amount_info.discounts.[N].discount_amount
    number    Discounted amount.
  order_infos.[N].sub_order_infos.[N].amount_info.flexipurchase_coupon_amount
    number    Flexi-purchase coupon amount (reserved).
  order_infos.[N].sub_order_infos.[N].amount_info.coupon_amount
    number    Cash coupon amount.
  order_infos.[N].sub_order_infos.[N].amount_info.stored_card_amount
    number    Stored-value card amount (reserved).
  order_infos.[N].sub_order_infos.[N].amount_info.commission_amount
    number    Handling fee (only for unsubscription orders).
  order_infos.[N].sub_order_infos.[N].amount_info.consumed_amount
    number    Consumptions (only for unsubscription orders).
  order_infos.[N].sub_order_infos.[N].enterprise_projects.[N].id
    string    Enterprise project ID.
  order_infos.[N].sub_order_infos.[N].enterprise_projects.[N].name
    string    Enterprise project name.
  order_infos.[N].agent_pay_info.paying_agent_id
    string    Customer account ID of the agent payer.
  order_infos.[N].agent_pay_info.is_agent_pay
    boolean    Whether agent payment is used. true: Yes If the value is not true, the order is not an agent payment order.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_infos": [
    {
      "agent_pay_info": {
        "is_agent_pay": true,
        "paying_agent_id": "17a80a*********c9618"
      },
      "amount_after_discount": 0,
      "amount_info": {
        "commission_amount": null,
        "consumed_amount": null,
        "coupon_amount": 0,
        "discounts": [
          {
            "discount_amount": 15,
            "discount_type": "700"
          },
          {
            "discount_amount": 85,
            "discount_type": "302"
          }
        ],
        "flexipurchase_coupon_amount": 85,
        "stored_card_amount": 0
      },
      "contract_id": null,
      "create_time": "2020-05-06T09:08:03Z",
      "currency": "USD",
      "customer_id": "17a80a9f9d3949ddb60ee73a5b3c9618",
      "enterprise_projects": [
        {
          "id": "0",
          "name": "default"
        }
      ],
      "measure_id": 1,
      "official_amount": 100,
      "order_id": "CS1905251035OA1AF",
      "order_type": 1,
      "payment_time": "2020-05-06T09:08:03Z",
      "service_type_code": "hws.service.type.rds",
      "source_type": 1,
      "status": 5,
      "sub_order_infos": []
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
