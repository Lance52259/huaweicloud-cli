# ExportVuls

This API is used to export information about vulnerabilities and their affected servers.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/vul/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    required    string    query    Types of exported vulnerability data. Its value can be:
      - vul: vulnerability
      - host: host vulnerability
  --export_size
    required    integer    query    Number of exported data records.
  --asset_value
    optional    string    query    Asset importance. Its value can be:
    important
    common
    test
  --cve_id
    optional    string    query    Vulnerability ID.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --group_name
    optional    string    query    Server group name.
  --handle_status
    optional    string    query    Handling status. It can be:
      - unhandled
      - handled
  --host_id
    optional    string    query    Server ID, which will be used when vulnerabilities of a single server are exported.
  --label_list
    optional    string    query    Vulnerability tag.
  --limit
    optional    integer    query    limit
  --node_type
    optional    string    query    **Definition**
    Node type.
    **Constraints**
    N/A
    **Range**
    - **cce**: CCE node
    - **not_cce**: non-CCE node
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --repair_priority
    optional    string    query    Fixing priority.
    **Critical**
    **High**
    **Medium**
    **Low**
  --status
    optional    string    query    Vulnerability status. The options are as follows:
      - **vul_status_unfix**: not fixed
      - **vul_status_ignored**: ignored
      - **vul_status_verified**: verification in progress
      - **vul_status_fixing**: fixing
      - **vul_status_fixed**: fixed
      - **vul_status_reboot**: fixed and pending restart
      - **vul_status_failed**: fix failed
      - **vul_status_fix_after_reboot**: Restart the server and try again.
  --type
    optional    string    query    Vulnerability type. The options are as follows:
      -linux_vul: Linux vulnerability
      -windows_vul: Windows vulnerability
      -web_cms: Web-CMS vulnerability
      -app_vul: application vulnerability
      -urgent_vul: emergency vulnerability
  --vul_id
    optional    string    query    Vulnerability ID.
  --vul_name
    optional    string    query    Vulnerability name.
  --export_headers.[N].[N]
    required    array<string>    body    Table header information, which consists of two elements. The first element is the key of the data in the column, and the second element is the table header name of the column.
  --host_id_list.[N]
    optional    array<string>    body    Specifies the list of server IDs to be exported.
  --vul_id_list.[N]
    optional    array<string>    body    Specifies the list of vulnerability IDs to be exported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ExportVuls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ExportVuls --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "export_headers": [
      {}
    ],
    "host_id_list": [
      {}
    ],
    "vul_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "category": "value",
    "cve_id": "value",
    "enterprise_project_id": "value",
    "export_size": 1,
    "group_name": "value",
    "handle_status": "value",
    "host_id": "value",
    "label_list": "value",
    "limit": 1,
    "node_type": "value",
    "offset": 1,
    "repair_priority": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value",
    "vul_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ExportVuls --cli-profile=profileName --cli-jsonInput=request.json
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
  "task_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
