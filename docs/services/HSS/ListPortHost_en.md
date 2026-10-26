# ListPortHost

This API is used to query the list of servers or container hosts with the port.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/ports/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    required    string    query    **Definition**
    Asset Type
    **Constraints**
    N/A
    **Range**
    - **host**: server asset
    - **container**: container asset
    **Default Value**
    host
  --port
    required    integer    query    **Definition**
    Port number.
    **Constraints**
    N/A
    **Range**
    Minimum value: 1; maximum value: 65535 (standard TCP/UDP port range)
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
  --host_ip
    optional    string    query    **Definition**
    Server IP address
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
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
  --type
    optional    string    query    **Definition**
    Port type.
    **Constraints**
    N/A
    **Range**
    TCP and UDP
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListPortHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListPortHost --skeleton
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
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "port": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListPortHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total servers
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].container_id
    string    **Definition**
    Container ID.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_id
    string    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_ip
    string    **Definition**
    Server IP Address
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].laddr
    string    **Definition**
    Listening IP address of the port (0.0.0.0 indicates that all NICs are listened on.)
    **Range**
    The value can be IPv4 or IPv6. An IPv4 address contains 7 to 15 characters, and an IPv6 address contains 15 to 39 characters.
  data_list.[N].path
    string    **Definition**
    Absolute path of the executable file corresponding to the process that occupies the current port.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].pid
    integer    **Definition**
    ID of the process that occupies the current port.
    **Range**
    The value is a non-negative integer. The minimum value is 0 (indicating there are no corresponding processes).
  data_list.[N].port
    integer    **Definition**
    Specific port number.
    **Range**
    1 to 65535 (standard TCP/UDP port range)
  data_list.[N].status
    string    Status
  data_list.[N].type
    string    **Definition**
    Port type.
    **Range**
    Currently, the options are **TCP** and **UDP**.
  data_list.[N].container_name
    string    **Definition**
    Container instance name. This parameter is available only for container alarms.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].agent_id
    string    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "03jjj-xxxx-xxxx-wwwsedf",
      "container_id": "ce794b8a6-xxxx-xxxx-xxxxx-36bedf2c7a4f6083fb82e5bbc82709b50018",
      "container_name": "hss_imagescan_W73V1WO6",
      "host_id": "03117200-xxxx-xxxx-xxxx-a89a10e66dbe",
      "host_ip": "192.168.0.1",
      "host_name": "ecs-eule",
      "laddr": "0.0.0.0",
      "path": "C:\\Windows\\system32\\svchost.exe",
      "port": 888,
      "status": "unknow",
      "type": "UDP"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
