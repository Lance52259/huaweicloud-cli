# CreateColdVolume

This API is used to create cold storage for an instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/cold-volume`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. To obtain the value, call the Querying Instances and Details API. If no instance is available, call the Creating an Instance API to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --size
    required    integer    body    **Definition**
    Size in GB of the cold storage to be created.
    **Constraints**
    N/A
    **Range**
    The value ranges from 500 GB to 100,000 GB.
    **Default Value**
    N/A
  --is_auto_pay
    optional    string    body    **Definition**
    Whether an order is paid automatically from your account when you buy cold storage for a yearly/monthly instance. This parameter does not affect the payment mode of auto-renewal.
    **Constraints**
    N/A
    **Range**
    - true: The order is automatically paid from the account.
    - false (default value): The order is manually paid from the account.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL CreateColdVolume --cli-profile=profileName --project_id=value --instance_id=value --size=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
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
