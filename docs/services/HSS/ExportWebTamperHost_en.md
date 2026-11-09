# ExportWebTamperHost

This API is used to export the list of protected WTP directories.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/webtamper/host/export`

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
  --export_headers.[N].[N]
    required    array<string>    body    Header information. The list contains two elements. The first is the key of the data in the column, and the second is the header name of the column.
  --export_size
    required    integer    body    **Definition**
    Maximum number of exported data records.
    **Constraints**
    N/A
    **Range**
    Minimum value: 1; maximum value: 200000
    **Default Value**
    N/A
  --agent_id
    optional    string    body    **Definition**
    Agent ID. (This parameter has been discarded. Use **host_id** instead.)
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    **Default Value**
    N/A
  --agent_status
    optional    string    body    **Definition**
    Agent status.
    **Constraints**
    N/A
    **Range**
      - **not_installed**
      - **online**
      - **offline**
    
    **Default Value**
    N/A
  --asset_value
    optional    string    body    **Definition**
    Asset importance.
    **Range**
    - **important**
    - **common**
    - **test**
  --group_name
    optional    string    body    **Definition**
    Server group name.
    **Range**
    The value can contain 0 to 256 characters.
  --host_id
    optional    string    body    **Definition**
    Unique ID of a server (host).
    **Range**
    The value can contain 1 to 64 characters.
  --host_id_list.[N]
    optional    array<string>    body    **Definition**
    Server ID list.
    **Range**
    N/A
  --host_name
    optional    string    body    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 256 characters.
  --limit
    optional    integer    body    Number of records displayed on each page. (This parameter has been discarded. Use **export_size** instead.)
  --offset
    optional    integer    body    Offset. (This parameter has been discarded. Use **export_size** instead.)
  --os_type
    optional    string    body    **Definition**
    OS Type
    **Range**
    - **Linux**
    - **Windows**
  --private_ip
    optional    string    body    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  --protect_status
    optional    string    body    Protection status. (This parameter has been discarded. Use **wtp_status** instead.)
  --public_ip
    optional    string    body    **Definition**
    Elastic IP Address (EIP)
    **Range**
    The value is a string of 1 to 256 characters and can be an IPv4 or IPv6 address. (An IPv4 address can contain 7 to 15 characters. An IPv6 address can contain 15 to 39 characters.)
  --rasp_protect_status
    optional    string    body    Dynamic Web Tamper Protection Status
      - opened
      - closed
  --wtp_status
    optional    string    body    **Definition**
    WTP status.
    **Range**
    - **opening**: The function is being enabled.
    - **opened**: The protection is in progress.
    - **open_failed**: Protection failed.
    - **partial_protection**: Partially protected.
    - **protection_interruption**: Protection interrupted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ExportWebTamperHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ExportWebTamperHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agent_id": "bdcb6303b37c61342792f186e38d580b4b073e0024864019eaf982f30c9384db",
    "agent_status": "string",
    "asset_value": "common",
    "export_headers": [
      {}
    ],
    "export_size": 0,
    "group_name": "Server group name.",
    "host_id": "string",
    "host_id_list": [
      {}
    ],
    "host_name": "string",
    "limit": 0,
    "offset": 0,
    "os_type": "Linux",
    "private_ip": "string",
    "protect_status": "string",
    "public_ip": "string",
    "rasp_protect_status": "opened",
    "wtp_status": "opened"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ExportWebTamperHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    **Definition**
    ID of the export task.
    **Range**
    Length: 0 to 128 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "9e8***4-d26b-426d-a2be-765930242984"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
