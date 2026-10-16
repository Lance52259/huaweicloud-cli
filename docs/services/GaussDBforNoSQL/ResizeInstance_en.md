# ResizeInstance

This API is used to modify DB instance specifications.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/resize`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
