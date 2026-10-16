# ModifyAutoExpandPolicy

This API is used to modify a storage autoscaling policy.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/storage/auto-expand-policy`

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
  --switch_option
    required    boolean    body    **Definition**
    
    Whether to enable an autoscaling policy.
    
    **Range**
    
    - **true**: yes
    - **false**: no
  --limit_size
    optional    integer    body    **Definition**
    
    Limit of storage (GB) that can be automatically scaled up to. The value must be a multiple of 10.
    
    **Range**
    
    10–Maximum storage
    
    Example: **500**
  --step_percent
    optional    integer    body    **Definition**
    
    Scaling step when the storage is scaled by percentage.
    
    **Range**
    
    5–50
  --trigger_available_percent
    optional    integer    body    **Definition**
    
    Percentage of available storage. The storage will be automatically scaled up if the available storage drops to or below the value of this parameter.
    
    **Range**
    
    - 10
    - 15
    - 20
```

## Examples

1. Run `hcloud GaussDB ModifyAutoExpandPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ModifyAutoExpandPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "limit_size": 1,
    "step_percent": 1,
    "switch_option": true,
    "trigger_available_percent": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ModifyAutoExpandPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
