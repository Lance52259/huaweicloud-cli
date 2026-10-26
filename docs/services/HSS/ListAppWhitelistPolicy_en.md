# ListAppWhitelistPolicy

This API is used to query process whitelist policies.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/app/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --intercept
    optional    boolean    query    **Definition**
    Whether to enable blocking.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    
    **Default Value**
    N/A
  --learning_status
    optional    string    query    **Definition**
    Policy learning status.
    **Constraints**
    N/A
    **Range**
    
    - **effecting**: The learning is complete, and the policy has been applied.
    - **learned**: The learning is complete, and the results are to be confirmed.
    - **learning**: The learning is in progress.
    - **pause**: paused
    - **abnormal**: The learning is abnormal.
    **Default Value**
    N/A
  --policy_name
    optional    string    query    Policy name
  --policy_type
    optional    string    query    **Definition**
    Process whitelist policy type.
    **Constraints**
    N/A
    **Range**
    - **block**: conservative mode
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAppWhitelistPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAppWhitelistPolicy --skeleton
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
    "intercept": true,
    "learning_status": "value",
    "limit": 1,
    "offset": 1,
    "policy_name": "value",
    "policy_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAppWhitelistPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].policy_id
    string    Policy ID
  data_list.[N].policy_name
    string    Policy name
  data_list.[N].policy_type
    string    **Definition**
    Process whitelist policy type.
    **Range**
    - **block**: conservative mode
  data_list.[N].learning_status
    string    **Definition**
    Learning state.
    **Constraints**
    N/A
    **Range**
    - **effecting**: The learning is complete, and the policy has been applied.
    - **learned**: The learning is complete, and the results are to be confirmed.
    - **learning**: The learning is in progress.
    - **pause**: The instance was paused.
    - **abnormal**: The learning is abnormal.
    **Default Value**
    N/A
  data_list.[N].learning_days
    integer    **Definition**
    Policy learning period (days).
    **Range**
    Minimum value: 3; maximum value: 30
  data_list.[N].specified_dir
    boolean    **Definition**
    Whether to specify a directory for learning.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  data_list.[N].dir_list.[N]
    array<string>    Monitoring directory list
  data_list.[N].file_extension_list.[N]
    array<string>    Monitored file name extension list.
  data_list.[N].intercept
    boolean    **Definition**
    Whether to enable blocking.
    **Range**
    - **true**: Yes
    - **false**: No
  data_list.[N].auto_detect
    boolean    **Definition**
    Whether to automatically enable detection.
    **Range**
    - **true**: Yes
    - **false**: No
  data_list.[N].not_effect_host_num
    integer    **Definition**
    Number of servers where the learning has completed but the policy has not been applied.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].effect_host_num
    integer    **Definition**
    Number of servers where the learning has completed and the policy has been applied.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].trust_num
    integer    **Definition**
    Number of identified trustworthy processes.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].suspicious_num
    integer    **Definition**
    Number of identified suspicious processes.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].malicious_num
    integer    **Definition**
    Number of identified malicious processes.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].unknown_num
    integer    **Definition**
    Number of identified unknown processes.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].abnormal_info_list.[N].abnormal_type
    integer    Exception type
  data_list.[N].abnormal_info_list.[N].abnormal_description
    string    Exception description
  data_list.[N].auto_confirm
    boolean    **Definition**
    Whether to automatically confirm learning results.
    **Range**
    - **true**: Yes
    - **false**: No
  data_list.[N].default_policy
    boolean    **Definition**
    Default process whitelist policy.
    **Range**
    - **true**: Yes
    - **false**: No
  data_list.[N].host_id_list.[N]
    array<string>    Server ID set.
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "abnormal_info_list": [
        {
          "abnormal_description": "Exception description",
          "abnormal_type": 10
        }
      ],
      "auto_confirm": true,
      "auto_detect": true,
      "default_policy": false,
      "dir_list": [
        "/opt"
      ],
      "effect_host_num": 0,
      "file_extension_list": [
        ".txt"
      ],
      "host_id_list": [
        "a241d890-34cb-4747-bce8-2a5f35df67bd"
      ],
      "intercept": false,
      "learning_days": 7,
      "learning_status": "learning",
      "malicious_num": 0,
      "not_effect_host_num": 1,
      "policy_id": "e208b***-f2e8-48bf-a9fe-a8******d900",
      "policy_name": "app_whitelist_20250117161121",
      "policy_type": "block",
      "specified_dir": false,
      "suspicious_num": 0,
      "trust_num": 0,
      "unknown_num": 0
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
