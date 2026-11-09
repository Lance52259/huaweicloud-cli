# ExportVulHandleHistory

This API is used to create a task for exporting vulnerability handling records.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/vulnerability/handle-history/export-task`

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
  --export_header_list.[N].[N]
    required    array<string>    body    Table header information. The list contains two elements. The first element is the key of the data in the column, and the second element is the table header name of the column. The valid key value and the corresponding table header (the table header name can be customized) are as follows:
      - vul_type: vulnerability type
      - vul_name: vulnerability name
      - vul_id: vulnerability ID
      - cve_info: CVE information about the vulnerability
      - host_name: server name
      - host_id: specifies the server ID.
      - intranet_ip: server IP address
      - description: remarks
      - user_name: username of the handler
      - handle_time: handling time
      - handle_type: handling action
      - status: vulnerability status
      - failed_reason: handling failure cause.
      - app_name: software name
      - app_version: software version
      - app_path: software path
  --asset_value
    optional    string    body    Asset importance. Its value can be:
    important
    common
    test
  --export_size
    optional    integer    body    Number of exported data records.
  --group_name
    optional    string    body    Server group
  --host_ip
    optional    string    body    Server IP address
  --host_name
    optional    string    body    Server name
  --status
    optional    string    body    Vulnerability status.
    vul_status_unfix: not processed
    vul_status_ignored: ignored
    vul_status_verified: The verification is in progress.
    vul_status_fixing: The VM is being repaired.
    vul_status_fixed: The repair is successful.
    vul_status_reboot: The repair is successful and the system is to be restarted.
    vul_status_failed: The repair fails.
    vul_status_fix_after_reboot :: Restart the host and rectify the fault again.
  --vul_id
    optional    string    body    Vulnerability ID.
  --vul_type
    optional    string    body    Vulnerability type. The options are as follows:
      -linux_vul: Linux vulnerability
      -windows_vul: Windows vulnerability
      -web_cms: Web-CMS vulnerability
      -app_vul: application vulnerability
      -urgent_vul: emergency vulnerability
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ExportVulHandleHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ExportVulHandleHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_value": "important",
    "export_header_list": [
      {}
    ],
    "export_size": 0,
    "group_name": "string",
    "host_ip": "string",
    "host_name": "string",
    "status": "linux_vul",
    "vul_id": "string",
    "vul_type": "linux_vul"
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
hcloud HSS ExportVulHandleHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Export task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "xxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
