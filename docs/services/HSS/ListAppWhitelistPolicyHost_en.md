# ListAppWhitelistPolicyHost

This API is used to query the servers associated with a process whitelist policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/app/host`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    required    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    Length: 1 to 256 characters
    **Default Value**
    **0**: default enterprise project.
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
  --apply_status
    optional    boolean    query    **Definition**
    Policy application status.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    
    **Default Value**
    N/A
  --asset_value
    optional    string    query    **Definition**
    Asset importance.
    **Constraints**
    N/A
    **Range**
    - **important**
    - **common**
    - **test**
    **Default Value**
    None
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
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
  --os_type
    optional    string    query    **Definition**
    OS type.
    **Constraints**
    N/A
    **Range**
    - **Linux**
    - **Windows**
    
    **Default Value**
    None
  --policy_id
    optional    string    query    Policy ID
  --policy_name
    optional    string    query    Policy name
  --private_ip
    optional    string    query    **Definition**
    Server private IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --public_ip
    optional    string    query    **Definition**
    Server EIP.
    **Constraints**
    N/A
    **Range**
    For IPv4, the value contains 7 to 15 characters. For IPv6, the value contains 15 to 39 characters.
    **Default Value**
    None
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAppWhitelistPolicyHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAppWhitelistPolicyHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "apply_status": true,
    "asset_value": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "learning_status": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "policy_id": "value",
    "policy_name": "value",
    "private_ip": "value",
    "public_ip": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAppWhitelistPolicyHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].public_ip
    string    **Definition**
    Elastic IP Address (EIP)
    **Range**
    The value is a string of 1 to 256 characters and can be an IPv4 or IPv6 address. (An IPv4 address can contain 7 to 15 characters. An IPv6 address can contain 15 to 39 characters.)
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].asset_value
    string    **Definition**
    Asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].policy_name
    string    Policy name
  data_list.[N].event_num
    integer    **Definition**
    Number of events on a server.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].os_type
    string    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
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
  data_list.[N].apply_status
    boolean    **Definition**
    Apply or not.
    **Range**
    - **true**: Yes
    - **false**: No
  data_list.[N].intercept
    boolean    Block or not
  data_list.[N].policy_id
    string    Policy ID
  data_list.[N].policy_type
    string    Policy type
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
      "apply_status": true,
      "asset_value": "important",
      "event_num": 10,
      "host_id": "bdcb6303b37c613427****73e0024864019eaf982f30c9384db",
      "host_name": "host name",
      "intercept": true,
      "learning_status": "effecting",
      "os_type": "Linux",
      "policy_id": "policy id",
      "policy_name": "policy name",
      "policy_type": "block",
      "private_ip": "127.0.0.1",
      "public_ip": "127.0.0.1"
    }
  ],
  "total_num": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
