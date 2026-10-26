# ShowBaselineDirectory

This API is used to query the baseline directory information of a baseline detection policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/security-checks/directory`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --select_type
    required    string    query    **Details**:
    Determines the order of the directory structure.
    **Constraints**
    N/A
    **Range**
    - check_type: The level-2 directory is the baseline name.
    - tag: The level-2 directory is the check item type.
    
    **Default Value**
    N/A
  --support_os
    required    string    query    **Details**:
    OSs that support baseline check
    **Constraints**
    N/A
    **Range**
    - Linux
    - Windows
    
    **Default Value**
    Linux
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
  --group_id
    optional    string    query    **Details**:
    Displays the check items selected for the policy group.
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 64 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowBaselineDirectory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowBaselineDirectory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "group_id": "value",
    "select_type": "value",
    "support_os": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowBaselineDirectory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_condition.type
    string    **Definition**
    Scheduled task type.
    **Range**
    - **fixed_weekday**: fixed workday
  task_condition.day_of_week.[N]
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
  task_condition.hour
    integer    **Definition**
    The scheduled task is triggered at the hour specified by this parameter.
    **Range**
    Minimum value: 0; maximum value: 23
  task_condition.minute
    integer    **Definition**
    The scheduled task is triggered at the minute specified by this parameter.
    **Range**
    Minimum value: 0; maximum value: 59
  task_condition.random_offset
    integer    **Definition**
    Random deviation time (seconds).
    **Range**
    Minimum value: 0; maximum value: 7,200
  baseline_directory_list.[N].type
    string    The meaning varies according to the value of select_type.
    - When select_type is set to check_type, this field indicates the baseline name.
    - When select_type is set to tag, this parameter indicates the type of the baseline check item.
  baseline_directory_list.[N].standard
    string    Standard type. Its value can be:
      - cn_standard: DJCP MLPS compliance standard
      - hw_standard: Cloud security practice standard
      - cis_standard: common security standard
  baseline_directory_list.[N].data_list.[N].name
    string    The meaning varies according to the value of select_type.
    - When select_type is set to check_type, this field indicates the type of the baseline check item.
    - When select_type is set to tag, this field indicates the baseline name.
  baseline_directory_list.[N].data_list.[N].enable
    boolean    Whether the item is selected
  pwd_directory_list.[N].tag
    string    Level-1 label of weak passwords and password complexity, including:
      - weakpwd_pwdcomplexity: weak password and password complexity
      - weakpwd: weak password detection
  pwd_directory_list.[N].sub_tag
    string    The password check contains the following sub-labels. The options are as follows:
      - weak_pwd: Common weak password detection
      - pwd_complexity: password complexity policy check
  pwd_directory_list.[N].checked
    boolean    **Definition**
    Whether this item is selected
    **Range**
    - **true**: selected
    - **false**: not selected
  pwd_directory_list.[N].key
    string    Unique value in the directory:
      - weak_pwd: Common weak password detection
      - pwd_complexity: password complexity policy detection
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "baseline_directory_list": [
    {
      "data_list": [
        {
          "enable": true,
          "name": "Access control"
        },
        {
          "enable": true,
          "name": "Service deployment"
        }
      ],
      "standard": "cn_standard",
      "type": "SSH"
    },
    {
      "data_list": [
        {
          "enable": true,
          "name": "Access control"
        },
        {
          "enable": true,
          "name": "Service deployment"
        }
      ],
      "standard": "hw_standard",
      "type": "Apache"
    }
  ],
  "pwd_directory_list": [
    {
      "checked": true,
      "key": "weak_pwd",
      "sub_tag": "weak_pwd",
      "tag": "weakpwd_pwdcomplexity"
    },
    {
      "checked": true,
      "key": "pwd_complexity",
      "sub_tag": "pwd_complexity",
      "tag": "weakpwd_pwdcomplexity"
    }
  ],
  "task_condition": {
    "day_of_week": [
      "mon",
      "sun"
    ],
    "hour": 4,
    "minute": 0,
    "random_offset": 3600,
    "type": "fixed_weekday"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
