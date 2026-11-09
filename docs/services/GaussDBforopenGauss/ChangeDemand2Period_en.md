# ChangeDemand2Period

Changing the Billing Mode from Pay-per-Use to Yearly/Monthly

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/change-charge-mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charge_info.period_num
    required    integer    body    **Definition**:
    Number of months or years of the subscription.
    **Constraints**:
    N/A
    **Range**:
    - If period_type is set to month, the value ranges from 1 to 9.
    - If period_type is set to year, the value ranges from 1 to 3.
    
    When a floating-point value is used, the value is automatically truncated to an integer.
    **Default Value**:
    N/A
  --charge_info.period_type
    required    string    body    **Definition**:
    Period type.
    **Constraints**:
    N/A
    **Range**:
    - year：yearly subscription
    - month：monthly subscription
    
    **Default Value**:
    N/A
  --entity_ids.[N]
    required    array<string>    body    **Definition**:
    IDs of instances that need to be changed to yearly/monthly billing.
    **Constraints**:
    N/A
  --charge_info.is_auto_pay
    optional    boolean    body    **Definition**:
    Whether to enable automatic payment.
    **Constraints**:
    N/A
    **Range**:
    - true：The order will be automatically paid.
    - false：The order will be manually paid.
    
    **Default Value**:
    false
  --charge_info.is_auto_renew
    optional    boolean    body    **Definition**:
    Whether to enable auto-renewal.
    **Constraints**:
    N/A
    **Range**:
    - true：Automatic renewal is enabled.
    - false：Automatic renewal is disabled.
    
    **Default Value**:
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ChangeDemand2Period --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ChangeDemand2Period --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charge_info": {
      "is_auto_pay": false,
      "is_auto_renew": false,
      "period_num": 1,
      "period_type": "year"
    },
    "entity_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ChangeDemand2Period --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  order_ids.[N]
    array<string>    **Definition**:
    Order IDs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_ids": [
    "CS2205191100OWHLL"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
