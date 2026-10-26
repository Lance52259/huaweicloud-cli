# ListPorts

This API is used to query the open port list of a single server.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/ports`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --category
    optional    string    query    **Definition**
    Type. The default value is **host**.
    **Constraints**
    N/A
    **Range**
    - **host**
    - **container**
    **Default Value**
    host
  --enterprise_project_id
    optional    string    query    **Definition**
    ID of the enterprise project that the server belongs to.
    The default value of an enterprise project ID is **0**, indicating the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you only have the permissions for a specific enterprise project, to query a server in the project, specify the enterprise project ID. Otherwise, an error will be reported due to insufficient permission.
    **Constraints**
    An enterprise project can be configured only after the enterprise project function is enabled.
    **Range**
    The value can contain 0 to 256 characters.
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
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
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
  --port
    optional    integer    query    **Definition**
    Port number.
    **Constraints**
    N/A
    **Range**
    Minimum value: **1**. Maximum value: **65535**.
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Port Status
    **Constraints**
    N/A
    **Range**
    - **danger**: dangerous port
    - **unknown**: port without known risks
    
    **Default Value**
    N/A
  --type
    optional    string    query    **Definition**
    Port type. It can be **TCP** or **UDP**.
    **Constraints**
    N/A
    **Range**
    - **TCP**: TCP port
    - **UDP**: UDP port
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListPorts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListPorts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "port": 1,
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListPorts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Number of open ports.
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].host_id
    string    **Definition**
    Server ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].laddr
    string    **Definition**
    Listening IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].status
    string    **Definition**
    Port status.
    **Range**
    - **normal**
    - **danger**
    - **unknown**
  data_list.[N].port
    integer    **Definition**
    Port number.
    **Range**
    The value ranges from 0 to 65,535.
  data_list.[N].type
    string    **Definition**
    Port type. It can be **TCP** or **UDP**.
    **Range**
    - **TCP**: TCP port
    - **UDP**: UDP port
  data_list.[N].pid
    integer    **Definition**
    Process ID.
    **Range**
    Minimum value: **1**. Maximum value: **65535**.
  data_list.[N].path
    string    **Definition**
    Path of the executable file of a process.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_id
    string    **Definition**
    Agent ID
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].container_id
    string    **Definition**
    Container ID
    **Range**
    Length: 0 to 128 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "eb5d03f02fffd85aaf5d0ba5c992d97713244f420e0b076dcf6ae0574c78aa4b",
      "container_id": "",
      "host_id": "dd91cd32-a238-4c0e-bc01-3b11653714ac",
      "laddr": "0.0.0.0",
      "path": "/usr/sbin/dhclient",
      "pid": 1507,
      "port": 68,
      "status": "unknown",
      "type": "UDP"
    },
    {
      "agent_id": "eb5d03f02fffd85aaf5d0ba5c992d97713244f420e0b076dcf6ae0574c78aa4b",
      "container_id": "",
      "host_id": "dd91cd32-a238-4c0e-bc01-3b11653714ac",
      "laddr": "127.0.0.1",
      "path": "/usr/sbin/chronyd",
      "pid": 493,
      "port": 323,
      "status": "unknown",
      "type": "UDP"
    }
  ],
  "total_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
