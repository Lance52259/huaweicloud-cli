# ExportHandledVulnerabilities

This API is used to create a task for exporting handled vulnerabilities.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/vulnerability/history/export-task`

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
    required    array<string>    body    Header information. The list contains two elements. The first is the key of the data in the column, and the second is the header name of the column. Valid key values and their corresponding headers are as follows (the header name can be customized):
      - **enterprise_project_name**: enterprise project
      - **vul_name**: vulnerability name
      - **vul_id**: vulnerability ID
      - **label_info**: vulnerability label
      - **description**: vulnerability description
    - **host_name**: server name
      - **host_id**: server ID
      - **app_info**: information about the affected software
      - **repair_priority**: fix priority
      - **url**: reference link
      - **solution_detail**: suggestion
      - **scan_time**: last scan time
      - **repair_cmd**: fix command
      - **intranet_ip**: server IP address
      - **cve_info**: CVE information of the vulnerability
      - **status**: vulnerability status
      - **handle_user_name**: handler username
      - **app_path**: application vulnerability path
  --asset_value
    optional    string    body    Asset importance.
    **important**
    **common**
    **test**
  --export_size
    optional    integer    body    Number of exported data records.
  --group_name
    optional    string    body    Server group name.
  --handle_cycle
    optional    string    body    Vulnerability handling period. The options are as follows:
      - **today**: Query the data handled today.
      - **all**: Query all handled data.
  --host_ip
    optional    string    body    Server IP address.
  --host_name
    optional    string    body    Server name.
  --is_affect_business
    optional    boolean    body    Whether services are affected.
  --label
    optional    string    body    Vulnerability tag.
  --repair_priority
    optional    string    body    Vulnerability fixing priority. The options are as follows**:
    - **Critical**
    - **High**
    - **Medium**
    - **Low**
  --specific_vuls.[N].host_id
    optional    string    body    Server ID.
  --specific_vuls.[N].vul_id
    optional    string    body    Vulnerability ID.
  --status
    optional    string    body    Vulnerability status.
      - **vul_status_unfix**: not fixed
      - **vul_status_ignored**: ignored
      - **vul_status_verified**: verification in progress
      - **vul_status_fixing**: fixing
      - **vul_status_fixed**: fixed
      - **vul_status_reboot**: Fixed and pending restart
      - **vul_status_failed**: fix failed
      - **vul_status_fix_after_reboot**: Restart the server and try again.
  --type
    optional    string    body    Vulnerability type. The options are as follows:
      - **linux_vul**: Linux vulnerability
      - **windows_vul**: windows vulnerability
      - **web_cms**: Web-CMS vulnerability
      - **app_vul**: application vulnerability
      - **urgent_vul**: emergency vulnerability
  --vul_name
    optional    string    body    Vulnerability name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ExportHandledVulnerabilities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ExportHandledVulnerabilities --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_value": "important",
    "export_headers": [
      {}
    ],
    "export_size": 0,
    "group_name": "group1",
    "handle_cycle": "all",
    "host_ip": "1.1.1.1",
    "host_name": "myhost",
    "is_affect_business": true,
    "label": "Restart required.",
    "repair_priority": "Critical",
    "specific_vuls": [
      {
        "host_id": "29fbd337-xxxx-xxxx-97b9-xxxxxxxxxxxxx",
        "vul_id": "EulerOS-SA-2024-1351"
      }
    ],
    "status": "vul_status_ignored",
    "type": "linux_vul",
    "vul_name": "EulerOS-SA-2024-1351"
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
hcloud HSS ExportHandledVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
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
