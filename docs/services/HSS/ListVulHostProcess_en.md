# ListVulHostProcess

This API is used to query details about the process list of affected servers.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/{{host_id}}/process`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --app_name
    optional    string    query    **Definition**
    Software name
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --container_id
    optional    string    query    **Definition**
    ID of the affected container.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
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
  --handle_status
    optional    string    query    **Definition**
    Handling status.
    **Constraints**
    N/A
    **Range**
    - **unhandled**: unhandled.
    - **handled**: handled.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulHostProcess --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulHostProcess --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "container_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulHostProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].pid
    string    **Definition**
    Process ID.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].host_ip
    string    **Definition**
    Bound IP address
    **Range**
    Length: 0 to 128 characters
  data_list.[N].path
    string    **Definition**
    Path of an auto-started item.
    **Range**
    Length: 0 to 256 characters
  data_list.[N].port_protocol
    string    **Definition**
    Port/Protocol
    **Range**
    Length: 0 to 32 characters
  data_list.[N].version
    string    **Definition**
    Version
    **Range**
    Length: 0 to 256 characters
  data_list.[N].dependency_package
    string    **Definition**
    Dependency package
    **Range**
    Length: 0 to 256 characters
  data_list.[N].cpu_use_rate
    string    **Definition**
    CPU usage.
    **Range**
    Length: 0 to 32 characters
  total_num
    integer    **Definition**
    Number of affected server processes
    **Range**
    Minimum value: 0; maximum value: 10000000
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cpu_use_rate": "0.6",
      "dependency_package": "openssh",
      "host_ip": "192.168.0.171",
      "path": "sshd: /usr/sbin/sshd -D [listener] 0 of 10-60 startups",
      "pid": "1737285",
      "port_protocol": "22/TCP",
      "version": "8.2p1-9.h36.eulerosv2r10"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
