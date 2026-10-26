# ListVulHandleHistory

This API is used to query vulnerability handling history.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/handle-history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    required    string    query    Enterprise project ID
  --limit
    required    integer    query    Number of records on each page.
  --offset
    required    integer    query    Offset.
  --asset_value
    optional    string    query    Asset importance. The options are as follows:
      - **important**
      - **common**
      - **test**
  --cluster_id
    optional    string    query    Cluster ID
  --group_name
    optional    string    query    Server group
  --host_ip
    optional    string    query    Server IP address
  --host_name
    optional    string    query    Server name
  --private_ip
    optional    string    query    Server private IP address
  --public_ip
    optional    string    query    Server EIP
  --sort_dir
    optional    string    query    Sorting order. If **sort_key** is set, the returned results are sorted in ascending the order specified by **sort_key**. The default order is descending. The options are as follows:
      - **asc**: ascending order
      - **desc**: descending order
  --sort_key
    optional    string    query    Sorting fields. The options are as follows:
    - **handle_time**: handling time
  --status
    optional    array<string>    query    Vulnerability status. The options are as follows:
      - **vul_status_unfix**: not fixed
      - **vul_status_ignored**: ignored
      - **vul_status_verified**: verification in progress
      - **vul_status_fixing**: fixing
      - **vul_status_fixed**: fixed
      - **vul_status_reboot**: fixed and pending restart
      - **vul_status_failed**: fix failed
      - **vul_status_fix_after_reboot**: Restart the server and try again.
  --vul_id
    optional    string    query    Vulnerability ID.
  --vul_type
    optional    string    query    Vulnerability type. The options are as follows:
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
      - **app_vul**: application vulnerabilities
      - **urgent_vul**: emergency vulnerabilities
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulHandleHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulHandleHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": [
      "value1"
    ],
    "vul_id": "value",
    "vul_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulHandleHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].id
    string    Unique ID of history
  data_list.[N].user_name
    string    Username
  data_list.[N].type
    string    Vulnerability type
  data_list.[N].host_id
    string    Server ID
  data_list.[N].host_name
    string    Server name
  data_list.[N].public_ip
    string    Server EIP
  data_list.[N].private_ip
    string    Server private IP address.
  data_list.[N].handle_time
    string    Handling time
  data_list.[N].status
    string    Handling status
  data_list.[N].failed_reason
    string    Failure cause
  data_list.[N].description
    string    Remarks
  data_list.[N].vul_id
    string    Vulnerability ID.
  data_list.[N].vul_name
    string    Vulnerability name
  data_list.[N].asset_value
    string    Asset importance
  data_list.[N].cve_list.[N].cve_id
    string    cve ID
  data_list.[N].cve_list.[N].cvss
    number    CVE score
  data_list.[N].cve_list.[N].vul_id
    string    Vulnerability ID.
  data_list.[N].app_name
    string    Software name
  data_list.[N].app_path
    string    Application software path
  data_list.[N].app_version
    string    Software version
  data_list.[N].handle_type
    string    Handling type
  data_list.[N].cluster_id
    string    Cluster ID
  data_list.[N].container_name
    string    Container Name
  data_list.[N].container_id
    string    Container ID
  total_num
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_name": "python3-bind",
      "app_version": "9.11.21-4.h15.eulerosv2r10",
      "asset_value": "common",
      "cve_list": [
        {
          "cve_id": "CVE-2023-50387",
          "cvss": 0
        },
        {
          "cve_id": "CVE-2023-50868",
          "cvss": 0
        }
      ],
      "description": "875 Linux vulnerabilities are added to the whitelist.",
      "handle_time": "1737424707845",
      "handle_type": "add_to_whitelist",
      "host_id": "29****064-edfc-4f45-9fe4-0ee****740c9",
      "host_name": "ecs-HSStest-600****51",
      "id": "d6f***20-1d03-4692-b8a5-9795****188e",
      "private_ip": "192.168.0.**",
      "public_ip": "",
      "status": "vul_status_ignored",
      "type": "linux_vul",
      "user_name": "scc_hss_g0*******8_01",
      "vul_id": "EulerOS-SA-2024-1583",
      "vul_name": "EulerOS-SA-2024-1583 bind security update"
    }
  ],
  "total_num": 41496
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
