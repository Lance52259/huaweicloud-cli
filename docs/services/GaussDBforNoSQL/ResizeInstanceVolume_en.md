# ResizeInstanceVolume

This API is used to scale up the storage space of an instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/extend-volume`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --size
    required    integer    body    The requested disk capacity. The value must be an integer greater than the current disk capacity.The maximum disk capacity depends on the engine type and specifications.
  --is_auto_pay
    optional    string    body    Payment method. When creating a yearly/monthly DB instance, you can specify whether to automatically pay with your account. This parameter does not affect the payment method of automatic renewal.
    - true: indicates that the fee is automatically paid from the account.
    - false: indicates that the fee is manually paid from the account. This payment method is used by default.
```

## Examples

```bash
hcloud GaussDBforNoSQL ResizeInstanceVolume --cli-profile=profileName --project_id=value --instance_id=value --size=1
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
