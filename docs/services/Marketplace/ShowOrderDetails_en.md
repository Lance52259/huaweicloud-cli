# ShowOrderDetails

Querying Details About an Order

- Service: Marketplace (Marketplace)
- API Version: v1
- Request: `POST /api/mkp-openapi-public/global/v1/order-detail/query`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --order_id
    required    string    body    Order ID.
```

## Examples

```bash
hcloud Marketplace ShowOrderDetails --cli-profile=profileName --order_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Return code
  error_msg
    string    Return message
  data.order_id
    string    Order ID.
  data.base_order_id
    string    Parent order ID.
  data.order_type
    integer    Order type.
  data.status
    integer    Order status.
  data.currency_after_discount
    number    Order amount after a discount.
  data.measure_id
    integer    Order amount unit.
  data.create_time
    string    Order creation time.
  data.update_time
    string    Update time.
  data.payment_time
    string    Payment time.
  data.service_types
    string    Cloud service type.
  data.order_actual_amount
    number    Actual amount paid. The value is a floating point number accurate to two decimal places.
  data.order_payable_amount
    number    Amount due. The value is a floating point number accurate to two decimal places.
  data.order_amount
    number    Order amount. The value is a floating point number accurate to two decimal places.
  data.customer_id
    string    Customer ID.
  data.customer_name
    string    Customer account name.
  data.channel_code
    string    Order placement channel code.
  data.order_line_items.[N].order_line_item_id
    string    Order line ID.
  data.order_line_items.[N].order_id
    string    Order ID.
  data.order_line_items.[N].product_name
    string    Product name.
  data.order_line_items.[N].offering_id
    string    Offering id
  data.order_line_items.[N].period_type
    string    Billing cycle type.
  data.order_line_items.[N].period_num
    string    Number of billing cycles.
  data.order_line_items.[N].currency_after_discount
    string    Order amount after a discount.
  data.order_line_items.[N].charging_mode
    string    Billing mode.
  data.order_line_items.[N].resource_size
    number    Resource specification size, for example, a liner attribute (user quantity) of the product purchased.
  data.order_line_items.[N].resource_measure_id
    integer    Resource specification measurement ID. Value range 14(set/use), 15(Mbit/s, used for bandwidth purchase), 17(GB, used for cloud disk purchase), and 58(channel).
  data.order_line_items.[N].subscription_num
    integer    Number of subscribed product instances.
  data.order_line_items.[N].status
    integer    1 (successful), 2(failed), 3(processing), 4(cancelled), 6(to be paid), 7(to be reviewed), 8(canceled), or 9(to be canceled).
  data.aggregate_resource_infos.[N].main_resource_info.resource_id
    string    Primary resource ID.
  data.aggregate_resource_infos.[N].main_resource_info.resource_name
    string    Primary resource name.
  data.aggregate_resource_infos.[N].main_resource_info.region_code
    string    Region.
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].log_id
    string    Log ID.
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].resource_id
    string    Resource ID.
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].order_id
    string    Order ID.
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].order_line_item_id
    string    Order line ID.
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].action_name
    string    Action name.
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].status_name
    string    Status name.
  data.aggregate_resource_infos.[N].resource_transaction_log.[N].create_time
    string    Creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
