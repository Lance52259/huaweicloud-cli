# ListWeakPasswordUsers

This API is used to query the list of weak password detection results.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/weak-password-users`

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
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --host_ip
    optional    string    query    **Definition**
    Server IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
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
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --user_name
    optional    string    query    **Definition**
    Name of an account using a weak password.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 32 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListWeakPasswordUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListWeakPasswordUsers --skeleton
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
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListWeakPasswordUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total weak passwords.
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
  data_list.[N].update_time
    integer    **Definition**
    Latest scan time, in ms.
    **Range**
    N/A
  data_list.[N].weak_pwd_accounts.[N].user_name
    string    **Definition**
    Name of an account using a weak password.
    **Range**
    N/A
  data_list.[N].weak_pwd_accounts.[N].service_type
    string    **Definition**
    Account Type
    **Range**
    - **system**: system account
    - **mysql**: MySQL account
    - **redis**: Redis account
    - tomcat: Tomcat account
    - ftp: FTP account
  data_list.[N].weak_pwd_accounts.[N].duration
    integer    **Definition**
    Validity period of a weak password, in days
    **Range**
    N/A
  data_list.[N].weak_pwd_accounts.[N].desensitized_weak_passwords
    string    **Definition**
    Masked weak password.
    **Range**
    N/A
  data_list.[N].weak_pwd_accounts.[N].suggestion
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
      "host_id": "caa958adxxxxxxa481",
      "host_ip": "192.168.0.8",
      "host_name": "ubuntu1",
      "private_ip": "192.168.0.8",
      "public_ip": "100.85.85.85",
      "update_time": 0,
      "weak_pwd_accounts": [
        {
          "desensitized_weak_passwords": "$a****1**",
          "duration": 2147483647,
          "service_type": "system",
          "suggestion": "The Password should contain the following character types: uppercase letters, lowercase letters, digits, and special characters.",
          "user_name": "localhost1"
        }
      ]
    },
    {
      "host_id": "caa958adxxxxxxa482",
      "host_ip": "192.168.0.9",
      "host_name": "ubuntu2",
      "private_ip": "192.168.0.8",
      "public_ip": "",
      "update_time": 0,
      "weak_pwd_accounts": [
        {
          "desensitized_weak_passwords": "*******",
          "duration": 2147483647,
          "service_type": "system",
          "suggestion": "The minimum number of characters in a password should not be smaller than 8",
          "user_name": "localhost2"
        }
      ]
    }
  ],
  "total_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
