# ShowPolicySwitchStatus

This API is used to query the global switch of a specified policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/policy/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    required    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    Length: 1 to 256 characters
    **Default Value**
    **0**: default enterprise project.
  --policy_name
    required    string    query    **Definition**
    Policy name.
    **Constraints**
    N/A
    **Range**
    - **sp_feature**: self-protection policy
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS ShowPolicySwitchStatus --cli-profile=profileName --project_id=value --enterprise_project_id=value --policy_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policy_name
    string    **Definition**
    Policy name.
    **Range**
    Length: 1 to 128 characters
  enable
    boolean    **Definition**
    Whether the global policy switch is enabled.
    **Range**
    - **true**: yes
    - **false**: no
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enable": true,
  "policy_name": "sp_feature"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
