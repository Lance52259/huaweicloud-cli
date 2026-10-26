# ListSystemUserWhiteList

This API is used to query the system user whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/event/white-list/userlist`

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
  --system_user_name
    optional    string    query    System username
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListSystemUserWhiteList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListSystemUserWhiteList --skeleton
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
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "system_user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListSystemUserWhiteList --cli-profile=profileName --cli-jsonInput=request.json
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
  remain_num
    integer    Number of whitelists that can be added
  limit_num
    integer    Maximum number of whitelists
  data_list.[N].enterprise_project_name
    string    Enterprise project name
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
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].public_ip
    string    **Definition**
    Elastic IP Address (EIP)
    **Range**
    The value is a string of 1 to 256 characters and can be an IPv4 or IPv6 address. (An IPv4 address can contain 7 to 15 characters. An IPv6 address can contain 15 to 39 characters.)
  data_list.[N].system_user_name_list.[N]
    array<string>    System username
  data_list.[N].update_time
    integer    Update time, in milliseconds
  data_list.[N].remarks
    string    Remarks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "enterprise_project_name": "All projects",
      "host_id": "831a6c79-6964-43cd-a395-ff4c20e7152f",
      "host_name": "WINDOWS-COMPILE",
      "private_ip": "192.168.8.181",
      "public_ip": "100.1.1.1",
      "remarks": "22311",
      "system_user_name_list": [
        "1"
      ],
      "update_time": 1736161293304
    }
  ],
  "limit_num": 10,
  "remain_num": 1,
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
