# SwitchReplica

This API is used to change the deployment model of a distributed instance from 1 primary + 1 standby + 1 log to primary + 2 standby.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/switch-replica`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --is_auto_pay
    optional    boolean    body    **Definition**:
    Whether the order will be automatically paid after yearly/monthly instances are created. This parameter does not affect the payment mode of automatic renewal.
    **Constraints**:
    N/A
    **Range**:
    - true：The order is automatically paid from the account.
    - false：The order is manually paid from the account.
    
    **Default Value**:
    false
```

## Examples

```bash
hcloud GaussDBforopenGauss SwitchReplica --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**:
    Job ID.
    **Range**:
    N/A
  order_id
    string    **Definition**:
    Order ID.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "0da624f7-0eec-4e2b-bfef-0685bb5591f6"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
