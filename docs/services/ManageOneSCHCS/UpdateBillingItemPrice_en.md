# UpdateBillingItemPrice

Set the unit price for billing items.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/metering/v3.0/billing-items/price`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --billing_items.[N].effective_time
    required    string    body    Unit price effective time, the string representing the time zone where the unit price effective time is located. Example: 2025-06-26 07:00:00
  --billing_items.[N].id
    required    string    body    Billing item ID.
  --billing_items.[N].rate_value_hour
    required    string    body    Hourly rate.
  --billing_items.[N].unit_id
    required    string    body    Unit ID.
  --time_zone
    required    string    body    Effective time zone for unit price.
  --billing_items.[N].rate_value_month
    optional    string    body    Monthly unit price.
  --description
    optional    string    body    Reason for modification.
  --domain_id
    optional    string    body    Indicates the domain ID. General price time and space. The value is not empty and the domain price is specified.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateBillingItemPrice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateBillingItemPrice --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "billing_items": [
      {
        "effective_time": "value",
        "id": "value",
        "rate_value_hour": "value",
        "rate_value_month": "value",
        "unit_id": "value"
      }
    ],
    "description": "value",
    "domain_id": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateBillingItemPrice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
