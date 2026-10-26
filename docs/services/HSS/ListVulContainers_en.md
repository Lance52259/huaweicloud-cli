# ListVulContainers

This API is used to query information about containers affected by a single vulnerability.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/containers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    query    Vulnerability type
      - linux_vul: Linux vulnerability
      - windows_vul: Windows vulnerability
      - web_cms: Web-CMS vulnerabilities
      - app_vul: application vulnerabilities
      - urgent_vul: emergency vulnerabilities
  --vul_id
    required    string    query    Vulnerability ID
  --cluster_id
    optional    string    query    Cluster ID.
  --container_name
    optional    string    query    Affected container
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
    optional    string    query    Handling status. It can be:
      - unhandled
      - handled
  --limit
    optional    integer    query    Number of records on each page.
  --max_scan_time
    optional    integer    query    Maximum first scan time
  --min_scan_time
    optional    integer    query    Minimum first scan time
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --severity_level
    optional    string    query    Risk level. The value can be Critical, High, Medium, or Low.
  --status
    optional    string    query    Vulnerability status. The options are as follows:
      - vul_status_unfix: not fixed
      - vul_status_ignored: ignored
      - vul_status_verified: verification in progress
      - vul_status_fixing: The fix is in progress.
      - vul_status_fixed: The fix succeeded.
      - vul_status_reboot: Fixed and pending restart
      - vul_status_failed: The fix failed.
      - vul_status_fix_after_reboot: Restart the server and try again.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulContainers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulContainers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "container_name": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "limit": 1,
    "max_scan_time": 1,
    "min_scan_time": 1,
    "offset": 1,
    "severity_level": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulContainers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of affected containers
  data_list.[N].container_id
    string    ID of the container affected by the vulnerability
  data_list.[N].container_name
    string    Affected container
  data_list.[N].severity_level
    string    Risk Level
      - Critical: The CVSS score of the vulnerability is greater than or equal to 9, corresponding to the high risk level on the console.
      - High: The CVSS score of the vulnerability is greater than or equal to 7 and less than 9, corresponding to the medium risk level on the console.
      - Medium: The CVSS score of the vulnerability is greater than or equal to 4 and less than 7, corresponding to the medium risk level on the console.
      - Low: The CVSS score of the vulnerability is less than 4, corresponding to the low risk level on the console.
  data_list.[N].cluster_id
    string    ID of the cluster where the container affected by the vulnerability is located
  data_list.[N].cluster_name
    string    Name of the cluster where the affected container is located
  data_list.[N].image_id
    string    ID of the image corresponding to the container affected by the vulnerability
  data_list.[N].image_name
    string    Name of the image corresponding to the affected container
  data_list.[N].image_version
    string    Image version
  data_list.[N].image_type
    string    Image type
  data_list.[N].image_org
    string    Organization
  data_list.[N].registry_type
    string    Repository type
  data_list.[N].registry_name
    string    Repository name
  data_list.[N].host_name
    string    Name of the host where the affected container is located
  data_list.[N].status
    string    Vulnerability status. The options are as follows:
      - vul_status_unfix: not fixed
      - vul_status_ignored: ignored
      - vul_status_verified: verification in progress
      - vul_status_fixing: repairing
      - vul_status_fixed: The fix succeeded.
      - vul_status_reboot: Fixed and pending restart
      - vul_status_failed: The fix failed.
      - vul_status_fix_after_reboot: Restart the server and try again.
  data_list.[N].host_ip
    string    Server public IP address
  data_list.[N].private_ip
    string    Server private IP address
  data_list.[N].remark
    string    Description of the handling operation
  data_list.[N].first_scan_time
    integer    First scanned
  data_list.[N].scan_time
    integer    Scanning time, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "4ab5e1f3-69ac-40bc-9fc3-099f093334c2",
      "cluster_name": "cyl-test-cluster",
      "container_id": "ffd01b3365c2b422631b64f34f2175374712f744e0530b954eec8a2690a998dd",
      "container_name": "wizardly_zhukovsky",
      "first_scan_time": 1746841758965,
      "host_ip": "192.168.1.1",
      "host_name": "test_host",
      "image_id": "563a0a23-6d2c-43a9-acae-b96d59192f6e",
      "image_name": "swr.cn-north-7.myhuaweicloud.com/scc_hss_container/weblogic",
      "image_org": "scc_hss_container",
      "image_type": "swr_image",
      "image_version": "12.2.1.3-2018",
      "private_ip": "192.168.0.148",
      "registry_name": "private",
      "registry_type": "SwrPrivate",
      "remark": "test",
      "scan_time": 1747021262000,
      "severity_level": "Critical",
      "status": "vul_status_unfix"
    }
  ],
  "total_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
