# ListAntiVirusPaidHosts

This API is used to query the server list of paid virus scans.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/antivirus/pay-per-scan/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --start_type
    required    string    query    **Definition**
    Startup mode.
    **Constraints**
    N/A
    **Range**
    - **now**: Start now.
    - **period**: Start periodically.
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
  --group_id
    optional    string    query    **Definition**
    Unique ID of a server group.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_id
    optional    string    query    **Definition**
    Server ID.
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
  --scan_type
    optional    string    query    Service type. Its value can be:
      - **quick**: quick scan
      - **full**: full disk scan
      - **custom**: custom scan
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAntiVirusPaidHosts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAntiVirusPaidHosts --skeleton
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
    "host_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "scan_type": "value",
    "start_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAntiVirusPaidHosts --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].group_id
    string    **Definition**
    Unique ID of the server group that the server belongs to.
    **Range**
    The value can contain 0 to 64 characters.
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
  data_list.[N].agent_id
    string    **Definition**
    Unique ID of the antivirus agent installed on a server, which is used to associate the server with the antivirus service.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  data_list.[N].os_type
    string    **Definition**
    OS Type
    **Range**
    The options are as follows:
      - **Linux**
      - **Windows**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "bdcb6303b37c6134*****024864019eaf982f30c9384db",
      "group_id": "7dc07****653-a4*6d-44f7-ac27-5471***98ace2",
      "host_id": "71a15***ecc-049f-4cca-bd28-5e90a***817f",
      "host_name": "HostName",
      "os_type": "Linux",
      "private_ip": "192.168.1.1",
      "public_ip": "127.0.0.1"
    }
  ],
  "total_num": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
