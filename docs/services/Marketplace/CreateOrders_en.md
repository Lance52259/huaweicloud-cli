# CreateOrders

Creating Orders

- Service: Marketplace (Marketplace)
- API Version: v1
- Request: `POST /api/mkp-openapi-public/global/v1/order/batch-order`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Marketplace CreateOrders --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Marketplace CreateOrders --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "order_infos": [
      {
        "agreement_params": [
          {
            "id": "value",
            "verion": "value"
          }
        ],
        "auto_pay": "value",
        "auto_renew": 1,
        "extend_params": "value",
        "offering_infos": [
          {
            "cycle_number": 1,
            "cycle_type": "value",
            "extend_params": "value",
            "linear_attr": {
              "measure_id": 1,
              "value": 1
            },
            "offering_id": "value"
          }
        ],
        "order_type": "value",
        "request_id": "value"
      }
    ]
  }
}
```

```bash
hcloud Marketplace CreateOrders --cli-profile=profileName --cli-jsonInput=request.json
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
