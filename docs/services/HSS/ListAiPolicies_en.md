# ListAiPolicies

This API is used to query the policy list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/ai/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_group_id
    required    string    query    **Definition**
    Policy group ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 20 characters.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud HSS ListAiPolicies --cli-profile=profileName --project_id=value --policy_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].policy_id
    string    **Definition**
    Policy ID.
    **Range**
    The value can contain 1 to 20 characters.
  data_list.[N].policy_name
    string    **Definition**
    Policy Name
    **Range**
    - 0: Intention-behavior consistency check
    - 1: Command execution control
    - 2: File access control
    - 3: Sensitive information check
    - 4: Role constraint
  data_list.[N].enabled
    boolean    **Definition**
    Whether to enable
    **Range**
    - **false**: no
    - **true**: yes
  data_list.[N].policy_group_id
    string    **Definition**
    Policy group ID.
    **Range**
    The value can contain 1 to 20 characters.
  data_list.[N].content
    string    **Definition**
    Policy details
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].description
    string    **Definition**
    Policy description.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].update_time
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "content": null,
      "create_time": 1778874953990,
      "description": "description1",
      "enabled": false,
      "policy_group_id": "2058436565955923961",
      "policy_id": "2058436565955923968",
      "policy_name": "policy_name",
      "update_time": 1778874953990
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
