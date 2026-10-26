# ListDecoyPortAvailableHost

This API is used to view the servers supporting dynamic port honeypots.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/honeypot-port/support-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --os_type
    required    string    query    OS type. Its value can be: 
      - Linux 
      - Windows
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
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned.
  --policy_id
    optional    string    query    Policy ID
  --ports
    optional    string    query    Port numbers to be specified. Use commas (,) to separate multiple port numbers.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListDecoyPortAvailableHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListDecoyPortAvailableHost --skeleton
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
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "policy_id": "value",
    "ports": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListDecoyPortAvailableHost --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].conflict_port.[N]
    array<integer>    Conflicting ports
  data_list.[N].os_type
    string    OS type. Its value can be:
    - **Linux**: Linux.
    - **Windows**: Windows.
  data_list.[N].group_name
    string    Group name
  data_list.[N].group_id
    string    Group ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
      "conflict_port": [
        0
      ],
      "group_id": "string",
      "group_name": "string",
      "host_id": "71a15ecc-049f-4cca-bd28-5e90aca1817f",
      "host_name": "HostName",
      "os_type": "Linux",
      "private_ip": "192.168.1.1"
    }
  ],
  "total_num": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
