# ListAiPolicyDetail

This API is used to query policy details.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/ai/policy/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    query    **Definition**
    Policy group ID.
    **Constraints**
    Mandatory
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    N/A
  --policy_name
    required    string    query    **Definition**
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
hcloud HSS ListAiPolicyDetail --cli-profile=profileName --project_id=value --policy_id=value --policy_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  content
    string    **Definition**
    Policy details
    **Range**
    The value can contain 0 to 65,535 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content": "[{\"action\":1,\"description\":\"1\",\"enabled\":false,\"example\":\"1\",\"id\":3,\"isDefault\":true,\"updateTime\":1779591474218,\"value\":\"command_3\"}]"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
