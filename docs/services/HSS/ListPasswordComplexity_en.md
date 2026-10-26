# ListPasswordComplexity

This API is used to query the password complexity policy detection report.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/password-complexity`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --host_id
    optional    string    query    **Definition**
    Server ID. If this parameter is not specified, all the servers of the user are queried.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    0
  --host_ip
    optional    string    query    **Definition**
    Server IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    0
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    0
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --result_type
    optional    string    query    **Definition**
    Result type.
    **Constraints**
    N/A
    **Range**
    - **unhandled**
    - **ignored**
    
    **Default Value**
    unhandled
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListPasswordComplexity --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListPasswordComplexity --skeleton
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
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "result_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListPasswordComplexity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of records.
    **Range**
    N/A
  data_list.[N].host_id
    string    **Definition**
    Server ID.
    **Range**
    N/A
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    N/A
  data_list.[N].host_ip
    string    **Definition**
    Server IP address (private IP address). This field is retained for compatibility purposes.
    **Range**
    N/A
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    N/A
  data_list.[N].public_ip
    string    **Definition**
    Server EIP.
    **Range**
    N/A
  data_list.[N].min_length
    boolean    **Definition**
    Whether the minimum password length meets the requirement.
    **Range**
    - **true**: It meets the requirement.
    - **false**: It does not meet the requirement.
  data_list.[N].uppercase_letter
    boolean    **Definition**
    Whether the uppercase letter setting meets the requirement.
    **Range**
    - **true**: It meets the requirement.
    - **false**: It does not meet the requirement.
  data_list.[N].lowercase_letter
    boolean    **Definition**
    Whether the lowercase letter setting meets the requirement.
    **Range**
    - **true**: It meets the requirement.
    - **false**: It does not meet the requirement.
  data_list.[N].number
    boolean    **Definition**
    Whether the number setting meets requirements. If it does, the value is **true**. If it does not, the value is **false**.
    **Range**
    - **true**: It meets the requirement.
    - **false**: It does not meet the requirement.
  data_list.[N].special_character
    boolean    **Definition**
    Whether the special character setting meets requirements. If it does, the value is **true**. If it does not, the value is **false**.
    **Range**
    - **true**: It meets the requirement.
    - **false**: It does not meet the requirement.
  data_list.[N].min_length_num
    integer    **Definition**
    Minimum length of a password defined in the password complexity policy.
    **Range**
    8 - 26
  data_list.[N].min_uppercase_letter
    integer    **Definition**
    Minimum number of uppercase letters defined in the password complexity policy.
    **Range**
    0 - 10
  data_list.[N].min_lowercase_letter
    integer    **Definition**
    Minimum number of lowercase letters defined in the password complexity policy.
    **Range**
    0 - 10
  data_list.[N].min_number
    integer    **Definition**
    Minimum number of numbers defined in the password complexity policy.
    **Range**
    0 - 10
  data_list.[N].min_special_character
    integer    **Definition**
    Minimum number of special characters defined in the password complexity policy.
    **Range**
    0 - 10
  data_list.[N].update_time
    integer    **Definition**
    Last scan time.
    **Range**
    N/A
  data_list.[N].suggestion
    string    **Definition**
    Modification suggestion.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "host_id": "76fa440a-5a08-43fa-ac11-d12183ab3a14",
      "host_ip": "192.168.0.59",
      "host_name": "ecs-6b96",
      "lowercase_letter": false,
      "min_length": true,
      "min_length_num": 8,
      "min_lowercase_letter": 1,
      "min_number": 1,
      "min_special_character": 1,
      "min_uppercase_letter": 1,
      "number": false,
      "private_ip": "192.168.0.8",
      "public_ip": "100.85.85.85",
      "special_character": false,
      "suggestion": "The password should contain at least 3 of the following character types: uppercase letters, lowercase letters, digits, and special characters. ",
      "update_time": 0,
      "uppercase_letter": false
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
