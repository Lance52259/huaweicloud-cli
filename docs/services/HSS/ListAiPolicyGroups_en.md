# ListAiPolicyGroups

This API is used to query the policy group list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/ai/policy/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    optional    string    query    **Definition**
    Policy group ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 20 characters.
    **Default Value**
    N/A
  --group_name
    optional    string    query    **Definition**
    Policy group name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --object_type
    optional    integer    query    **Definition**
    Object type
    **Constraints**
    N/A
    **Range**
    - 0: cloud service
    - 1: third-party
    
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --protection_object
    optional    string    query    **Definition**
    Protected Object
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAiPolicyGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAiPolicyGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_id": "value",
    "group_name": "value",
    "limit": 1,
    "object_type": 1,
    "offset": 1,
    "protection_object": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAiPolicyGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].group_id
    string    **Definition**
    Policy group ID.
    **Range**
    The value can contain 1 to 20 characters.
  data_list.[N].group_name
    string    **Definition**
    Policy group name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].group_type
    integer    **Definition**
    Policy group ID.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].project_id
    string    Project ID
  data_list.[N].protection_object
    string    **Definition**
    Protection object
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].object_type
    integer    **Definition**
    Protected object type.
    **Range**
    - 0: cloud service
    - 1: third-party
  data_list.[N].object_num
    integer    **Definition**
    Protected object count
    **Range**
    The value ranges from **0** to **100,000**.
  data_list.[N].is_default
    boolean    **Definition**
    Whether the policy is the default policy.
    **Range**
    - **false**: no
    - **true**: yes
  data_list.[N].is_exclusive
    boolean    **Definition**
    Whether the policy is the default policy.
    **Range**
    - **false**: no
    - **true**: yes
  data_list.[N].enabled
    boolean    **Definition**
    Whether to enable
    **Range**
    - **false**: no
    - **true**: yes
  data_list.[N].detail_is_used
    boolean    **Definition**
    Whether to enable
    **Range**
    - **false**: no
    - **true**: yes
  data_list.[N].description
    string    **Definition**
    Description
    **Range**
    The value can contain 0 to 256 characters.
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
  data_list.[N].policy_list.[N].policy_id
    string    **Definition**
    Policy ID.
    **Range**
    The value can contain 1 to 20 characters.
  data_list.[N].policy_list.[N].policy_name
    string    **Definition**
    Policy Name
    **Range**
    - 0: Intention-behavior consistency check
    - 1: Command execution control
    - 2: File access control
    - 3: Sensitive information check
    - 4: Role constraint
  data_list.[N].policy_list.[N].enabled
    boolean    **Definition**
    Whether to enable
    **Range**
    - **false**: no
    - **true**: yes
  data_list.[N].agent_id_list.[N]
    array<string>    Agent ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "create_time": 1778874953990,
      "description": "1111",
      "enabled": true,
      "group_id": "2058116443399700480",
      "group_name": "xxxx",
      "is_default": true,
      "object_num": 1,
      "object_type": 0,
      "policy_list": null,
      "project_id": "84b5266c14ae489fa6549827f032dc62",
      "protection_object": "OfficeClaw",
      "update_time": 1779604792737
    }
  ],
  "total_num": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
