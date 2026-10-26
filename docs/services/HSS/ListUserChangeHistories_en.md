# ListUserChangeHistories

This API is used to obtain the account change history.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/user/change-history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --change_type
    optional    string    query    **Definition**
    Account change type.
    **Constraints**
    N/A
    **Range**
    - **ADD**
    - **DELETE**
    - **MODIFY**
    
    **Default Value**
    N/A
  --end_time
    optional    integer    query    **Definition**
    End time of a change. Its value is a 13-digit timestamp.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 4,070,880,000,000.
    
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
  --host_id
    optional    string    query    **Definition**
    Unique ID of a server.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10 to 200
    
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 10,000.
    
    **Default Value**
    N/A
  --private_ip
    optional    string    query    **Definition**
    Server private IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    
    **Default Value**
    N/A
  --root_permission
    optional    boolean    query    **Definition**
    Whether a user has root permissions.
    **Constraints**
    N/A
    **Range**
    **true**: The user has root permissions.
    **false**: The user does not have root permissions.
    
    **Default Value**
    N/A
  --start_time
    optional    integer    query    **Definition**
    Start time of a change. Its value is a 13-digit timestamp.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 4,070,880,000,000.
    
    **Default Value**
    N/A
  --user_name
    optional    string    query    **Definition**
    Username.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListUserChangeHistories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListUserChangeHistories --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "change_type": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "root_permission": true,
    "start_time": 1,
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListUserChangeHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of changed accounts.
    **Range**
    The value range is 0 to 10,000,000.
  data_list.[N].agent_id
    string    **Definition**
    Agent ID.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].change_type
    string    **Definition**
    Change Type
    **Range**
    - **ADD**
    - **DELETE**
    - **MODIFY**
  data_list.[N].host_id
    string    **Definition**
    Server ID.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].login_permission
    boolean    **Definition**
    Whether the user has the login permission.
    **Range**
    **true**: The user has the login permission.
    **false**: The user does not have the login permission.
  data_list.[N].root_permission
    boolean    **Definition**
    Whether a user has root permissions.
    **Range**
    **true**: The user has root permissions.
    **false**: The user does not have root permissions.
  data_list.[N].user_group_name
    string    **Definition**
    User group name.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].user_home_dir
    string    **Definition**
    User directory.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].shell
    string    **Definition**
    User startup shell
    **Range**
    Length: 1 to 128 characters
  data_list.[N].user_name
    string    **Definition**
    Username.
    **Range**
    Length: 1 to 128 characters
  data_list.[N].expire_time
    integer    **Definition**
    Expiration time, which is a timestamp. The default unit is millisecond.
    **Range**
    Length: 0 to 4,070,880,000,000
  data_list.[N].recent_scan_time
    integer    **Definition**
    Time when an account was added, modified, or deleted.
    **Range**
    Length: 0 to 4,070,880,000,000
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "0bf792d910xxxxxxxxxxx52cb7e63exxx",
      "change_type": "ADD",
      "expire_time": 1667039707730,
      "host_id": "13xxxxxxxece69",
      "host_name": "test",
      "login_permission": false,
      "private_ip": "192.168.0.1",
      "recent_scan_time": 1667039707730,
      "root_permission": false,
      "shell": "/sbin/nologin",
      "user_group_name": "bin",
      "user_home_dir": "/test",
      "user_name": "bin"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
