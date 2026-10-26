# ShowCustomerOrderDetails

Customers can view order details on the partner sales platform.


For details about how to view order details in Billing Center, see  [Viewing Order Details](https://support.huaweicloud.com/intl/en-us/usermanual-billing/order_topic_9000001.html).


>![](public_sys-resources/icon-note.gif) **NOTE:** 

>If you want to query the resource information of a specified order, invoke the API described in  [Querying Customer's Yearly/Monthly Resources](querying-customer-s-yearly-monthly-resources.md)  and enter the order ID in the request to query the resource information.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v2/orders/customer-orders/details/{{order_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language.en_US: English.zh_CN: Chinese.If this parameter is not set, the default value Chinese is used
  --order_id
    required    string    path    Order ID.The system will return the orders if the orders are queried.
  --indirect_partner_id
    optional    string    query    Reseller ID.This parameter is mandatory only when a distributor queries order details of customers associated with its resellers. Otherwise, the order details of the distributor's own customers will be queried.
  --limit
    optional    integer    query    Number of records displayed per page. The default value is 10.
  --offset
    optional    integer    query    Offset, which starts from 0. The default value is 0. NOTE: This parameter is used for pagination. Retain its default value 0 if pagination is not required. offset indicates the offset relative to the first data record among all that meets the conditions configured. If you set offset to 1, the second and subsequent data records are returned.For example, there are 10 data records, and if you set limit to 10 and offset to 1, the second to the tenth data records are returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ShowCustomerOrderDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ShowCustomerOrderDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "order_id": "value"
  },
  "query": {
    "indirect_partner_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ShowCustomerOrderDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Order item ID array.
  order_info.order_id
    string    Order ID.
  order_info.customer_id
    string    Customer account ID.
  order_info.service_type_code
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  order_info.service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  order_info.source_type
    integer    Customer order source type. The value can be: 1. Customer 2. Agent 3: Contract 4: Distributor 5: Deleted resources 6: Supplement 7: Compensation 8: Auto-created
  order_info.status
    integer    Order status. The value can be: 1: Pending approval3: Processing4: Canceled5: Completed6: Pending payment9: To be confirmed
  order_info.order_type
    integer    Order type. The value can be: 1: New purchase2: Renewal3: Change4: Unsubscription11: Pay-per-use to yearly/monthly13: Trial14: Commercial use15: Price adjustment
  order_info.amount_after_discount
    number    Order amount after a discount (excluding the vouchers or cards).
  order_info.official_amount
    number    Order amount (list price). In the unsubscription order, the amount is equal to the value of currencyAfterDiscount.
  order_info.measure_id
    integer    Order amount unit. 1: 1 Yuan/Dollar
  order_info.create_time
    string    Creation time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  order_info.payment_time
    string    Payment time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  order_info.currency
    string    Currency code.
  order_info.contract_id
    string    Contract ID.
  order_info.amount_info.discounts.[N].discount_type
    string    Discount type. 200: Promotion product discount300: Promotion discount coupon301: Promotion coupon302: Promotion flexi-purchase coupon500: Specified discount for agent subscription501: Specified exemption for agent subscription502: Specified buy-it-now price for agent subscription600: Discount specified in the discount and rebate contract601: Discount specified in the channel frame contract602: Discount specified in the designated-purpose fund contract603: Discount specified in the directly signed offline contract604: Discount specified in the authorized telemarketing contract605: Discount specified in the commercial contract606: Discount specified in the channel commercial contract607: Partner authorized discount609: Discount for order price adjusting610: Discount amount700: Promotion discount800: Top-up account discount
  order_info.amount_info.discounts.[N].discount_amount
    number    Discounted amount.
  order_info.amount_info.flexipurchase_coupon_amount
    number    Flexi-purchase coupon amount (reserved).
  order_info.amount_info.coupon_amount
    number    Cash coupon amount.
  order_info.amount_info.stored_card_amount
    number    Stored-value card amount (reserved).
  order_info.amount_info.commission_amount
    number    Handling fee (only for unsubscription orders).
  order_info.amount_info.consumed_amount
    number    Consumptions (only for unsubscription orders).
  order_info.user_name
    string    Order creator name If the order is placed by the customer, the login name of the operator who places the order is returned.If the order is placed by the operation personnel at the background, Operation personnel is returned.If the order is automatically placed by the operation system, Operation system is returned.
  order_info.pending_payment_end_time
    string    Payment end time of an unpaid order.
  order_info.sub_order_infos.[N].order_id
    string    Order ID.
  order_info.sub_order_infos.[N].customer_id
    string    Customer account ID.
  order_info.sub_order_infos.[N].service_type_code
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  order_info.sub_order_infos.[N].service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  order_info.sub_order_infos.[N].source_type
    integer    Customer order source type. The value can be: 1. Customer 2. Agent 3: Contract 4: Distributor 5: Deleted resources 6: Supplement 7: Compensation 8: Auto-created
  order_info.sub_order_infos.[N].status
    integer    Order status. The value can be: 1: Pending approval3: Processing4: Canceled5: Completed6: Pending payment9: To be confirmed
  order_info.sub_order_infos.[N].order_type
    integer    Order type. The value can be: 1: New purchase2: Renewal3: Change4: Unsubscription11: Pay-per-use to yearly/monthly13: Trial14: Commercial use15: Price adjustment
  order_info.sub_order_infos.[N].amount_after_discount
    number    Order amount after a discount (excluding the vouchers or cards).
  order_info.sub_order_infos.[N].official_amount
    number    Order amount (list price). In the unsubscription order, the amount is equal to the value of currencyAfterDiscount.
  order_info.sub_order_infos.[N].measure_id
    integer    Order amount unit. 1: 1 Yuan/Dollar
  order_info.sub_order_infos.[N].create_time
    string    Creation time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  order_info.sub_order_infos.[N].payment_time
    string    Payment time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  order_info.sub_order_infos.[N].currency
    string    Currency code.
  order_info.sub_order_infos.[N].contract_id
    string    Contract ID.
  order_info.sub_order_infos.[N].amount_info.discounts.[N].discount_type
    string    Discount type. 200: Promotion product discount300: Promotion discount coupon301: Promotion coupon302: Promotion flexi-purchase coupon500: Specified discount for agent subscription501: Specified exemption for agent subscription502: Specified buy-it-now price for agent subscription600: Discount specified in the discount and rebate contract601: Discount specified in the channel frame contract602: Discount specified in the designated-purpose fund contract603: Discount specified in the directly signed offline contract604: Discount specified in the authorized telemarketing contract605: Discount specified in the commercial contract606: Discount specified in the channel commercial contract607: Partner authorized discount609: Discount for order price adjusting610: Discount amount700: Promotion discount800: Top-up account discount
  order_info.sub_order_infos.[N].amount_info.discounts.[N].discount_amount
    number    Discounted amount.
  order_info.sub_order_infos.[N].amount_info.flexipurchase_coupon_amount
    number    Flexi-purchase coupon amount (reserved).
  order_info.sub_order_infos.[N].amount_info.coupon_amount
    number    Cash coupon amount.
  order_info.sub_order_infos.[N].amount_info.stored_card_amount
    number    Stored-value card amount (reserved).
  order_info.sub_order_infos.[N].amount_info.commission_amount
    number    Handling fee (only for unsubscription orders).
  order_info.sub_order_infos.[N].amount_info.consumed_amount
    number    Consumptions (only for unsubscription orders).
  order_info.sub_order_infos.[N].user_name
    string    Order creator name If the order is placed by the customer, the login name of the operator who places the order is returned.If the order is placed by the operation personnel at the background, Operation personnel is returned.If the order is automatically placed by the operation system, Operation system is returned.
  order_info.sub_order_infos.[N].pending_payment_end_time
    string    Payment end time of an unpaid order.
  order_line_items.[N].order_line_item_id
    string    Order ID.
  order_line_items.[N].service_type_code
    string    Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  order_line_items.[N].service_type_name
    string    Cloud service type. For example, the cloud service type of ECS is Elastic Cloud Server.
  order_line_items.[N].product_id
    string    Product ID.
  order_line_items.[N].product_spec_desc
    string    Product specification description.
  order_line_items.[N].period_type
    integer    Period type. The options are as follows: 0: Day1: Week2: Month3: Year4: Hour5: One-off6: Pay-per-use (reserved)7: By usage report (reserved)
  order_line_items.[N].period_num
    integer    Number of periods.  NOTE: The value of this parameter is null for an unsubscription order.
  order_line_items.[N].effective_time
    string    Effective time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  order_line_items.[N].expire_time
    string    Expiration time. UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, such as 2019-05-06T08:05:01Z The range of HH is 0-23, and the range of mm and ss is 0-59.
  order_line_items.[N].subscription_num
    integer    Number of subscriptions.
  order_line_items.[N].amount_after_discount
    number    Order amount after a discount (excluding the vouchers or cards).
  order_line_items.[N].official_amount
    number    Order amount (list price). In the unsubscription order, the amount is equal to the value of currencyAfterDiscount.
  order_line_items.[N].amount_info.discounts.[N].discount_type
    string    Discount type. 200: Promotion product discount300: Promotion discount coupon301: Promotion coupon302: Promotion flexi-purchase coupon500: Specified discount for agent subscription501: Specified exemption for agent subscription502: Specified buy-it-now price for agent subscription600: Discount specified in the discount and rebate contract601: Discount specified in the channel frame contract602: Discount specified in the designated-purpose fund contract603: Discount specified in the directly signed offline contract604: Discount specified in the authorized telemarketing contract605: Discount specified in the commercial contract606: Discount specified in the channel commercial contract607: Partner authorized discount609: Discount for order price adjusting610: Discount amount700: Promotion discount800: Top-up account discount
  order_line_items.[N].amount_info.discounts.[N].discount_amount
    number    Discounted amount.
  order_line_items.[N].amount_info.flexipurchase_coupon_amount
    number    Flexi-purchase coupon amount (reserved).
  order_line_items.[N].amount_info.coupon_amount
    number    Cash coupon amount.
  order_line_items.[N].amount_info.stored_card_amount
    number    Stored-value card amount (reserved).
  order_line_items.[N].amount_info.commission_amount
    number    Handling fee (only for unsubscription orders).
  order_line_items.[N].amount_info.consumed_amount
    number    Consumptions (only for unsubscription orders).
  order_line_items.[N].currency
    string    Currency code.
  order_line_items.[N].category_code
    string    Product catalog code.
  order_line_items.[N].product_owner_service
    string    Type code of a cloud service. Cloud service type code. For example, the cloud service type code of OBS is hws.service.type.obs. To obtain a specific service type, call the API in Querying Cloud Service Types.
  order_line_items.[N].commercial_resource
    string    Type code of a commercial resource. Resource type code. For example, the VM resource type code of ECS is hws.resource.type.vm. To obtain a specific resource type, call the API in Querying Resource Types.
  order_line_items.[N].base_product_info.product_id
    string    Product ID.
  order_line_items.[N].base_product_info.product_spec_desc
    string    Product specification description.
  order_line_items.[N].base_product_info.category_code
    string    Product catalog code.
  order_line_items.[N].base_product_info.product_owner_service
    string    Type code of a cloud service. Cloud service type code.
  order_line_items.[N].base_product_info.commercial_resource
    string    Type code of a commercial resource. Resource type code.
  order_line_items.[N].order_id
    string    Order ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_info": {
    "amount_after_discount": -277.92,
    "amount_info": {
      "commission_amount": 30.88,
      "consumed_amount": 0,
      "coupon_amount": null,
      "discounts": [],
      "flexipurchase_coupon_amount": null,
      "stored_card_amount": null
    },
    "contract_id": null,
    "create_time": "2018-12-21T19:21:03Z",
    "currency": "USD",
    "customer_id": "982f05775ec94da390c3f174b058fb46",
    "measure_id": 1,
    "official_amount": -277.92,
    "order_id": "CS18122203217MRPB",
    "order_type": 4,
    "payment_time": null,
    "pending_payment_end_time": "2020-05-06T08:05:01Z",
    "service_type_code": "hws.service.type.obs",
    "source_type": 1,
    "status": 5,
    "sub_order_infos": [],
    "user_name": "h******55"
  },
  "order_line_items": [
    {
      "amount_after_discount": -33.12,
      "amount_info": {
        "commission_amount": 3.68,
        "consumed_amount": 0,
        "coupon_amount": null,
        "discounts": [],
        "flexipurchase_coupon_amount": null,
        "stored_card_amount": null
      },
      "base_product_info": null,
      "category_code": "hws.resource.storage1.evs",
      "commercial_resource": null,
      "currency": "USD",
      "effective_time": "2018-12-21T19:21:03Z",
      "expire_time": "2019-12-22T15:59:59Z",
      "official_amount": -33.12,
      "order_id": "CS18122203217MRPB",
      "order_line_item_id": "CS18122203217MRPB-000001",
      "period_num": null,
      "period_type": 3,
      "product_id": "00301-01026-0--1",
      "product_owner_service": null,
      "product_spec_desc": "High I/O|40.0GB",
      "service_type_code": "hws.service.type.ebs",
      "subscription_num": 1
    },
    {
      "amount_after_discount": -244.8,
      "amount_info": {
        "commission_amount": 27.2,
        "consumed_amount": 0,
        "coupon_amount": null,
        "discounts": [],
        "flexipurchase_coupon_amount": null,
        "stored_card_amount": null
      },
      "base_product_info": {
        "category_code": "hws.resource.computing.ecs",
        "commercial_resource": null,
        "product_id": "00301-01026-0--1",
        "product_owner_service": null,
        "product_spec_desc": "General Computing|s2.medium.4|1vCPUs|2GB|linux"
      },
      "category_code": "hws.resource.computing.ecs",
      "commercial_resource": null,
      "currency": "USD",
      "effective_time": "2018-12-21T19:21:03Z",
      "expire_time": "2019-12-22T15:59:59Z",
      "official_amount": -244.8,
      "order_id": "CS18122203217MRPB",
      "order_line_item_id": "CS18122203217MRPB-000002",
      "period_num": null,
      "period_type": 3,
      "product_id": "00301-02019-0--1",
      "product_owner_service": null,
      "product_spec_desc": "General Computing|s2.medium.4|1vCPUs|4GB|linux",
      "service_type_code": "hws.service.type.ec2",
      "subscription_num": 1
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
