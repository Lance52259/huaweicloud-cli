# ListSecurityCheckPolicyGroup

This API is used to query the configuration check policy group list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/security-checks/policy-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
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
hcloud HSS ListSecurityCheckPolicyGroup --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of configuration checks.
    **Range**
    The value range is 0 to 1,000,000.
  data_list.[N].group_id
    string    **Definition**
    Policy group ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].group_name
    string    **Definition**
    Policy group name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].check_rule_num
    integer    **Definition**
    Number of baseline check items (rules).
    **Range**
    Value range: 1 to 10,000
  data_list.[N].host_num
    integer    **Definition**
    Number of application servers.
    **Range**
    The value range is 0 to 1,000,000.
  data_list.[N].deletable
    boolean    **Definition**
    Whether deletion is supported.
    **Range**
    - **true**: supported
    - **false**: not supported
  data_list.[N].default_group
    boolean    **Definition**
    Whether a policy group is the default policy group
    **Range**
    - **true**: Yes
    - **false**: No
  data_list.[N].support_os
    string    **Definition**
    OS supported by the policy
    **Range**
    - Linux
    - Windows
  data_list.[N].policy_info.content
    string    **Definition**
    Policy details.
    **Range**
    The value range is 0 to 10,241.
  data_list.[N].weak_pwd_policy_info.content
    string    **Definition**
    Policy details.
    **Range**
    The value range is 0 to 10,241.
  data_list.[N].agent_id_list.[N]
    array<string>    **Definition**
    Agent ID list of the application servers.
    **Range**
    An ID can contain 20 to 64 characters.
  data_list.[N].task_condition.type
    string    **Definition**
    Scheduled task type.
    **Range**
    - **fixed_weekday**: fixed workday
  data_list.[N].task_condition.day_of_week.[N]
    array<string>    **Definition**
    Day of a week.
    **Range**
    - sun: Sunday
    - mon: Monday
    - tus: Tuesday
    - wen: Wednesday
    - thu: Thursday
    - fri: Friday
    - sat: Saturday
  data_list.[N].task_condition.hour
    integer    **Definition**
    The scheduled task is triggered at the hour specified by this parameter.
    **Range**
    Minimum value: 0; maximum value: 23
  data_list.[N].task_condition.minute
    integer    **Definition**
    The scheduled task is triggered at the minute specified by this parameter.
    **Range**
    Minimum value: 0; maximum value: 59
  data_list.[N].task_condition.random_offset
    integer    **Definition**
    Random deviation time (seconds).
    **Range**
    Minimum value: 0; maximum value: 7,200
  data_list.[N].detection_period
    string    **Definition**
    Check frequency.
    **Range**
    The value is a string of 1 to 128 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "check_rule_num": 1,
      "default_group": false,
      "deletable": true,
      "group_id": "cfc8b66a-4b3b-42fa-bd94-cd6eacbafc42",
      "group_name": "Copy Windows.",
      "host_num": 0,
      "policy_info": {
        "content": "xxx"
      },
      "support_os": "Windows"
    }
  ],
  "total_num": 1004
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
