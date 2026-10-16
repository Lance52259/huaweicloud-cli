# ResumePauseAiPolicies

This API is used to enable or disable a policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/ai/policy/operate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enabled
    required    boolean    body    **Definition**
    Whether to enable
    **Constraints**
    Mandatory
    **Range**
    - **false**: no
    - **true**: yes
    
    **Default Value**
    N/A
  --policy_id
    required    string    body    **Definition**
    Policy ID.
    **Constraints**
    Mandatory
    **Range**
    The value can contain 1 to 20 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS ResumePauseAiPolicies --cli-profile=profileName --project_id=value --enabled=true --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
