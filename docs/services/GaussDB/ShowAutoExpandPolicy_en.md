# ShowAutoExpandPolicy

This API is used to query a storage autoscaling policy.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/storage/auto-expand-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
```

## Examples

```bash
hcloud GaussDB ShowAutoExpandPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  switch_option
    boolean    **Definition**
    
    Whether to enable an autoscaling policy.
  limit_size
    integer    **Definition**
    
    Limit of storage (GB) that can be automatically scaled up to.
  trigger_available_percent
    integer    **Definition**
    
    Percentage of available storage. The storage will be automatically scaled up if the available storage drops to or below the value of this parameter.
  step_percent
    integer    **Definition**
    
    Scaling step when the storage is scaled by percentage.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit_size": 500,
  "step_percent": 20,
  "switch_option": false,
  "trigger_available_percent": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
