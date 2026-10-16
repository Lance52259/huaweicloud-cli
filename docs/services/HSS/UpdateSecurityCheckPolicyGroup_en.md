# UpdateSecurityCheckPolicyGroup

This API is used to modify specified configuration detection policy information.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/baseline/security-checks/policy-group/{{group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    **Definition**
    ID of the configuration check policy group.
    **Constraints**
    N/A
    **Range**
    The string can contain 0 to 128 characters.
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
  --agent_id_list.[N]
    optional    array<string>    body    **Definition**
    Agent ID list of the application servers.
    **Range**
    An ID can contain 20 to 64 characters.
  --check_rule_num
    optional    integer    body    **Definition**
    Number of baseline check items (rules).
    **Range**
    Value range: 1 to 10,000
  --default_group
    optional    boolean    body    **Definition**
    Whether a policy group is the default policy group
    **Range**
    - **true**: Yes
    - **false**: No
  --deletable
    optional    boolean    body    **Definition**
    Whether deletion is supported.
    **Range**
    - **true**: supported
    - **false**: not supported
  --detection_period
    optional    string    body    **Definition**
    Check frequency.
    **Range**
    The value is a string of 1 to 128 characters.
  --group_id
    optional    string    body    **Definition**
    Policy group ID.
    **Range**
    The value can contain 1 to 64 characters.
  --group_name
    optional    string    body    **Definition**
    Policy group name.
    **Range**
    The value can contain 1 to 256 characters.
  --host_num
    optional    integer    body    **Definition**
    Number of application servers.
    **Range**
    The value range is 0 to 1,000,000.
  --policy_info.content
    optional    string    body    **Definition**
    Policy details.
    **Range**
    The value range is 0 to 10,241.
  --support_os
    optional    string    body    **Definition**
    OS supported by the policy
    **Range**
    - Linux
    - Windows
  --task_condition.day_of_week.[N]
    optional    array<string>    body    **Definition**
    Day of a week.
    **Range**
    - sun: Sunday
    - mon: Monday
    - tus: Tuesday
    - wen: Wednesday
    - thu: Thursday
    - fri: Friday
    - sat: Saturday
  --task_condition.hour
    optional    integer    body    **Definition**
    The scheduled task is triggered at the hour specified by this parameter.
    **Range**
    Minimum value: 0; maximum value: 23
  --task_condition.minute
    optional    integer    body    **Definition**
    The scheduled task is triggered at the minute specified by this parameter.
    **Range**
    Minimum value: 0; maximum value: 59
  --task_condition.random_offset
    optional    integer    body    **Definition**
    Random deviation time (seconds).
    **Range**
    Minimum value: 0; maximum value: 7,200
  --task_condition.type
    optional    string    body    **Definition**
    Scheduled task type.
    **Range**
    - **fixed_weekday**: fixed workday
  --weak_pwd_policy_info.content
    optional    string    body    **Definition**
    Policy details.
    **Range**
    The value range is 0 to 10,241.
```

## Examples

1. Run `hcloud HSS UpdateSecurityCheckPolicyGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS UpdateSecurityCheckPolicyGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agent_id_list": [
      {}
    ],
    "check_rule_num": 1,
    "default_group": true,
    "deletable": true,
    "detection_period": "value",
    "group_id": "value",
    "group_name": "value",
    "host_num": 1,
    "policy_info": {
      "content": "value"
    },
    "support_os": "value",
    "task_condition": {
      "day_of_week": [
        {}
      ],
      "hour": 1,
      "minute": 1,
      "random_offset": 1,
      "type": "value"
    },
    "weak_pwd_policy_info": {
      "content": "value"
    }
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS UpdateSecurityCheckPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
