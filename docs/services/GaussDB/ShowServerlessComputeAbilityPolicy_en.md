# ShowServerlessComputeAbilityPolicy

This API is used to query a serverless compute policy.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/serverless/policy`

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
hcloud GaussDB ShowServerlessComputeAbilityPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  current_vcpus
    string    **Definition**
    
    Current compute.
    
    **Range**
    
    The value is between the maximum compute and the minimum compute.
  min_vcpus
    string    **Definition**
    
    Minimum compute.
    
    **Range**
    
    ≥ 0.5
  max_vcpus
    string    **Definition**
    
    Maximum compute.
    
    **Range**
    
    ≥ 4
  scale_out_switch
    boolean    **Definition**
    
    Whether the function for adding or deleting read replicas is enabled.
    
    **Range**
    - **true**: The function for adding or deleting read replicas is enabled.
    - **false**: The function for adding or deleting read replicas is disabled.
  max_readonly_node_count
    integer    **Definition**
    
    Maximum number of read replicas.
    
    **Range**
    
    ≥ 2
  min_readonly_node_count
    integer    **Definition**
    
    Minimum number of read replicas.
    
    **Range**
    
    ≥ 1
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current_vcpus": 2,
  "max_readonly_node_count": null,
  "max_vcpus": 6,
  "min_readonly_node_count": null,
  "min_vcpus": 2,
  "scale_out_switch": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
