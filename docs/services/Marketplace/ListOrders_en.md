# ListOrders

Listing Orders

- Service: Marketplace (Marketplace)
- API Version: v1
- Request: `POST /api/mkp-openapi-public/global/v1/query-orders`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --start_time
    required    string    body    Start time.
  --end_time
    optional    string    body    End time.
  --limit
    optional    integer    body    Number of records on each page. Maximum value 100.
  --offset
    optional    integer    body    Offset. The value starts from 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Marketplace ListOrders --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Marketplace ListOrders --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "string",
    "limit": 0,
    "offset": 0,
    "start_time": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Marketplace ListOrders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Return code
  error_msg
    string    Return message
  data.total_count
    integer    Total number of orders.
  data.orders.[N].order_id
    string    Order ID.
  data.orders.[N].base_order_id
    string    Parent order ID.
  data.orders.[N].order_type
    integer    Order type.
  data.orders.[N].status
    integer    Order status.
  data.orders.[N].currency_after_discount
    number    Order amount after a discount.
  data.orders.[N].measure_id
    integer    Order amount unit.
  data.orders.[N].create_time
    string    Order creation time.
  data.orders.[N].update_time
    string    Update time.
  data.orders.[N].payment_time
    string    Payment time.
  data.orders.[N].service_types
    string    Cloud service type.
  data.orders.[N].order_actual_amount
    number    Actual amount paid. The value is a floating point number accurate to two decimal places.
  data.orders.[N].order_payable_amount
    number    Amount due. The value is a floating point number accurate to two decimal places.
  data.orders.[N].order_amount
    number    Order amount. The value is a floating point number accurate to two decimal places.
  data.orders.[N].customer_id
    string    Customer ID.
  data.orders.[N].customer_name
    string    Customer account name.
  data.orders.[N].channel_code
    string    Order placement channel code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
