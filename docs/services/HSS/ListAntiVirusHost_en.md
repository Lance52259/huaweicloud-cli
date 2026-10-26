# ListAntiVirusHost

This API is used to query the list of servers available for virus scan.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/antivirus/host-management/hosts`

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
    Mandatory.
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    0
  --scan_type
    required    string    query    Service type. Its value can be:
      - quick: quick scan
      - full: full scan
      - custom: custom scan.
  --start_type
    required    string    query    Start type. Its value can be:
      - now
      - period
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
  --next_start_time
    optional    integer    query    Next startup time, in milliseconds
  --policy_id
    optional    string    query    Policy ID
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

Run `hcloud HSS ListAntiVirusHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAntiVirusHost --skeleton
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
    "next_start_time": 1,
    "offset": 1,
    "policy_id": "value",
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
hcloud HSS ListAntiVirusHost --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].os_name
    string    **Definition**
    OS name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].host_status
    string    **Definition**
    Server status.
    **Range**
    - **ACTIVE**: running
    - **SHUTOFF**: shut down
    - **BUILDING**: creating
    - **ERROR**: faulty
  data_list.[N].agent_status
    string    **Definition**
    Agent status.
    **Range**
    - **installed**
    - **not_installed**
     - **online**
    - **offline**
    - **install_failed**
    - **installing**
    - **not_online**: All status except online. This value is used only as a query condition.
  data_list.[N].asset_value
    string    **Definition**
    Asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  data_list.[N].os_type
    string    OS type. Its value can be:
      - **Linux**: Linux
      - **Windows**: Windows
  data_list.[N].group_id
    string    Server group ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "8c33b73f6c5161c994530cb4c85bc518e193e9241f768028c29ae12b2f47f693",
      "group_id": "d93***06-5282-3017-9077-e385ea***1af",
      "host_id": "990***33-04e7-4803-aeeb-2e5b6b***7df",
      "host_name": "cce-test-l***",
      "os_type": "Linux",
      "private_ip": "192.168.0.***,192.168.0.***",
      "public_ip": "100.95.146.47"
    }
  ],
  "total_num": 36
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
