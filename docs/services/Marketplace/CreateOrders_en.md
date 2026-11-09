# CreateOrders

Creating Orders

- Service: Marketplace (Marketplace)
- API Version: v1
- Request: `POST /api/mkp-openapi-public/global/v1/order/batch-order`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Service-Transaction-ID
    required    string    header    Transaction ID, which is a header parameter used for idempotent service operations.
  --order_infos.[N].agreement_params.[N].id
    required    string    body    Agreement ID.
  --order_infos.[N].agreement_params.[N].verion
    required    string    body    Agreement version.
  --order_infos.[N].offering_infos.[N].offering_id
    required    string    body    Offering id.
  --order_infos.[N].order_type
    required    string    body    new：subscription
  --order_infos.[N].request_id
    required    string    body    Request ID
  --order_infos.[N].auto_pay
    optional    string    body    Whether automatic payment is enabled：
    YES：yes
    NO：no
    Default value: NO.
  --order_infos.[N].auto_renew
    optional    integer    body    Whether auto-renewal is enabled：
    0：no
    1：yes
  --order_infos.[N].extend_params
    optional    string    body    Extended parameters, in JSON string format.
  --order_infos.[N].offering_infos.[N].cycle_number
    optional    integer    body    Number of billing cycles.
  --order_infos.[N].offering_infos.[N].cycle_type
    optional    string    body    This parameter is mandatory when charging_mode is set to 1 (yearly/monthly).
    Billing cycle type.
    “year”：year
    “month”：month
    “day”：day
  --order_infos.[N].offering_infos.[N].extend_params
    optional    string    body    Extended parameters, in JSON string format.
  --order_infos.[N].offering_infos.[N].linear_attr.measure_id
    optional    integer    body    Measurement unit ID.
  --order_infos.[N].offering_infos.[N].linear_attr.value
    optional    integer    body    Linear attribute value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Marketplace CreateOrders --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Marketplace CreateOrders --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "order_infos": [
      {
        "agreement_params": [
          {
            "id": "string",
            "verion": "string"
          }
        ],
        "auto_pay": "YES",
        "auto_renew": 0,
        "extend_params": "string",
        "offering_infos": [
          {
            "cycle_number": 0,
            "cycle_type": "string",
            "extend_params": "string",
            "linear_attr": {
              "measure_id": 0,
              "value": 0
            },
            "offering_id": "string"
          }
        ],
        "order_type": "string",
        "request_id": "string"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Marketplace CreateOrders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Return code
  error_msg
    string    Return message
  data.[N].order_id
    string    Order ID.
  data.[N].request_id
    string    Request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
