# ShowAppWhitelistPolicy

This API is used to query details about a process whitelist policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/app/{{policy_id}}/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Policy ID.
    **Constraints**
    Mandatory.
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ShowAppWhitelistPolicy --cli-profile=profileName --project_id=value --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policy_id
    string    Policy ID
  policy_name
    string    Policy name
  policy_type
    string    **Definition**
    Process whitelist policy type.
    **Range**
    - **block**: conservative mode
  intercept
    boolean    **Definition**
    Whether to enable blocking.
    **Range**
    - **true**: Yes
    - **false**: No
  update_time
    integer    Update time, in milliseconds
  total_num
    integer    **Definition**
    Total number of processes.
    **Range**
    The value range is 0 to 2,147,483,647.
  unconfirmed_num
    integer    **Definition**
    Processes to be confirmed.
    **Range**
    The value range is 0 to 2,147,483,647.
  trust_num
    integer    **Definition**
    Number of identified trustworthy processes.
    **Range**
    The value range is 0 to 2,147,483,647.
  suspicious_num
    integer    **Definition**
    Number of identified suspicious processes.
    **Range**
    The value range is 0 to 2,147,483,647.
  malicious_num
    integer    **Definition**
    Number of identified malicious processes.
    **Range**
    The value range is 0 to 2,147,483,647.
  unknown_num
    integer    **Definition**
    Number of identified unknown processes.
    **Range**
    The value range is 0 to 2,147,483,647.
  auto_apply
    boolean    **Definition**
    Whether to automatically apply a policy.
    **Range**
    - **true**: Yes
    - **false**: No
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auto_apply": true,
  "intercept": false,
  "malicious_num": 0,
  "policy_id": "5b0ab452-e5d2-473e-a313-23eca885ee28",
  "policy_name": "app_whitelist_h00657476",
  "policy_type": "block",
  "suspicious_num": 0,
  "total_num": 78,
  "trust_num": 78,
  "unconfirmed_num": 0,
  "unknown_num": 0,
  "update_time": 1753189843022
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
