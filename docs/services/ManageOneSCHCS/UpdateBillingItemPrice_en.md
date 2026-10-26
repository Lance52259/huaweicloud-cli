# UpdateBillingItemPrice

Set the unit price for billing items.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/metering/v3.0/billing-items/price`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateBillingItemPrice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateBillingItemPrice --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UpdateBillingItemPrice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
