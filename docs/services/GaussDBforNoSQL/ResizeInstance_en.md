# ResizeInstance

This API is used to modify DB instance specifications.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/resize`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --resize.target_spec_code
    required    string    body    Resource specification code of the new specification For details about how to obtain the value, see the response values of flavors.spec_code in Querying Database Specifications.
  --is_auto_pay
    optional    string    body    Payment method. When creating a yearly/monthly instance, you can specify whether to automatically pay with your account. This parameter does not affect the payment method of automatic renewal.
    - This parameter is invalid when the instance class is scaled down.
    - When the instance class is scaled up:
      - true: indicates that the fee is automatically paid from the account.
      - false: indicates that the fee is manually paid from the account. This payment method is used by default.
```

## Examples

```bash
hcloud GaussDBforNoSQL ResizeInstance --cli-profile=profileName --project_id=value --instance_id=value --resize.target_spec_code=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID. This parameter is returned only for pay-per-use instances.
  order_id
    string    Order ID. This parameter is returned when a yearly/monthly instance is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
