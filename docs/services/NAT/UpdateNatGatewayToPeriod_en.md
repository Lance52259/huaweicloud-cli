# UpdateNatGatewayToPeriod

This API is used to change the billing mode of a public NAT gateway from pay-per-use to yearly/monthly.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v2/{{project_id}}/nat_gateways/{{nat_gateway_id}}/change_to_period`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --nat_gateway_id
    required    string    path    Specifies the public NAT gateway ID.
  --prepaid_options.is_auto_pay
    optional    boolean    body    Whether the payment will be automatically deducted from your account balance when an order is submitted.
  --prepaid_options.is_auto_renew
    optional    boolean    body    Whether to enable auto renewal.
    true: Auto renewal is enabled.
    false: Auto renewal is disabled.
  --prepaid_options.period_num
    optional    integer    body    Number of subscription periods. The value varies depending on the operations policy.
    The value ranges from 1 to 9, if period_type is set to month.
    The value ranges from 1 to 3, if period_type is set to year.
  --prepaid_options.period_type
    optional    string    body    Subscription period type. There are two options:
    - month: indicates that the service is subscribed by month.
    - year: indicates that the service is subscribed by year.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT UpdateNatGatewayToPeriod --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT UpdateNatGatewayToPeriod --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "prepaid_options": {
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    }
  },
  "path": {
    "nat_gateway_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT UpdateNatGatewayToPeriod --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Specifies the order ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS2304211201WYELB"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
