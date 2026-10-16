# UpdateAiPolicyDetail

This API is used to modify policy details. This API is complex and you are not advised to call it. You are advised to modify policy details on the Huawei Cloud console.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/ai/policy/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --content
    required    string    body    **Definition**
    Policy details
    **Constraints**
    Mandatory
    **Range**
    The value can contain 1 to 65,535 characters.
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
  --policy_name
    required    string    body    **Definition**
    Policy Name
    **Constraints**
    Mandatory
    **Range**
    - 0: Intention-behavior consistency check
    - 1: Command execution control
    - 2: File access control
    - 3: Sensitive information check
    - 4: Role constraint
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS UpdateAiPolicyDetail --cli-profile=profileName --project_id=value --content=value --policy_id=value --policy_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
